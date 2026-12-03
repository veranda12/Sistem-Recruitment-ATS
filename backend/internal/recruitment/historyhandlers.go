package recruitment

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"ats/db/sqlc"
	"ats/internal/auth"
	"ats/internal/identity"
	"ats/internal/platform"
	"ats/internal/workflow"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Pekerjaan 2-2: endpoint kasus Need Review, no-show, data eks-karyawan, dan keberatan kandidat.

const (
	TopicObjectionResolved = "objection.resolved"
	// Keberatan yang dikabulkan hanya dapat membuka kembali lamaran yang ditolak paling lama 30 hari lalu.
	reopenWindow = 30 * 24 * time.Hour
)

var (
	noShowReasons = []string{"tanpa_konfirmasi", "sakit", "bounce_email", "jadwal_berubah", "gangguan_sistem", "darurat", "lainnya"}
	endReasons    = []string{"kontrak_habis", "resign", "phk_disiplin", "phk_lainnya", "lainnya"}
	rehireValues  = []string{"eligible", "perlu_verifikasi", "tidak"}
)

func runeLen(s string) int { return utf8.RuneCountInString(strings.TrimSpace(s)) }

// reviewSLAHours: SLA Need Review per kategori dari pengaturan, bawaan Kuning 48 / Merah 72 jam.
func reviewSLAHours(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID) (yellow, red int, err error) {
	if yellow, err = settingInt(ctx, q, orgID, "history.review_sla_hours.KUNING", DefaultReviewSLAYellow, 1, 720); err != nil {
		return
	}
	red, err = settingInt(ctx, q, orgID, "history.review_sla_hours.MERAH", DefaultReviewSLARed, 1, 720)
	return
}

// objectionSLAHours: tenggat keberatan (hari) dalam jam, bawaan 14 hari.
func objectionSLAHours(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID) (int, error) {
	d, err := settingInt(ctx, q, orgID, "objection.sla_days", 14, 1, 30)
	return d * 24, err
}

func settingInt(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID, key string, def, lo, hi int) (int, error) {
	v := def
	ver, err := platform.EffectiveSetting(ctx, q, orgID, key, &v)
	if err != nil {
		return 0, err
	}
	if ver == 0 || v < lo || v > hi {
		return def, nil
	}
	return v, nil
}

func reviewPerm(category string) string {
	if category == CategoryRed {
		return auth.PermHistoryRestricted
	}
	return auth.PermHistoryReview
}

// ---- Tampilan kasus Need Review di detail lamaran

type historyReviewDTO struct {
	ID                  uuid.UUID       `json:"id"`
	Version             int32           `json:"version"`
	Category            string          `json:"category"`
	Status              string          `json:"status"`
	OpenedAt            time.Time       `json:"openedAt"`
	DueAt               time.Time       `json:"dueAt"`
	SLAHours            int             `json:"slaHours"`
	Breached            bool            `json:"breached"`
	Reasons             []historyReason `json:"reasons"`
	DecidedAt           *time.Time      `json:"decidedAt"`
	DecidedByName       *string         `json:"decidedByName"`
	DecidedOnBehalfName *string         `json:"decidedOnBehalfName"`
	DecisionNote        string          `json:"decisionNote"`
	Capacities          []capacityDTO   `json:"capacities"`
}

// buildHistoryReview menyusun kasus untuk penonton p: rincian lamaran lain hanya bila dalam scope, catatan disiplin hanya
// untuk pemegang izin Merah, dan kapasitas memutus (termasuk delegasi) hanya selama kasus terbuka.
func (h *Handler) buildHistoryReview(ctx context.Context, p *auth.Principal, app sqlc.GetApplicationRow, f historyFacts) (*historyReviewDTO, error) {
	rv, err := h.Q.GetHistoryReviewByApplication(ctx, app.ID)
	if platform.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	yellow, red, err := reviewSLAHours(ctx, h.Q, h.OrgID)
	if err != nil {
		return nil, err
	}
	hours := yellow
	if rv.Category == CategoryRed {
		hours = red
	}
	var reasons []historyReason
	_ = json.Unmarshal(rv.Reasons, &reasons)
	scope := map[uuid.UUID]auth.Resource{}
	for _, o := range f.Others {
		job := o.JobID
		scope[o.ID] = auth.Resource{Unit: o.UnitID, Job: &job}
	}
	for _, n := range f.NoShows {
		job := n.JobID
		scope[n.ApplicationID] = auth.Resource{Unit: n.UnitID, Job: &job}
	}
	for i, r := range reasons {
		if r.ApplicationID == nil {
			continue
		}
		res, ok := scope[*r.ApplicationID]
		if !ok || !p.Can(auth.PermApplicationsRead, res) {
			reasons[i].Visible, reasons[i].ApplicationID, reasons[i].JobTitle, reasons[i].Stage = false, nil, "", ""
		}
	}
	res := auth.Resource{Unit: app.UnitID, Job: &app.JobID}
	masked := maskRestricted(historyCategory{Reasons: reasons}, p.Can(auth.PermHistoryRestricted, res)).Reasons
	dto := &historyReviewDTO{ID: rv.ID, Version: rv.Version, Category: rv.Category, Status: rv.Status, OpenedAt: rv.OpenedAt,
		DueAt: rv.OpenedAt.Add(time.Duration(hours) * time.Hour), SLAHours: hours, Breached: rv.Breached, Reasons: masked,
		DecidedAt: rv.DecidedAt, DecidedByName: rv.DecidedByName, DecidedOnBehalfName: rv.DecidedOnBehalfName, DecisionNote: rv.DecisionNote,
		Capacities: []capacityDTO{}}
	if rv.Status == "open" {
		dto.Capacities = approvalCapacities(p, reviewPerm(rv.Category), res, nil, func(uuid.UUID) bool { return false })
	}
	return dto, nil
}

