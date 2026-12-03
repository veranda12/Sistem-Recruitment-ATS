package recruitment

import (
	"context"
	"encoding/json"
	"time"

	"ats/db/sqlc"
	"ats/internal/platform"

	"github.com/google/uuid"
)

// Pekerjaan 2-2 (BRD 4.2-4.4, Lampiran B.4): rule histori lanjutan dan kasus Need Review. Tidak ada rule yang menolak
// lamaran otomatis; Kuning/Merah membuka kasus yang menahan lamaran sampai diputus manusia.

const (
	RuleRejectedInCooldown   = "rejected_in_cooldown"       // R-H1: ditolak di track sama dalam masa cooldown
	RuleFormerEmployeeReview = "former_employee_review"     // R-H2: eks-karyawan, rehire perlu verifikasi/tidak direkomendasikan
	RuleNoShowUnconfirmed    = "no_show_unconfirmed"        // R-H3: tidak hadir tanpa konfirmasi dalam masa cooldown
	RuleFormerRestricted     = "former_employee_restricted" // R-H5: disiplin eks-karyawan terverifikasi dan relevan

	CategoryGreen  = "HIJAU"
	CategoryYellow = "KUNING"
	CategoryRed    = "MERAH"

	// SLA bawaan Need Review (BRD 4.4): Kuning 2x24 jam, Merah 3x24 jam.
	DefaultReviewSLAYellow = 48
	DefaultReviewSLARed    = 72
)

var brdRule = map[string]string{RuleRejectedInCooldown: "R-H1", RuleFormerEmployeeReview: "R-H2", RuleNoShowUnconfirmed: "R-H3", RuleFormerRestricted: "R-H5"}

// historyFacts: bahan evaluasi untuk satu lamaran (lamaran lain, no-show lintas lamaran, data eks-karyawan yang cocok NIK).
type historyFacts struct {
	Track          string
	Others         []sqlc.ListOtherApplicationsOfCandidateRow
	NoShows        []sqlc.ListCandidateNoShowsRow
	Former         *sqlc.FormerEmployee
	Months         int
	SettingVersion int32
	Now            time.Time
}

func ruleCategory(rule string) string {
	if rule == RuleFormerRestricted {
		return CategoryRed
	}
	return CategoryYellow
}

// evaluateHistory menerapkan R-H1, R-H2, R-H3, R-H5. Semua rule yang terpicu dicatat; kategori = yang paling ketat
// (BRD 4.3). canSee(unit, job) menentukan apakah rincian lamaran lain boleh ditampilkan.
func evaluateHistory(f historyFacts, canSee func(unit uuid.UUID, job uuid.UUID) bool) historyCategory {
	out := categorize(f.Track, f.Others, func(o sqlc.ListOtherApplicationsOfCandidateRow) bool { return canSee(o.UnitID, o.JobID) },
		f.Months, f.SettingVersion, f.Now)
	for i := range out.Reasons {
		out.Reasons[i].Category, out.Reasons[i].BRDRule = CategoryYellow, brdRule[RuleRejectedInCooldown]
	}
	for _, n := range f.NoShows {
		if n.Reason != "tanpa_konfirmasi" || n.JobTrack != f.Track {
			continue
		}
		until := n.CreatedAt.AddDate(0, f.Months, 0)
		if !until.After(f.Now) {
			continue
		}
		r := historyReason{Rule: RuleNoShowUnconfirmed, BRDRule: brdRule[RuleNoShowUnconfirmed], Category: CategoryYellow, Track: n.JobTrack,
			NoShowKind: n.Kind, NoShowAt: &n.CreatedAt, CooldownUntil: until, CooldownMonths: f.Months, SettingVersion: f.SettingVersion}
		if canSee(n.UnitID, n.JobID) {
			id := n.ApplicationID
			r.Visible, r.ApplicationID, r.JobTitle = true, &id, n.JobTitle
		}
		out.Reasons = append(out.Reasons, r)
	}
	if fe := f.Former; fe != nil {
		base := historyReason{Track: f.Track, Visible: true, FormerEmployeeID: &fe.ID, EndedOn: &fe.EndedOn, EndReason: fe.EndReason,
			RehireStatus: fe.RehireStatus, EvidenceRef: fe.EvidenceRef, AffectedTrack: fe.AffectedTrack, ValidUntil: fe.ValidUntil}
		active := fe.ValidUntil == nil || f.Now.Before(fe.ValidUntil.AddDate(0, 0, 1))
		relevant := fe.AffectedTrack == nil || *fe.AffectedTrack == f.Track
		if fe.DisciplinaryVerified && active && relevant {
			r := base
			r.Rule, r.BRDRule, r.Category, r.DisciplinaryNote = RuleFormerRestricted, brdRule[RuleFormerRestricted], CategoryRed, fe.DisciplinaryNote
			out.Reasons = append(out.Reasons, r)
		} else if fe.RehireStatus != "eligible" {
			r := base
			r.Rule, r.BRDRule, r.Category = RuleFormerEmployeeReview, brdRule[RuleFormerEmployeeReview], CategoryYellow
			out.Reasons = append(out.Reasons, r)
		}
	}
	out.Category = CategoryGreen
	for _, r := range out.Reasons {
		if r.Category == CategoryRed {
			out.Category = CategoryRed
			break
		}
		out.Category = CategoryYellow
	}
	return out
}

