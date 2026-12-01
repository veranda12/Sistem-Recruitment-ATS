package app

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"time"

	"ats/db/sqlc"
	"ats/internal/identity"
	"ats/internal/recruitment"
	"ats/internal/workflow"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Generator data UAT histori (pekerjaan 2-2, BRD K-11/UAT-13): kandidat fiktif campuran track dan kategori histori,
// lalu lamaran baru dievaluasi dengan fungsi yang sama dengan alur melamar (recruitment.OpenHistoryReview).
// Data langsung ke database: tanpa email, tanpa login (sandi akun tidak dapat dipakai). Hanya untuk non-produksi.

// HistorySeedRow: satu kandidat UAT dengan ekspektasi dan hasil aktual. Tanpa NIK utuh (hanya 4 digit terakhir).
type HistorySeedRow struct {
	Index         int
	Email         string
	NIKLast4      string
	Track         string
	Scenario      string
	Expected      string
	Actual        string
	ApplicationID uuid.UUID
}

type historyScenario struct {
	name     string
	expected string
}

// 12 skenario per track, berulang: mencakup tiap rule BRD B.4 yang dikerjakan, kebalikannya, dan kombinasi.
var historyScenarios = []historyScenario{
	{"bersih", recruitment.CategoryGreen},
	{"R-H1 ditolak track sama 30 hari lalu", recruitment.CategoryYellow},
	{"ditolak track lain 30 hari lalu", recruitment.CategoryGreen},
	{"ditolak track sama 7 bulan lalu (lewat cooldown)", recruitment.CategoryGreen},
	{"R-H3 no-show tanpa konfirmasi 20 hari lalu", recruitment.CategoryYellow},
	{"no-show sakit 20 hari lalu", recruitment.CategoryGreen},
	{"R-H2 eks-karyawan rehire perlu verifikasi", recruitment.CategoryYellow},
	{"eks-karyawan rehire eligible", recruitment.CategoryGreen},
	{"R-H5 disiplin terverifikasi semua track", recruitment.CategoryRed},
	{"disiplin track lain + rehire tidak (R-H2)", recruitment.CategoryYellow},
	{"disiplin kedaluwarsa + rehire eligible", recruitment.CategoryGreen},
	{"R-H5 + R-H1 (Merah menang)", recruitment.CategoryRed},
}

var uatTracks = []string{"OPERATOR", "STAFF", "MT_S1_D4"}

type uatJob struct {
	id, unit, workflow uuid.UUID
	track              string
}

// uatJobs memilih per track: lowongan sasaran (terbit) dan lowongan riwayat (track sama, berbeda), serta lowongan
// track lain. Track yang hanya punya satu lowongan mendapat salinan tertutup untuk riwayat.
func uatJobs(ctx context.Context, tx pgx.Tx, orgID uuid.UUID, run string) (target, prior, other map[string]uatJob, err error) {
	target, prior, other = map[string]uatJob{}, map[string]uatJob{}, map[string]uatJob{}
	rows, err := tx.Query(ctx, `SELECT id, unit_id, workflow_id, track, status FROM job_openings WHERE org_id = $1 ORDER BY slug`, orgID)
	if err != nil {
		return
	}
	type j struct {
		uatJob
		status string
	}
	all := []j{}
	for rows.Next() {
		var x j
		if err = rows.Scan(&x.id, &x.unit, &x.workflow, &x.track, &x.status); err != nil {
			rows.Close()
			return
		}
		all = append(all, x)
	}
	rows.Close()
	for _, t := range uatTracks {
		for _, x := range all {
			if x.track == t && x.status == "published" {
				target[t] = x.uatJob
				break
			}
		}
		if _, ok := target[t]; !ok {
			return nil, nil, nil, fmt.Errorf("tidak ada lowongan terbit untuk track %s", t)
		}
		for _, x := range all {
			if x.track == t && x.id != target[t].id {
				prior[t] = x.uatJob
				break
			}
		}
		for _, x := range all {
			if x.track != t {
				other[t] = x.uatJob
				break
			}
		}
		if _, ok := prior[t]; !ok {
			var id uuid.UUID
			err = tx.QueryRow(ctx, `INSERT INTO job_openings (org_id, unit_id, location_id, workflow_id, slug, title, employment_type, description,
				requirements, created_by, track, quota, min_education, min_gpa, status)
				SELECT org_id, unit_id, location_id, workflow_id, $2, left(title || ' (riwayat UAT)', 200), employment_type, description, requirements,
				created_by, track, quota, min_education, min_gpa, 'closed' FROM job_openings WHERE id = $1 RETURNING id`,
				target[t].id, "uat-riwayat-"+run+"-"+lower(t)).Scan(&id)
			if err != nil {
				return
			}
			x := target[t]
			x.id = id
			prior[t] = x
		}
	}
	return
}