// ---- Keputusan Need Review

type reviewDecisionReq struct {
	Decision        string     `json:"decision"` // clear | reject
	Note            string     `json:"note"`
	ExpectedVersion int32      `json:"expectedVersion"`
	OnBehalfOf      *uuid.UUID `json:"onBehalfOf"`
}

// POST /history-reviews/:id/decide: Kuning butuh history.review, Merah history.review_restricted (atau delegasinya).
// "clear" melepas penahanan; "reject" menolak lamaran lewat jalur reject workflow dengan alasan tercatat.
func (h *Handler) DecideHistoryReview(c *gin.Context) {
	p := auth.Current(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound("Kasus tidak ditemukan."))
		return
	}
	var req reviewDecisionReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	f := map[string]string{}
	if req.Decision != "clear" && req.Decision != "reject" {
		f["decision"] = "Pilih lanjutkan seleksi atau tolak."
	}
	if n := runeLen(req.Note); n < 10 || n > 2000 {
		f["note"] = "Alasan keputusan 10 sampai 2000 karakter."
	}
	if len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	ctx := c.Request.Context()
	var out sqlc.HistoryReview
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		appID, err := q.GetHistoryReviewApp(ctx, sqlc.GetHistoryReviewAppParams{ID: id, OrgID: h.OrgID})
		if platform.IsNoRows(err) {
			return platform.ErrNotFound("Kasus tidak ditemukan.")
		}
		if err != nil {
			return err
		}
		app, err := q.GetApplication(ctx, appID)
		if err != nil {
			return err
		}
		res := auth.Resource{Unit: app.UnitID, Job: &app.JobID}
		if !p.Can(auth.PermApplicationsRead, res) {
			return platform.ErrNotFound("Kasus tidak ditemukan.")
		}
		if _, err := q.LockApplication(ctx, appID); err != nil {
			return err
		}
		rv, err := q.LockHistoryReview(ctx, sqlc.LockHistoryReviewParams{ID: id, OrgID: h.OrgID})
		if err != nil {
			return err
		}
		caps := approvalCapacities(p, reviewPerm(rv.Category), res, nil, func(uuid.UUID) bool { return false })
		capa, err := pickCapacity(caps, req.OnBehalfOf)
		if err != nil {
			return err
		}
		if rv.Status != "open" {
			return platform.ErrConflict("already_decided", "Kasus ini sudah diputus atau lamarannya ditarik.")
		}
		if rv.Version != req.ExpectedVersion {
			return platform.ErrConflict("stale_version", "Kasus sudah diubah orang lain. Muat ulang.")
		}
		note := strings.TrimSpace(req.Note)
		status := "cleared"
		if req.Decision == "reject" {
			status = "rejected"
			if _, err := workflow.Execute(ctx, q, workflow.Command{ExecutionID: uuid.New(), ApplicationID: appID, Kind: "reject",
				Reason: note, BypassHold: true, Source: "history_review", RequestID: platform.RequestID(c),
				Actor: workflow.Actor{UserID: &p.UserID, Kind: "staff", OnBehalfOf: capa.OnBehalfOf}}); err != nil {
				return err
			}
			if err := cancelOpenInterviews(c, q, h.OrgID, p.UserID, appID, "Lamaran ditolak setelah review histori"); err != nil {
				return err
			}
		}
		out, err = q.DecideHistoryReview(ctx, sqlc.DecideHistoryReviewParams{ID: id, Status: status, DecidedBy: &p.UserID,
			DecidedOnBehalfOf: capa.OnBehalfOf, Note: note, ExpectedVersion: req.ExpectedVersion})
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "history_review.decided",
			TargetType: "application", TargetID: appID.String(), ScopeUnit: &app.UnitID, Reason: note, RequestID: platform.RequestID(c),
			Detail: onBehalfDetail(map[string]any{"decision": req.Decision, "category": rv.Category, "reviewId": id.String()}, capa.OnBehalfOf)})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// ---- No-show

type noShowReq struct {
	Kind   string    `json:"kind"`
	RefID  uuid.UUID `json:"refId"`
	Reason string    `json:"reason"`
	Note   string    `json:"note"`
}

// POST /applications/:id/no-shows: hanya untuk interview/undangan ujian lamaran ini yang sudah lewat dan belum dicatat.
func (h *Handler) RecordNoShow(c *gin.Context) {
	app, p, ok := h.loadScopedApplication(c, auth.PermApplicationsMove)
	if !ok {
		return
	}
	var req noShowReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	f := map[string]string{}
	if !slices.Contains(noShowReasons, req.Reason) {
		f["reason"] = "Pilih alasan ketidakhadiran."
	}
	if runeLen(req.Note) > 500 {
		f["note"] = "Catatan maksimal 500 karakter."
	}
	ctx := c.Request.Context()
	opts, err := h.Q.NoShowCandidatesForApplication(ctx, app.ID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	if !slices.ContainsFunc(opts, func(o sqlc.NoShowCandidatesForApplicationRow) bool { return o.Kind == req.Kind && o.RefID == req.RefID }) {
		f["refId"] = "Jadwal belum lewat, bukan milik lamaran ini, atau sudah dicatat."
	}
	if len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	var out sqlc.NoShowRecord
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		var err error
		out, err = q.InsertNoShow(ctx, sqlc.InsertNoShowParams{OrgID: h.OrgID, ApplicationID: app.ID, CandidateUserID: app.CandidateUserID,
			Kind: req.Kind, RefID: req.RefID, Reason: req.Reason, Note: strings.TrimSpace(req.Note), RecordedBy: p.UserID})
		if platform.IsNoRows(err) {
			return platform.ErrConflict("already_recorded", "Ketidakhadiran ini sudah dicatat.")
		}
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "application.no_show",
			TargetType: "application", TargetID: app.ID.String(), ScopeUnit: &app.UnitID, RequestID: platform.RequestID(c),
			Detail: map[string]any{"kind": req.Kind, "reason": req.Reason}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, out)
}