// maskRestricted menyembunyikan catatan disiplin dan rujukan bukti dari staf tanpa izin memutus Merah.
func maskRestricted(h historyCategory, canRestricted bool) historyCategory {
	if canRestricted {
		return h
	}
	rs := make([]historyReason, len(h.Reasons))
	for i, r := range h.Reasons {
		if r.Rule == RuleFormerRestricted {
			r.DisciplinaryNote, r.EvidenceRef, r.Masked = "", "", true
		}
		rs[i] = r
	}
	h.Reasons = rs
	return h
}

// loadHistoryFacts membaca bahan evaluasi untuk lamaran appID. Data eks-karyawan dicocokkan lewat blind index NIK kandidat
// dengan versi kunci yang sama; tidak ada NIK mentah yang dibaca.
func loadHistoryFacts(ctx context.Context, q *sqlc.Queries, orgID, appID, candidateID uuid.UUID, track string, now time.Time) (historyFacts, error) {
	f := historyFacts{Track: track, Months: DefaultCooldownMonths, Now: now}
	ver, err := platform.EffectiveSetting(ctx, q, orgID, "history.cooldown_months."+track, &f.Months)
	if err != nil {
		return f, err
	}
	f.SettingVersion = ver
	if f.Others, err = q.ListOtherApplicationsOfCandidate(ctx, sqlc.ListOtherApplicationsOfCandidateParams{CandidateUserID: candidateID, ID: appID}); err != nil {
		return f, err
	}
	ns, err := q.ListCandidateNoShows(ctx, candidateID)
	if err != nil {
		return f, err
	}
	for _, n := range ns {
		if n.ApplicationID != appID {
			f.NoShows = append(f.NoShows, n)
		}
	}
	idn, err := q.GetCandidateIdentity(ctx, candidateID)
	if platform.IsNoRows(err) {
		return f, nil
	}
	if err != nil {
		return f, err
	}
	fe, err := q.GetActiveFormerEmployeeByBlindIndex(ctx, sqlc.GetActiveFormerEmployeeByBlindIndexParams{OrgID: orgID,
		NikBlindIndex: idn.NikBlindIndex, BlindKeyVersion: idn.BlindKeyVersion})
	if err == nil {
		f.Former = &fe
	} else if !platform.IsNoRows(err) {
		return f, err
	}
	return f, nil
}

// OpenHistoryReview dievaluasi di transaksi melamar: kategori Kuning/Merah membuka kasus yang menahan lamaran. Alasan
// disimpan lengkap sebagai snapshot (tampilan disaring per penonton). Dipakai juga generator data UAT.
func OpenHistoryReview(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID, app sqlc.JobApplication, track string, now time.Time) (string, error) {
	f, err := loadHistoryFacts(ctx, q, orgID, app.ID, app.CandidateUserID, track, now)
	if err != nil {
		return "", err
	}
	h := evaluateHistory(f, func(uuid.UUID, uuid.UUID) bool { return true })
	if h.Category == CategoryGreen {
		return h.Category, nil
	}
	reasons, _ := json.Marshal(h.Reasons)
	rv, err := q.InsertHistoryReview(ctx, sqlc.InsertHistoryReviewParams{OrgID: orgID, ApplicationID: app.ID, UnitID: app.UnitID,
		Category: h.Category, Reasons: reasons})
	if err != nil {
		return "", err
	}
	rules := []string{}
	for _, r := range h.Reasons {
		rules = append(rules, r.BRDRule)
	}
	return h.Category, platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: orgID, ActorKind: "system", Action: "history_review.opened",
		TargetType: "application", TargetID: app.ID.String(), ScopeUnit: &app.UnitID,
		Detail: map[string]any{"reviewId": rv.ID.String(), "category": h.Category, "rules": rules}})
}