func lower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		} else if c == '_' {
			b[i] = '-'
		}
	}
	return string(b)
}

// uatApply membuat lamaran di tahap awal workflow aktif lowongan; status/tahap/waktu dapat ditimpa untuk riwayat.
func uatApply(ctx context.Context, tx pgx.Tx, q *sqlc.Queries, orgID, cand uuid.UUID, j uatJob, status string, ago time.Duration) (sqlc.JobApplication, error) {
	wf, err := q.GetWorkflow(ctx, j.workflow)
	if err != nil {
		return sqlc.JobApplication{}, err
	}
	if wf.ActiveVersionID == nil {
		return sqlc.JobApplication{}, errors.New("workflow lowongan belum aktif")
	}
	def, err := workflow.LoadVersion(ctx, q, *wf.ActiveVersionID)
	if err != nil {
		return sqlc.JobApplication{}, err
	}
	app, err := q.InsertApplication(ctx, sqlc.InsertApplicationParams{OrgID: orgID, JobID: j.id, CandidateUserID: cand, UnitID: j.unit,
		WorkflowVersionID: *wf.ActiveVersionID, StageKey: def.Start})
	if err != nil {
		return app, err
	}
	if status == "active" {
		return app, nil
	}
	stage := def.Start
	if status == "rejected" {
		rs, ok := def.RejectStage()
		if !ok {
			return app, errors.New("workflow tanpa tahap penolakan")
		}
		stage = rs.Key
	}
	_, err = tx.Exec(ctx, `UPDATE job_applications SET status = $2, stage_key = $3, stage_entered_at = now() - $4::interval WHERE id = $1`,
		app.ID, status, stage, fmt.Sprintf("%d seconds", int(ago.Seconds())))
	return app, err
}