// ---- Data eks-karyawan

type formerReq struct {
	NIK                  string  `json:"nik"`
	FullName             string  `json:"fullName"`
	EmployeeNo           string  `json:"employeeNo"`
	LastPosition         string  `json:"lastPosition"`
	LastUnit             string  `json:"lastUnit"`
	EndedOn              string  `json:"endedOn"`
	EndReason            string  `json:"endReason"`
	RehireStatus         string  `json:"rehireStatus"`
	DisciplinaryVerified bool    `json:"disciplinaryVerified"`
	DisciplinaryNote     string  `json:"disciplinaryNote"`
	AffectedTrack        *string `json:"affectedTrack"`
	ValidUntil           *string `json:"validUntil"`
	EvidenceRef          string  `json:"evidenceRef"`
	ExpectedVersion      int32   `json:"expectedVersion"`
}

type formerParsed struct {
	nik                    string
	endedOn                time.Time
	validUntil             *time.Time
	track                  *string
	full, empNo, pos, unit string
	note, evidence         string
}

// validateFormer: aturan tanpa database. withNIK=false untuk ubah (NIK tidak dapat diganti).
func validateFormer(r formerReq, withNIK bool) (formerParsed, map[string]string) {
	f := map[string]string{}
	out := formerParsed{full: strings.TrimSpace(r.FullName), empNo: strings.TrimSpace(r.EmployeeNo), pos: strings.TrimSpace(r.LastPosition),
		unit: strings.TrimSpace(r.LastUnit), note: strings.TrimSpace(r.DisciplinaryNote), evidence: strings.TrimSpace(r.EvidenceRef)}
	if withNIK {
		nik, err := identity.Normalize(r.NIK)
		if err != nil {
			f["nik"] = "NIK harus 16 digit angka."
		}
		out.nik = nik
	}
	if n := utf8.RuneCountInString(out.full); n < 1 || n > 200 {
		f["fullName"] = "Nama 1 sampai 200 karakter."
	}
	if utf8.RuneCountInString(out.empNo) > 50 {
		f["employeeNo"] = "Nomor karyawan maksimal 50 karakter."
	}
	if utf8.RuneCountInString(out.pos) > 200 || utf8.RuneCountInString(out.unit) > 200 {
		f["lastPosition"] = "Jabatan dan unit terakhir maksimal 200 karakter."
	}
	d, err := time.Parse("2006-01-02", strings.TrimSpace(r.EndedOn))
	if err != nil {
		f["endedOn"] = "Tanggal berakhir wajib, format TTTT-BB-HH."
	}
	out.endedOn = d
	if !slices.Contains(endReasons, r.EndReason) {
		f["endReason"] = "Pilih alasan berakhir hubungan kerja."
	}
	if !slices.Contains(rehireValues, r.RehireStatus) {
		f["rehireStatus"] = "Pilih status rehire."
	}
	if r.AffectedTrack != nil && *r.AffectedTrack != "" {
		if !trackCodeRe.MatchString(*r.AffectedTrack) {
			f["affectedTrack"] = msgTrackUnknown
		}
		t := *r.AffectedTrack
		out.track = &t
	}
	if r.ValidUntil != nil && strings.TrimSpace(*r.ValidUntil) != "" {
		v, err := time.Parse("2006-01-02", strings.TrimSpace(*r.ValidUntil))
		if err != nil {
			f["validUntil"] = "Format tanggal TTTT-BB-HH."
		} else if err == nil && !out.endedOn.IsZero() && v.Before(out.endedOn) {
			f["validUntil"] = "Masa berlaku tidak boleh sebelum tanggal berakhir."
		}
		out.validUntil = &v
	}
	if utf8.RuneCountInString(out.note) > 1000 {
		f["disciplinaryNote"] = "Catatan maksimal 1000 karakter."
	}
	if utf8.RuneCountInString(out.evidence) > 300 {
		f["evidenceRef"] = "Rujukan bukti maksimal 300 karakter."
	}
	// BRD 4.2: pembatasan wajib berdasar bukti dan alasan; tidak ada blacklist tanpa dasar.
	if r.DisciplinaryVerified && (utf8.RuneCountInString(out.note) < 5 || out.evidence == "") {
		f["disciplinaryNote"] = "Disiplin terverifikasi wajib disertai catatan (min. 5 karakter) dan rujukan bukti."
	}
	return out, f
}

type formerDTO struct {
	sqlc.FormerEmployee
	NIKMasked     string  `json:"nikMasked"`
	UpdatedByName *string `json:"updatedByName,omitempty"`
}

func maskNIK(last4 string) string { return strings.Repeat("*", 12) + last4 }

func (h *Handler) requireHistoryManage(c *gin.Context) (*auth.Principal, bool) {
	p := auth.Current(c)
	if !p.CanAny(auth.PermHistoryManage) {
		platform.Fail(c, platform.ErrForbidden())
		return p, false
	}
	return p, true
}

// GET /history/former-employees?q=&nik=&archived=true
func (h *Handler) ListFormerEmployees(c *gin.Context) {
	if _, ok := h.requireHistoryManage(c); !ok {
		return
	}
	params := sqlc.ListFormerEmployeesParams{OrgID: h.OrgID, IncludeArchived: c.Query("archived") == "true"}
	if v := strings.TrimSpace(c.Query("nik")); v != "" {
		nik, err := identity.Normalize(v)
		if err != nil {
			platform.Fail(c, platform.ErrValidation(map[string]string{"nik": "NIK harus 16 digit angka."}))
			return
		}
		params.NikBlindIndex = h.Keys.BlindIndex(nik)
	}
	if v := strings.TrimSpace(c.Query("q")); v != "" {
		params.Q = &v
	}
	rows, err := h.Q.ListFormerEmployees(c.Request.Context(), params)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	items := make([]formerDTO, 0, len(rows))
	for _, r := range rows {
		name := r.UpdatedByName
		items = append(items, formerDTO{FormerEmployee: sqlc.FormerEmployee{ID: r.ID, OrgID: r.OrgID, NikLast4: r.NikLast4, FullName: r.FullName,
			EmployeeNo: r.EmployeeNo, LastPosition: r.LastPosition, LastUnit: r.LastUnit, EndedOn: r.EndedOn, EndReason: r.EndReason,
			RehireStatus: r.RehireStatus, DisciplinaryVerified: r.DisciplinaryVerified, DisciplinaryNote: r.DisciplinaryNote,
			AffectedTrack: r.AffectedTrack, ValidUntil: r.ValidUntil, EvidenceRef: r.EvidenceRef, Source: r.Source, Version: r.Version,
			CreatedBy: r.CreatedBy, UpdatedBy: r.UpdatedBy, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt, ArchivedAt: r.ArchivedAt,
			ArchiveReason: r.ArchiveReason}, NIKMasked: maskNIK(r.NikLast4), UpdatedByName: &name})
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) insertFormer(ctx context.Context, q *sqlc.Queries, actor uuid.UUID, v formerParsed, r formerReq, source string) (sqlc.FormerEmployee, error) {
	return q.InsertFormerEmployee(ctx, sqlc.InsertFormerEmployeeParams{OrgID: h.OrgID, NikBlindIndex: h.Keys.BlindIndex(v.nik),
		BlindKeyVersion: int32(h.Keys.IndexVersion), NikLast4: v.nik[12:], FullName: v.full, EmployeeNo: v.empNo, LastPosition: v.pos,
		LastUnit: v.unit, EndedOn: v.endedOn, EndReason: r.EndReason, RehireStatus: r.RehireStatus, DisciplinaryVerified: r.DisciplinaryVerified,
		DisciplinaryNote: v.note, AffectedTrack: v.track, ValidUntil: v.validUntil, EvidenceRef: v.evidence, Source: source, Actor: actor})
}

func (h *Handler) updateFormer(ctx context.Context, q *sqlc.Queries, actor, id uuid.UUID, version int32, v formerParsed, r formerReq, source string) (sqlc.FormerEmployee, error) {
	return q.UpdateFormerEmployee(ctx, sqlc.UpdateFormerEmployeeParams{ID: id, OrgID: h.OrgID, FullName: v.full, EmployeeNo: v.empNo,
		LastPosition: v.pos, LastUnit: v.unit, EndedOn: v.endedOn, EndReason: r.EndReason, RehireStatus: r.RehireStatus,
		DisciplinaryVerified: r.DisciplinaryVerified, DisciplinaryNote: v.note, AffectedTrack: v.track, ValidUntil: v.validUntil,
		EvidenceRef: v.evidence, Source: source, Actor: actor, ExpectedVersion: version})
}

func formerAudit(r sqlc.FormerEmployee) map[string]any {
	return map[string]any{"rehireStatus": r.RehireStatus, "disciplinaryVerified": r.DisciplinaryVerified, "endReason": r.EndReason,
		"affectedTrack": r.AffectedTrack, "validUntil": r.ValidUntil, "version": r.Version}
}

// POST /history/former-employees
func (h *Handler) CreateFormerEmployee(c *gin.Context) {
	p, ok := h.requireHistoryManage(c)
	if !ok {
		return
	}
	var req formerReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	v, f := validateFormer(req, true)
	ctx := c.Request.Context()
	if err := h.formerTrackKnown(ctx, h.Q, v, f); err != nil {
		platform.Fail(c, err)
		return
	}
	if len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	var out sqlc.FormerEmployee
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		var err error
		out, err = h.insertFormer(ctx, q, p.UserID, v, req, "manual")
		if platform.IsNoRows(err) {
			return platform.ErrConflict("nik_exists", "Data eks-karyawan dengan NIK ini sudah ada. Ubah data yang ada.")
		}
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "history.former_employee_created",
			TargetType: "former_employee", TargetID: out.ID.String(), RequestID: platform.RequestID(c), Detail: formerAudit(out)})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, formerDTO{FormerEmployee: out, NIKMasked: maskNIK(out.NikLast4)})
}