// SeedHistoryUAT membuat n kandidat (skenario i % 12, track berganti tiap 12) dalam satu transaksi. run membedakan data
// antar-percobaan (email dan NIK). Mengembalikan ekspektasi dan hasil aktual per kandidat.
func SeedHistoryUAT(ctx context.Context, tx pgx.Tx, keys identity.Keys, orgID uuid.UUID, run string, n int) ([]HistorySeedRow, error) {
	q := sqlc.New(tx)
	target, prior, other, err := uatJobs(ctx, tx, orgID, run)
	if err != nil {
		return nil, err
	}
	var actor uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT id FROM users WHERE org_id = $1 AND kind = 'staff' ORDER BY created_at LIMIT 1`, orgID).Scan(&actor); err != nil {
		return nil, err
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(run))
	prefix := h.Sum32() % 10000
	now := time.Now()
	day := 24 * time.Hour
	out := make([]HistorySeedRow, 0, n)
	for i := 0; i < n; i++ {
		sc := historyScenarios[i%len(historyScenarios)]
		track := uatTracks[(i/len(historyScenarios))%len(uatTracks)]
		otherTrack := uatTracks[((i/len(historyScenarios))+1)%len(uatTracks)]
		nik := fmt.Sprintf("32%04d%010d", prefix, i)
		email := fmt.Sprintf("uat-histori-%s-%04d@contoh.test", run, i)
		verified := now
		u, err := q.CreateUser(ctx, sqlc.CreateUserParams{OrgID: orgID, Kind: "candidate", Email: email, DisplayName: fmt.Sprintf("Kandidat UAT %04d", i),
			PasswordHash: "!uat-tanpa-login", EmailVerifiedAt: &verified})
		if err != nil {
			return nil, fmt.Errorf("kandidat %d: %w", i, err)
		}
		s, err := keys.Seal(nik, orgID[:])
		if err != nil {
			return nil, err
		}
		if _, err := q.InsertCandidateIdentity(ctx, sqlc.InsertCandidateIdentityParams{OrgID: orgID, UserID: u.ID, NikCiphertext: s.Ciphertext,
			NikNonce: s.Nonce, KeyVersion: int32(s.KeyVersion), NikBlindIndex: s.BlindIndex, BlindKeyVersion: int32(s.IndexVersion), NikLast4: s.Last4}); err != nil {
			return nil, fmt.Errorf("NIK kandidat %d bentrok (ganti -run): %w", i, err)
		}
		former := func(rehire string, disc bool, track *string, validUntil *time.Time) error {
			note, ev := "", ""
			if disc {
				note, ev = "Pelanggaran K3 berat, terverifikasi HR dan Legal", "SK-UAT-"+run
			}
			_, err := q.InsertFormerEmployee(ctx, sqlc.InsertFormerEmployeeParams{OrgID: orgID, NikBlindIndex: s.BlindIndex, BlindKeyVersion: int32(s.IndexVersion),
				NikLast4: s.Last4, FullName: u.DisplayName, LastPosition: "Operator", LastUnit: "Operasional Pabrik", EndedOn: now.AddDate(-1, 0, 0),
				EndReason: map[bool]string{true: "phk_disiplin", false: "kontrak_habis"}[disc], RehireStatus: rehire, DisciplinaryVerified: disc,
				DisciplinaryNote: note, AffectedTrack: track, ValidUntil: validUntil, EvidenceRef: ev, Source: "import", Actor: actor})
			return err
		}
		switch i % len(historyScenarios) {
		case 1, 11:
			_, err = uatApply(ctx, tx, q, orgID, u.ID, prior[track], "rejected", 30*day)
		case 2:
			_, err = uatApply(ctx, tx, q, orgID, u.ID, other[track], "rejected", 30*day)
		case 3:
			_, err = uatApply(ctx, tx, q, orgID, u.ID, prior[track], "rejected", 210*day)
		case 4, 5:
			var pa sqlc.JobApplication
			if pa, err = uatApply(ctx, tx, q, orgID, u.ID, prior[track], "withdrawn", 20*day); err == nil {
				reason := map[int]string{4: "tanpa_konfirmasi", 5: "sakit"}[i%len(historyScenarios)]
				if _, err = q.InsertNoShow(ctx, sqlc.InsertNoShowParams{OrgID: orgID, ApplicationID: pa.ID, CandidateUserID: u.ID, Kind: "interview",
					RefID: uuid.New(), Reason: reason, RecordedBy: actor}); err == nil {
					_, err = tx.Exec(ctx, `UPDATE no_show_records SET created_at = now() - interval '20 days' WHERE application_id = $1`, pa.ID)
				}
			}
		case 6:
			err = former("perlu_verifikasi", false, nil, nil)
		case 7:
			err = former("eligible", false, nil, nil)
		case 8:
			err = former("tidak", true, nil, nil)
		case 9:
			ot := otherTrack
			err = former("tidak", true, &ot, nil)
		case 10:
			past := now.AddDate(0, -1, 0)
			err = former("eligible", true, nil, &past)
		}
		if err == nil && i%len(historyScenarios) == 11 {
			err = former("tidak", true, nil, nil)
		}
		if err != nil {
			return nil, fmt.Errorf("riwayat kandidat %d: %w", i, err)
		}
		app, err := uatApply(ctx, tx, q, orgID, u.ID, target[track], "active", 0)
		if err != nil {
			return nil, fmt.Errorf("lamaran kandidat %d: %w", i, err)
		}
		got, err := recruitment.OpenHistoryReview(ctx, q, orgID, app, track, time.Now())
		if err != nil {
			return nil, fmt.Errorf("evaluasi kandidat %d: %w", i, err)
		}
		out = append(out, HistorySeedRow{Index: i, Email: email, NIKLast4: s.Last4, Track: track, Scenario: sc.name, Expected: sc.expected,
			Actual: got, ApplicationID: app.ID})
	}
	return out, nil
}