// PUT /history/former-employees/:id (NIK tidak dapat diubah; expectedVersion wajib)
func (h *Handler) UpdateFormerEmployee(c *gin.Context) {
	p, ok := h.requireHistoryManage(c)
	if !ok {
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound("Data tidak ditemukan."))
		return
	}
	var req formerReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	v, f := validateFormer(req, false)
	ctx := c.Request.Context()
	if err := h.formerTrackKnown(ctx, h.Q, v, f); err != nil {
		platform.Fail(c, err)
		return
	}
	if len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	var out sqlc.FormerEmployee
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		cur, err := q.LockFormerEmployee(ctx, sqlc.LockFormerEmployeeParams{ID: id, OrgID: h.OrgID})
		if platform.IsNoRows(err) || (err == nil && cur.ArchivedAt != nil) {
			return platform.ErrNotFound("Data tidak ditemukan.")
		}
		if err != nil {
			return err
		}
		out, err = h.updateFormer(ctx, q, p.UserID, id, req.ExpectedVersion, v, req, "manual")
		if platform.IsNoRows(err) {
			return platform.ErrConflict("stale_version", "Data sudah diubah orang lain. Muat ulang.")
		}
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "history.former_employee_updated",
			TargetType: "former_employee", TargetID: id.String(), RequestID: platform.RequestID(c), Detail: formerAudit(out)})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, formerDTO{FormerEmployee: out, NIKMasked: maskNIK(out.NikLast4)})
}

// POST /history/former-employees/:id/archive {reason, expectedVersion}
func (h *Handler) ArchiveFormerEmployee(c *gin.Context) {
	p, ok := h.requireHistoryManage(c)
	if !ok {
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound("Data tidak ditemukan."))
		return
	}
	var req struct {
		Reason          string `json:"reason"`
		ExpectedVersion int32  `json:"expectedVersion"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	if n := runeLen(req.Reason); n < 5 || n > 500 {
		platform.Fail(c, platform.ErrValidation(map[string]string{"reason": "Alasan 5 sampai 500 karakter."}))
		return
	}
	ctx := c.Request.Context()
	var out sqlc.FormerEmployee
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		if _, err := q.LockFormerEmployee(ctx, sqlc.LockFormerEmployeeParams{ID: id, OrgID: h.OrgID}); platform.IsNoRows(err) {
			return platform.ErrNotFound("Data tidak ditemukan.")
		} else if err != nil {
			return err
		}
		var err error
		out, err = q.ArchiveFormerEmployee(ctx, sqlc.ArchiveFormerEmployeeParams{ID: id, OrgID: h.OrgID, Reason: strings.TrimSpace(req.Reason),
			Actor: p.UserID, ExpectedVersion: req.ExpectedVersion})
		if platform.IsNoRows(err) {
			return platform.ErrConflict("stale_version", "Data sudah diubah atau diarsipkan. Muat ulang.")
		}
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "history.former_employee_archived",
			TargetType: "former_employee", TargetID: id.String(), Reason: out.ArchiveReason, RequestID: platform.RequestID(c)})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, formerDTO{FormerEmployee: out, NIKMasked: maskNIK(out.NikLast4)})
}

// Kolom CSV impor (urutan bebas, judul wajib; pemisah koma atau titik koma).
var importColumns = []string{"nik", "nama", "no_karyawan", "jabatan_terakhir", "unit_terakhir", "tanggal_berakhir", "alasan_berakhir",
	"status_rehire", "disiplin_terverifikasi", "catatan_disiplin", "track_terdampak", "berlaku_sampai", "rujukan_bukti"}

const maxImportRows = 5000

type importRow struct {
	Row       int    `json:"row"`
	NIKMasked string `json:"nikMasked"`
	Outcome   string `json:"outcome"` // created | updated | unchanged | error
	Message   string `json:"message,omitempty"`
}

// parseImport mengurai CSV menjadi permintaan per baris. Galat struktur (kolom wajib hilang) mengembalikan error.
func parseImport(text string) ([]formerReq, error) {
	text = strings.TrimPrefix(text, "\ufeff")
	first, _, _ := strings.Cut(text, "\n")
	r := csv.NewReader(strings.NewReader(text))
	if strings.Count(first, ";") > strings.Count(first, ",") {
		r.Comma = ';'
	}
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true
	header, err := r.Read()
	if err != nil {
		return nil, platform.ErrValidation(map[string]string{"csv": "Berkas CSV kosong atau tidak terbaca."})
	}
	idx := map[string]int{}
	for i, h := range header {
		idx[strings.ToLower(strings.TrimSpace(h))] = i
	}
	for _, need := range []string{"nik", "nama", "tanggal_berakhir", "alasan_berakhir", "status_rehire"} {
		if _, ok := idx[need]; !ok {
			return nil, platform.ErrValidation(map[string]string{"csv": "Kolom wajib tidak ada: " + need + ". Kolom yang dikenal: " + strings.Join(importColumns, ", ")})
		}
	}
	get := func(rec []string, k string) string {
		if i, ok := idx[k]; ok && i < len(rec) {
			return strings.TrimSpace(rec[i])
		}
		return ""
	}
	out := []formerReq{}
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, platform.ErrValidation(map[string]string{"csv": "Baris CSV rusak: " + err.Error()})
		}
		if len(out) >= maxImportRows {
			return nil, platform.ErrValidation(map[string]string{"csv": "Maksimal 5000 baris per impor."})
		}
		track, valid := get(rec, "track_terdampak"), get(rec, "berlaku_sampai")
		disc := strings.ToLower(get(rec, "disiplin_terverifikasi"))
		out = append(out, formerReq{NIK: get(rec, "nik"), FullName: get(rec, "nama"), EmployeeNo: get(rec, "no_karyawan"),
			LastPosition: get(rec, "jabatan_terakhir"), LastUnit: get(rec, "unit_terakhir"), EndedOn: get(rec, "tanggal_berakhir"),
			EndReason: get(rec, "alasan_berakhir"), RehireStatus: get(rec, "status_rehire"), DisciplinaryVerified: disc == "ya" || disc == "true" || disc == "1",
			DisciplinaryNote: get(rec, "catatan_disiplin"), AffectedTrack: &track, ValidUntil: &valid, EvidenceRef: get(rec, "rujukan_bukti")})
	}
	return out, nil
}

func sameFormer(cur sqlc.FormerEmployee, v formerParsed, r formerReq) bool {
	eqStr := func(a *string, b *string) bool { return (a == nil && b == nil) || (a != nil && b != nil && *a == *b) }
	eqDate := func(a, b *time.Time) bool { return (a == nil && b == nil) || (a != nil && b != nil && a.Equal(*b)) }
	return cur.FullName == v.full && cur.EmployeeNo == v.empNo && cur.LastPosition == v.pos && cur.LastUnit == v.unit &&
		cur.EndedOn.Equal(v.endedOn) && cur.EndReason == r.EndReason && cur.RehireStatus == r.RehireStatus &&
		cur.DisciplinaryVerified == r.DisciplinaryVerified && cur.DisciplinaryNote == v.note && eqStr(cur.AffectedTrack, v.track) &&
		eqDate(cur.ValidUntil, v.validUntil) && cur.EvidenceRef == v.evidence
}

// POST /history/former-employees/import {csv, commit}: commit=false hanya pratinjau. Idempoten: NIK yang sama
// memperbarui data aktif bila berbeda, tidak berubah bila sama. Semua baris sah ditulis dalam satu transaksi.
func (h *Handler) ImportFormerEmployees(c *gin.Context) {
	p, ok := h.requireHistoryManage(c)
	if !ok {
		return
	}
	var req struct {
		CSV    string `json:"csv"`
		Commit bool   `json:"commit"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	rows, err := parseImport(req.CSV)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	ctx := c.Request.Context()
	results := make([]importRow, 0, len(rows))
	counts := map[string]int{}
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		seen := map[string]int{}
		for i, r := range rows {
			line := i + 2
			v, f := validateFormer(r, true)
			if err := h.formerTrackKnown(ctx, q, v, f); err != nil {
				return err
			}
			res := importRow{Row: line}
			if v.nik != "" && len(v.nik) == 16 {
				res.NIKMasked = maskNIK(v.nik[12:])
			}
			if prev, dup := seen[v.nik]; dup && v.nik != "" {
				f["nik"] = "NIK ganda di berkas (baris " + strconv.Itoa(prev) + ")."
			}
			if len(f) > 0 {
				msgs := []string{}
				for _, k := range []string{"nik", "fullName", "endedOn", "endReason", "rehireStatus", "affectedTrack", "validUntil", "disciplinaryNote", "evidenceRef", "employeeNo", "lastPosition"} {
					if m, ok := f[k]; ok {
						msgs = append(msgs, m)
					}
				}
				res.Outcome, res.Message = "error", strings.Join(msgs, " ")
				results = append(results, res)
				counts["error"]++
				continue
			}
			seen[v.nik] = line
			cur, err := q.GetActiveFormerEmployeeByBlindIndex(ctx, sqlc.GetActiveFormerEmployeeByBlindIndexParams{OrgID: h.OrgID,
				NikBlindIndex: h.Keys.BlindIndex(v.nik), BlindKeyVersion: int32(h.Keys.IndexVersion)})
			switch {
			case platform.IsNoRows(err):
				res.Outcome = "created"
				if req.Commit {
					if _, err := h.insertFormer(ctx, q, p.UserID, v, r, "import"); err != nil {
						return err
					}
				}
			case err != nil:
				return err
			case sameFormer(cur, v, r):
				res.Outcome = "unchanged"
			default:
				res.Outcome = "updated"
				if req.Commit {
					if _, err := h.updateFormer(ctx, q, p.UserID, cur.ID, cur.Version, v, r, "import"); err != nil {
						return err
					}
				}
			}
			counts[res.Outcome]++
			results = append(results, res)
		}
		if !req.Commit {
			return nil
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "history.former_employee_import",
			TargetType: "former_employee", RequestID: platform.RequestID(c),
			Detail: map[string]any{"created": counts["created"], "updated": counts["updated"], "unchanged": counts["unchanged"], "errors": counts["error"]}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"committed": req.Commit, "rows": results, "created": counts["created"], "updated": counts["updated"],
		"unchanged": counts["unchanged"], "errors": counts["error"]})
}

// ---- Keberatan kandidat

type objectionReq struct {
	Body       string     `json:"body"`
	DocumentID *uuid.UUID `json:"documentId"`
}

// POST /me/applications/:id/objections: untuk lamaran yang ditolak, atau yang sedang/pernah ditinjau histori.
func (h *Handler) SubmitObjection(c *gin.Context) {
	p := auth.Current(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound("Lamaran tidak ditemukan."))
		return
	}
	var req objectionReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	if n := runeLen(req.Body); n < 20 || n > 4000 {
		platform.Fail(c, platform.ErrValidation(map[string]string{"body": "Uraikan keberatan Anda, 20 sampai 4000 karakter."}))
		return
	}
	ctx := c.Request.Context()
	var out sqlc.CandidateObjection
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		app, err := q.LockApplication(ctx, id)
		if platform.IsNoRows(err) || (err == nil && app.CandidateUserID != p.UserID) {
			return platform.ErrNotFound("Lamaran tidak ditemukan.")
		}
		if err != nil {
			return err
		}
		subject := ""
		if app.Status == "rejected" {
			subject = "rejection"
		} else if _, err := q.GetHistoryReviewByApplication(ctx, id); err == nil {
			subject = "history_review"
		} else if !platform.IsNoRows(err) {
			return err
		}
		if subject == "" {
			return platform.ErrConflict("objection_not_allowed", "Keberatan dapat diajukan untuk lamaran yang ditolak atau sedang/pernah diverifikasi administrasi.")
		}
		if req.DocumentID != nil {
			if _, err := q.GetOwnedCleanDocument(ctx, sqlc.GetOwnedCleanDocumentParams{ID: *req.DocumentID, OwnerUserID: p.UserID}); platform.IsNoRows(err) {
				return platform.ErrValidation(map[string]string{"documentId": "Dokumen tidak ditemukan atau belum lolos pemeriksaan."})
			} else if err != nil {
				return err
			}
		}
		out, err = q.InsertObjection(ctx, sqlc.InsertObjectionParams{OrgID: h.OrgID, ApplicationID: id, CandidateUserID: p.UserID,
			UnitID: app.UnitID, Subject: subject, Body: strings.TrimSpace(req.Body), DocumentID: req.DocumentID})
		if platform.IsNoRows(err) {
			return platform.ErrConflict("objection_open", "Keberatan untuk lamaran ini masih diproses.")
		}
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "candidate", Action: "objection.submitted",
			TargetType: "application", TargetID: id.String(), ScopeUnit: &app.UnitID, RequestID: platform.RequestID(c),
			Detail: map[string]any{"objectionId": out.ID.String(), "subject": subject, "withDocument": req.DocumentID != nil}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, candidateObjection(out))
}

type candidateObjectionDTO struct {
	ID         uuid.UUID  `json:"id"`
	Subject    string     `json:"subject"`
	Body       string     `json:"body"`
	Status     string     `json:"status"`
	Outcome    *string    `json:"outcome"`
	Response   string     `json:"response"`
	Reopened   bool       `json:"reopened"`
	CreatedAt  time.Time  `json:"createdAt"`
	ResolvedAt *time.Time `json:"resolvedAt"`
}

func candidateObjection(o sqlc.CandidateObjection) candidateObjectionDTO {
	return candidateObjectionDTO{ID: o.ID, Subject: o.Subject, Body: o.Body, Status: o.Status, Outcome: o.Outcome, Response: o.Response,
		Reopened: o.Reopened, CreatedAt: o.CreatedAt, ResolvedAt: o.ResolvedAt}
}

// candidateHistoryView: bagian timeline kandidat. Kategori/alasan histori TIDAK ditampilkan; hanya status verifikasi
// administrasi (BRD B.5) dan keberatan.
func (h *Handler) candidateHistoryView(ctx context.Context, app sqlc.GetApplicationRow) (gin.H, error) {
	inReview := false
	hasReview := false
	if rv, err := h.Q.GetHistoryReviewByApplication(ctx, app.ID); err == nil {
		hasReview, inReview = true, rv.Status == "open"
	} else if !platform.IsNoRows(err) {
		return nil, err
	}
	objs, err := h.Q.ListObjectionsForApplication(ctx, app.ID)
	if err != nil {
		return nil, err
	}
	items := make([]candidateObjectionDTO, 0, len(objs))
	open := false
	for _, o := range objs {
		items = append(items, candidateObjection(o))
		open = open || o.Status != "resolved"
	}
	return gin.H{"inReview": inReview, "objections": items, "canObject": !open && (app.Status == "rejected" || hasReview)}, nil
}

// ---- Keberatan: staf

type objectionDTO struct {
	sqlc.ListObjectionsRow
	ReopenEligible bool `json:"reopenEligible"`
}

// reopenEligible: penolakan terakhir otomatis (event) atau lewat review histori, <= 30 hari, dan lowongan masih terbit.
func reopenEligible(ctx context.Context, q *sqlc.Queries, appID, jobID uuid.UUID) (bool, string, error) {
	lr, err := q.LastRejection(ctx, appID)
	if platform.IsNoRows(err) {
		return false, "", nil
	}
	if err != nil {
		return false, "", err
	}
	var rr struct {
		Source string `json:"source"`
	}
	_ = json.Unmarshal(lr.RuleRef, &rr)
	if lr.Trigger != "event" && rr.Source != "history_review" {
		return false, "", nil
	}
	if lr.DbNow.Sub(lr.CreatedAt) > reopenWindow || lr.FromStage == nil {
		return false, "", nil
	}
	job, err := q.GetJob(ctx, jobID)
	if err != nil {
		return false, "", err
	}
	if job.Status != "published" || (job.ClosesAt != nil && !job.ClosesAt.After(lr.DbNow)) {
		return false, "", nil
	}
	return true, *lr.FromStage, nil
}

// GET /objections?all=true
func (h *Handler) ListObjections(c *gin.Context) {
	p := auth.Current(c)
	s := p.Scope(auth.PermObjectionsHandle)
	if s.Empty() {
		platform.Fail(c, platform.ErrForbidden())
		return
	}
	ctx := c.Request.Context()
	rows, err := h.Q.ListObjections(ctx, sqlc.ListObjectionsParams{OrgID: h.OrgID, AllRows: c.Query("all") == "true", OrgWide: s.OrgWide, UnitIds: s.Units, JobIds: s.Jobs})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	hours, err := objectionSLAHours(ctx, h.Q, h.OrgID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	items := make([]objectionDTO, 0, len(rows))
	for _, r := range rows {
		d := objectionDTO{ListObjectionsRow: r}
		if r.Status != "resolved" && r.ApplicationStatus == "rejected" {
			if d.ReopenEligible, _, err = reopenEligible(ctx, h.Q, r.ApplicationID, r.JobID); err != nil {
				platform.Fail(c, err)
				return
			}
		}
		items = append(items, d)
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "slaHours": hours})
}

func (h *Handler) lockScopedObjection(c *gin.Context, q *sqlc.Queries, id uuid.UUID) (sqlc.CandidateObjection, sqlc.GetApplicationRow, error) {
	ctx := c.Request.Context()
	p := auth.Current(c)
	appID, err := q.GetObjectionApp(ctx, sqlc.GetObjectionAppParams{ID: id, OrgID: h.OrgID})
	if platform.IsNoRows(err) {
		return sqlc.CandidateObjection{}, sqlc.GetApplicationRow{}, platform.ErrNotFound("Keberatan tidak ditemukan.")
	}
	if err != nil {
		return sqlc.CandidateObjection{}, sqlc.GetApplicationRow{}, err
	}
	app, err := q.GetApplication(ctx, appID)
	if err != nil {
		return sqlc.CandidateObjection{}, app, err
	}
	if !p.Can(auth.PermObjectionsHandle, auth.Resource{Unit: app.UnitID, Job: &app.JobID}) {
		return sqlc.CandidateObjection{}, app, platform.ErrNotFound("Keberatan tidak ditemukan.")
	}
	if _, err := q.LockApplication(ctx, appID); err != nil {
		return sqlc.CandidateObjection{}, app, err
	}
	o, err := q.LockObjection(ctx, sqlc.LockObjectionParams{ID: id, OrgID: h.OrgID})
	return o, app, err
}

// POST /objections/:id/start {expectedVersion}
func (h *Handler) StartObjection(c *gin.Context) {
	p := auth.Current(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound("Keberatan tidak ditemukan."))
		return
	}
	var req struct {
		ExpectedVersion int32 `json:"expectedVersion"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	ctx := c.Request.Context()
	var out sqlc.CandidateObjection
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		o, app, err := h.lockScopedObjection(c, q, id)
		if err != nil {
			return err
		}
		if o.Status != "open" {
			return platform.ErrConflict("invalid_status", "Keberatan sudah ditinjau atau selesai.")
		}
		out, err = q.StartObjection(ctx, sqlc.StartObjectionParams{ID: id, Actor: &p.UserID, ExpectedVersion: req.ExpectedVersion})
		if platform.IsNoRows(err) {
			return platform.ErrConflict("stale_version", "Keberatan sudah diubah orang lain. Muat ulang.")
		}
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "objection.started",
			TargetType: "application", TargetID: app.ID.String(), ScopeUnit: &app.UnitID, RequestID: platform.RequestID(c),
			Detail: map[string]any{"objectionId": id.String()}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

type resolveReq struct {
	Outcome         string `json:"outcome"` // upheld | dismissed
	Response        string `json:"response"`
	Reopen          bool   `json:"reopen"`
	ExpectedVersion int32  `json:"expectedVersion"`
}

// POST /objections/:id/resolve: tanggapan wajib; reopen hanya untuk keberatan yang dikabulkan atas penolakan yang layak.
func (h *Handler) ResolveObjection(c *gin.Context) {
	p := auth.Current(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound("Keberatan tidak ditemukan."))
		return
	}
	var req resolveReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	f := map[string]string{}
	if req.Outcome != "upheld" && req.Outcome != "dismissed" {
		f["outcome"] = "Pilih dikabulkan atau ditolak."
	}
	if n := runeLen(req.Response); n < 10 || n > 4000 {
		f["response"] = "Tanggapan kepada kandidat 10 sampai 4000 karakter."
	}
	if req.Reopen && req.Outcome != "upheld" {
		f["reopen"] = "Buka kembali hanya untuk keberatan yang dikabulkan."
	}
	if len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	ctx := c.Request.Context()
	var out sqlc.CandidateObjection
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		o, app, err := h.lockScopedObjection(c, q, id)
		if err != nil {
			return err
		}
		if o.Status == "resolved" {
			return platform.ErrConflict("invalid_status", "Keberatan sudah selesai.")
		}
		if o.Version != req.ExpectedVersion {
			return platform.ErrConflict("stale_version", "Keberatan sudah diubah orang lain. Muat ulang.")
		}
		response := strings.TrimSpace(req.Response)
		if req.Reopen {
			ok, stage, err := reopenEligible(ctx, q, app.ID, app.JobID)
			if err != nil {
				return err
			}
			if !ok || app.Status != "rejected" {
				return platform.ErrConflict("reopen_not_allowed", "Lamaran tidak dapat dibuka kembali: hanya penolakan otomatis atau lewat review histori, paling lama 30 hari, dan lowongan masih terbit.")
			}
			if _, err := workflow.Execute(ctx, q, workflow.Command{ExecutionID: uuid.New(), ApplicationID: app.ID, Kind: "reopen", ToStage: stage,
				Reason: "Keberatan dikabulkan: " + response, Source: "objection", RequestID: platform.RequestID(c),
				Actor: workflow.Actor{UserID: &p.UserID, Kind: "staff"}}); err != nil {
				return err
			}
		}
		out, err = q.ResolveObjection(ctx, sqlc.ResolveObjectionParams{ID: id, Outcome: &req.Outcome, Response: response, Reopened: req.Reopen,
			Actor: &p.UserID, ExpectedVersion: req.ExpectedVersion})
		if err != nil {
			return err
		}
		if _, err := platform.Enqueue(ctx, q, h.OrgID, TopicObjectionResolved, "application", app.ID.String(),
			gin.H{"applicationId": app.ID, "objectionId": id}); err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "objection.resolved",
			TargetType: "application", TargetID: app.ID.String(), ScopeUnit: &app.UnitID, Reason: response, RequestID: platform.RequestID(c),
			Detail: map[string]any{"objectionId": id.String(), "outcome": req.Outcome, "reopened": req.Reopen}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}
