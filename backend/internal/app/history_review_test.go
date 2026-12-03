package app

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"ats/internal/platform"
	"ats/internal/workflow"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Pekerjaan 2-2 (BRD 4.1-4.5, B.4 R-H1..R-H5, K-03, K-11, UAT-13/19/20).

func formerBody(nik, rehire string, disc bool) map[string]any {
	b := map[string]any{"nik": nik, "fullName": "Eks Karyawan Uji", "lastPosition": "Operator", "lastUnit": "Operasional Pabrik",
		"endedOn": "2025-06-30", "endReason": "kontrak_habis", "rehireStatus": rehire}
	if disc {
		b["endReason"], b["disciplinaryVerified"], b["disciplinaryNote"], b["evidenceRef"] = "phk_disiplin", true, "Pelanggaran K3 berat terverifikasi", "SK-HR-2025-017"
	}
	return b
}

// applyAs: kandidat baru terverifikasi melamar lowongan slug; mengembalikan klien dan ID lamaran.
func (e *env) applyAs(email, nik, slug string) (*client, uuid.UUID) {
	e.t.Helper()
	c := e.registerVerified(email, "Pelamar Uji", nik)
	r := c.do("POST", "/jobs/"+slug+"/apply", nil)
	expect(e.t, r, 201, "apply "+slug)
	return c, uuid.MustParse(idOf(r, "applicationId"))
}

func detailOf(c *client, app uuid.UUID) resp { return c.do("GET", "/applications/"+app.String(), nil) }

func reviewOf(r resp) map[string]any {
	rv, _ := r.Body["historyReview"].(map[string]any)
	return rv
}

// UAT-13 / K-11 skala kecil: generator yang sama dengan historyseed, 36 kandidat (12 skenario x 3 track).
func TestHistoryUATSeed(t *testing.T) {
	e := newEnv(t)
	var rows []HistorySeedRow
	err := platform.WithTx(context.Background(), e.pool, func(tx pgx.Tx) error {
		var err error
		rows, err = SeedHistoryUAT(context.Background(), tx, e.keys, e.orgID, "t1", 36)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.Expected != r.Actual {
			t.Fatalf("kandidat %d (%s, %s): ingin %s, dapat %s", r.Index, r.Track, r.Scenario, r.Expected, r.Actual)
		}
	}
	if n := e.count(`SELECT count(*) FROM history_reviews WHERE category = 'KUNING'`); n != 12 {
		t.Fatalf("kasus Kuning: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM history_reviews WHERE category = 'MERAH'`); n != 6 {
		t.Fatalf("kasus Merah: %d", n)
	}
	if n := e.count(`SELECT count(DISTINCT u.id) FROM users u JOIN candidate_identities i ON i.user_id = u.id WHERE u.email LIKE 'uat-histori-t1-%'`); n != 36 {
		t.Fatalf("akun unik per NIK: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'history_review.opened'`); n != 18 {
		t.Fatalf("audit kasus dibuka: %d", n)
	}
	// Run yang sama ditolak utuh (tanpa duplikasi akun/NIK), transaksi dibatalkan.
	err = platform.WithTx(context.Background(), e.pool, func(tx pgx.Tx) error {
		_, err := SeedHistoryUAT(context.Background(), tx, e.keys, e.orgID, "t1", 2)
		return err
	})
	if err == nil {
		t.Fatal("run ganda harus ditolak")
	}
	if n := e.count(`SELECT count(*) FROM users WHERE email LIKE 'uat-histori-t1-%'`); n != 36 {
		t.Fatalf("run ganda tidak boleh menambah akun: %d", n)
	}
}

func TestNeedReviewHoldDecisionAndSLA(t *testing.T) {
	e := newEnv(t)
	admin := e.client().mustLogin("admin@arunika.example")
	hr := e.client().mustLogin("hr.ops@arunika.example")
	rec := e.client().mustLogin("rekruter.ops@arunika.example")
	r := hr.do("POST", "/history/former-employees", formerBody("3201014507990701", "perlu_verifikasi", false))
	expect(t, r, 201, "data eks-karyawan Kuning")
	if strings.Contains(string(r.Raw), "nikBlindIndex") || r.Body["nikMasked"] != "************0701" {
		t.Fatalf("respons eks-karyawan membocorkan blind index atau tanpa NIK tersamar: %s", r.Raw)
	}
	expect(t, admin.do("POST", "/history/former-employees", formerBody("3201014507990702", "tidak", true)), 201, "data eks-karyawan Merah")

	// Kuning: lamaran ditahan, transisi diblokir, kandidat hanya melihat "verifikasi administrasi".
	candA, a := e.applyAs("hist.a@contoh.test", "3201014507990701", "operator-produksi-karawang")
	det := detailOf(hr, a)
	rv := reviewOf(det)
	if rv == nil || rv["category"] != "KUNING" || rv["status"] != "open" || det.Body["onHold"] != true {
		t.Fatalf("kasus Kuning: %s", det.Raw)
	}
	if caps := rv["capacities"].([]any); len(caps) != 1 {
		t.Fatalf("HR OPS memutus Kuning: %v", caps)
	}
	for _, act := range det.Body["actions"].([]any) {
		if k := act.(map[string]any)["kind"]; k == "manual" || k == "reject" {
			t.Fatalf("aksi pindah tahap harus disembunyikan saat ditahan: %v", act)
		}
	}
	tr := rec.do("POST", "/applications/"+a.String()+"/transitions", map[string]any{"kind": "manual", "to": "ujian", "reason": "lolos berkas", "expectedVersion": det.Body["version"]})
	if tr.errCode() != "history_review_pending" {
		t.Fatalf("transisi saat ditahan: %s", tr.Raw)
	}
	tl := candA.do("GET", "/me/applications/"+a.String()+"/timeline", nil)
	if tl.Body["inReview"] != true || strings.Contains(string(tl.Raw), "KUNING") || strings.Contains(string(tl.Raw), "R-H2") || strings.Contains(string(tl.Raw), "rehire") {
		t.Fatalf("timeline kandidat: %s", tl.Raw)
	}
	rid := rv["id"].(string)
	expectFieldErr(t, hr.do("POST", "/history-reviews/"+rid+"/decide", map[string]any{"decision": "clear", "note": "ok", "expectedVersion": rv["version"]}), "note", "alasan pendek")
	if r := hr.do("POST", "/history-reviews/"+rid+"/decide", map[string]any{"decision": "clear", "note": "Verifikasi rehire selesai", "expectedVersion": 99}); r.errCode() != "stale_version" {
		t.Fatalf("versi basi: %s", r.Raw)
	}
	expect(t, hr.do("POST", "/history-reviews/"+rid+"/decide", map[string]any{"decision": "clear", "note": "Verifikasi rehire selesai, layak lanjut", "expectedVersion": rv["version"]}), 200, "lanjutkan seleksi")
	if r := hr.do("POST", "/history-reviews/"+rid+"/decide", map[string]any{"decision": "clear", "note": "Verifikasi rehire selesai", "expectedVersion": 2}); r.errCode() != "already_decided" {
		t.Fatalf("putus ulang: %s", r.Raw)
	}
	det = detailOf(rec, a)
	expect(t, rec.do("POST", "/applications/"+a.String()+"/transitions", map[string]any{"kind": "manual", "to": "ujian", "reason": "lolos berkas", "expectedVersion": det.Body["version"]}), 200, "transisi setelah dilepas")

	// Merah: catatan disiplin hanya untuk pemegang history.review_restricted; HR Admin tidak dapat memutus.
	_, b := e.applyAs("hist.b@contoh.test", "3201014507990702", "operator-produksi-karawang")
	rb := reviewOf(detailOf(hr, b))
	if rb["category"] != "MERAH" {
		t.Fatalf("kasus Merah: %v", rb)
	}
	reasons := rb["reasons"].([]any)
	last := reasons[len(reasons)-1].(map[string]any)
	if last["masked"] != true || last["disciplinaryNote"] != nil || len(rb["capacities"].([]any)) != 0 {
		t.Fatalf("HR OPS: catatan disamarkan dan tanpa kapasitas: %v", rb)
	}
	if r := hr.do("POST", "/history-reviews/"+rb["id"].(string)+"/decide", map[string]any{"decision": "clear", "note": "Coba putus Merah", "expectedVersion": rb["version"]}); r.Status != 403 {
		t.Fatalf("HR OPS memutus Merah harus 403: %s", r.Raw)
	}
	ab := reviewOf(detailOf(admin, b))
	al := ab["reasons"].([]any)[len(ab["reasons"].([]any))-1].(map[string]any)
	if al["disciplinaryNote"] != "Pelanggaran K3 berat terverifikasi" || len(ab["capacities"].([]any)) != 1 {
		t.Fatalf("Super Admin melihat catatan dan dapat memutus: %v", ab)
	}

	// SLA Merah 72 jam: belum lewat pada 49 jam, lewat pada 73 jam; pengingat ke pemegang izin Merah, eskalasi ke HR+admin.
	if n := e.sweep(49 * time.Hour); n != 0 {
		t.Fatalf("Merah belum lewat SLA pada 49 jam: %d", n)
	}
	if n := e.sweep(73 * time.Hour); n != 1 {
		t.Fatalf("Merah lewat SLA pada 73 jam: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM approval_sla_breaches WHERE subject_type = 'history_review' AND sla_hours = 72`); n != 1 {
		t.Fatalf("breach review Merah: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM outbox WHERE topic = 'approval.sla_escalated' AND aggregate_type = 'history_review'`); n != 2 {
		t.Fatalf("eskalasi review: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM outbox WHERE topic = 'approval.sla_reminder' AND aggregate_type = 'history_review' AND payload->>'userId' = $1`, e.userID("admin@arunika.example").String()); n != 1 {
		t.Fatalf("pengingat ke pemutus Merah: %d", n)
	}
	if st := e.scalar(`SELECT status FROM job_applications WHERE id = $1`, b); st != "active" {
		t.Fatalf("lewat SLA tidak boleh mengubah lamaran: %v", st)
	}
	expect(t, admin.do("POST", "/history-reviews/"+ab["id"].(string)+"/decide", map[string]any{"decision": "reject", "note": "Disiplin K3 relevan untuk posisi operator", "expectedVersion": ab["version"]}), 200, "tolak Merah")
	if st := e.scalar(`SELECT status FROM job_applications WHERE id = $1`, b); st != "rejected" {
		t.Fatalf("lamaran harus ditolak: %v", st)
	}
	if n := e.count(`SELECT count(*) FROM transition_history WHERE application_id = $1 AND trigger = 'reject' AND rule_ref->>'source' = 'history_review'`, b); n != 1 {
		t.Fatalf("transisi penolakan bersumber review: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'history_review.decided'`); n != 2 {
		t.Fatalf("audit keputusan: %d", n)
	}

	// Penarikan saat ditahan menutup kasus.
	expect(t, hr.do("POST", "/history/former-employees", formerBody("3201014507990703", "perlu_verifikasi", false)), 201, "data eks-karyawan C")
	candC, cApp := e.applyAs("hist.c@contoh.test", "3201014507990703", "operator-produksi-karawang")
	tlc := candC.do("GET", "/me/applications/"+cApp.String()+"/timeline", nil)
	expect(t, candC.do("POST", "/me/applications/"+cApp.String()+"/withdraw", map[string]any{"reason": "Diterima di tempat lain", "version": tlc.Body["version"]}), 200, "tarik lamaran")
	if st := e.scalar(`SELECT status FROM history_reviews WHERE application_id = $1`, cApp); st != "withdrawn" {
		t.Fatalf("kasus harus withdrawn: %v", st)
	}
}

func TestNoShowAndObjectionReopen(t *testing.T) {
	e := newEnv(t)
	hr := e.client().mustLogin("hr.ops@arunika.example")
	rec := e.client().mustLogin("rekruter.ops@arunika.example")
	recID := e.userID("rekruter.ops@arunika.example")

	candD, d := e.applyAs("hist.d@contoh.test", "3201014507990801", "operator-produksi-karawang")
	if _, err := e.exec(workflow.Command{ExecutionID: uuid.New(), ApplicationID: d, Kind: "manual", ToStage: "ujian", Actor: workflow.Actor{UserID: &recID, Kind: "staff"}}); err != nil {
		t.Fatal(err)
	}
	// No-show interview yang sudah lewat (fixture SQL: API menolak jadwal lampau).
	var iv uuid.UUID
	if err := e.pool.QueryRow(t.Context(), `INSERT INTO interviews (org_id, application_id, starts_at, ends_at, timezone, mode, created_by)
		VALUES ($1, $2, now() - interval '2 days', now() - interval '2 days' + interval '1 hour', 'Asia/Jakarta', 'onsite', $3) RETURNING id`, e.orgID, d, recID).Scan(&iv); err != nil {
		t.Fatal(err)
	}
	opts := detailOf(rec, d).Body["noShowOptions"].([]any)
	if len(opts) != 1 || opts[0].(map[string]any)["refId"] != iv.String() {
		t.Fatalf("opsi no-show: %v", opts)
	}
	expectFieldErr(t, rec.do("POST", "/applications/"+d.String()+"/no-shows", map[string]any{"kind": "interview", "refId": uuid.New(), "reason": "sakit"}), "refId", "ref bukan milik lamaran")
	expectFieldErr(t, rec.do("POST", "/applications/"+d.String()+"/no-shows", map[string]any{"kind": "interview", "refId": iv, "reason": "malas"}), "reason", "alasan tidak dikenal")
	expect(t, rec.do("POST", "/applications/"+d.String()+"/no-shows", map[string]any{"kind": "interview", "refId": iv, "reason": "tanpa_konfirmasi", "note": "Tidak bisa dihubungi"}), 201, "catat no-show")
	expectFieldErr(t, rec.do("POST", "/applications/"+d.String()+"/no-shows", map[string]any{"kind": "interview", "refId": iv, "reason": "sakit"}), "refId", "no-show ganda")
	if st := e.scalar(`SELECT status FROM job_applications WHERE id = $1`, d); st != "active" {
		t.Fatalf("no-show tidak boleh menolak otomatis (BRD 7.6): %v", st)
	}
	// Lamaran berikutnya di track sama -> Kuning R-H3 (bukan blacklist, ditahan untuk klarifikasi; UAT-20).
	r := candD.do("POST", "/jobs/operator-forklift-karawang/apply", nil)
	expect(t, r, 201, "lamaran kedua")
	d2 := uuid.MustParse(idOf(r, "applicationId"))
	rv := reviewOf(detailOf(hr, d2))
	if rv == nil || rv["category"] != "KUNING" || !strings.Contains(fmt2(rv["reasons"]), "R-H3") {
		t.Fatalf("R-H3 harus Kuning: %v", rv)
	}

	// Lamaran pertama ditolak OTOMATIS oleh hasil ujian (event), lalu kandidat mengajukan keberatan dan dikabulkan.
	if _, err := e.exec(workflow.Command{ExecutionID: uuid.New(), ApplicationID: d, Kind: "event", Event: "assessment.released", AssessmentKey: "tes-dasar",
		Facts: workflow.Facts{"assessment.status": "released", "assessment.score": 10.0}, Actor: workflow.Actor{Kind: "system"}}); err != nil {
		t.Fatal(err)
	}
	if st := e.scalar(`SELECT status FROM job_applications WHERE id = $1`, d); st != "rejected" {
		t.Fatalf("event skor rendah harus menolak: %v", st)
	}
	expectFieldErr(t, candD.do("POST", "/me/applications/"+d.String()+"/objections", map[string]any{"body": "terlalu pendek"}), "body", "uraian pendek")
	body := "Saya mengalami gangguan koneksi saat ujian dan nilai tidak mencerminkan kemampuan saya."
	expect(t, candD.do("POST", "/me/applications/"+d.String()+"/objections", map[string]any{"body": body}), 201, "ajukan keberatan")
	if r := candD.do("POST", "/me/applications/"+d.String()+"/objections", map[string]any{"body": body}); r.errCode() != "objection_open" {
		t.Fatalf("keberatan ganda: %s", r.Raw)
	}
	tl := candD.do("GET", "/me/applications/"+d.String()+"/timeline", nil)
	if objs := tl.Body["objections"].([]any); len(objs) != 1 || tl.Body["canObject"] != false {
		t.Fatalf("timeline keberatan: %s", tl.Raw)
	}
	expect(t, rec.do("GET", "/objections", nil), 403, "recruiter tanpa objections.handle")
	l := hr.do("GET", "/objections", nil)
	items := l.Body["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["reopenEligible"] != true {
		t.Fatalf("antrean keberatan: %s", l.Raw)
	}
	oid := items[0].(map[string]any)["id"].(string)
	hrti := e.client().mustLogin("hr.ti@arunika.example")
	expect(t, hrti.do("POST", "/objections/"+oid+"/start", map[string]any{"expectedVersion": 1}), 404, "HR TI di luar scope")
	expect(t, hr.do("POST", "/objections/"+oid+"/start", map[string]any{"expectedVersion": 1}), 200, "mulai tinjau")
	expectFieldErr(t, hr.do("POST", "/objections/"+oid+"/resolve", map[string]any{"outcome": "dismissed", "response": "Ok", "reopen": true, "expectedVersion": 2}), "reopen", "reopen tanpa dikabulkan")
	if r := hr.do("POST", "/objections/"+oid+"/resolve", map[string]any{"outcome": "upheld", "response": "Log server membuktikan gangguan.", "reopen": true, "expectedVersion": 1}); r.errCode() != "stale_version" {
		t.Fatalf("versi basi: %s", r.Raw)
	}
	expect(t, hr.do("POST", "/objections/"+oid+"/resolve", map[string]any{"outcome": "upheld", "response": "Log server membuktikan gangguan; Anda dijadwalkan ujian ulang.", "reopen": true, "expectedVersion": 2}), 200, "kabulkan + buka kembali")
	if st := e.scalar(`SELECT status || '/' || stage_key FROM job_applications WHERE id = $1`, d); st != "active/ujian" {
		t.Fatalf("lamaran dibuka kembali ke tahap ujian: %v", st)
	}
	if n := e.count(`SELECT count(*) FROM transition_history WHERE application_id = $1 AND trigger = 'reopen' AND rule_ref->>'source' = 'objection'`, d); n != 1 {
		t.Fatalf("transisi reopen: %d", n)
	}
	e.worker.Drain(context.Background())
	if n := e.count(`SELECT count(*) FROM notifications WHERE template_key = 'objection_resolved' AND user_id = (SELECT candidate_user_id FROM job_applications WHERE id = $1)`, d); n != 1 {
		t.Fatalf("kandidat diberi tahu: %d", n)
	}
	tl = candD.do("GET", "/me/applications/"+d.String()+"/timeline", nil)
	if !strings.Contains(string(tl.Raw), "Log server membuktikan gangguan") {
		t.Fatalf("tanggapan terlihat kandidat: %s", tl.Raw)
	}

	// Penolakan MANUAL tidak dapat dibuka kembali lewat keberatan; keberatan tetap dapat dijawab.
	candE, ap := e.applyAs("hist.e@contoh.test", "3201014507990802", "operator-produksi-karawang")
	det := detailOf(rec, ap)
	expect(t, rec.do("POST", "/applications/"+ap.String()+"/transitions", map[string]any{"kind": "reject", "reason": "Tidak memenuhi syarat domisili", "expectedVersion": det.Body["version"]}), 200, "tolak manual")
	expect(t, candE.do("POST", "/me/applications/"+ap.String()+"/objections", map[string]any{"body": "Saya bersedia pindah domisili ke Karawang bila diterima."}), 201, "keberatan manual")
	var oe string
	for _, it := range hr.do("GET", "/objections", nil).Body["items"].([]any) {
		if m := it.(map[string]any); m["applicationId"] == ap.String() {
			oe = m["id"].(string)
			if m["reopenEligible"] != false {
				t.Fatalf("penolakan manual tidak layak dibuka kembali: %v", m)
			}
		}
	}
	if r := hr.do("POST", "/objections/"+oe+"/resolve", map[string]any{"outcome": "upheld", "response": "Dipertimbangkan untuk lowongan berikutnya.", "reopen": true, "expectedVersion": 1}); r.errCode() != "reopen_not_allowed" {
		t.Fatalf("reopen penolakan manual: %s", r.Raw)
	}
	expect(t, hr.do("POST", "/objections/"+oe+"/resolve", map[string]any{"outcome": "dismissed", "response": "Syarat domisili berlaku untuk posisi ini.", "expectedVersion": 1}), 200, "tolak keberatan")
	// Lamaran aktif tanpa review tidak dapat diberi keberatan.
	if r := candD.do("POST", "/me/applications/"+d2.String()+"/objections", map[string]any{"body": body}); r.Status != 201 {
		t.Fatalf("lamaran dengan review histori boleh diberi keberatan: %s", r.Raw)
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action IN ('objection.submitted', 'objection.started', 'objection.resolved')`); n != 6 {
		t.Fatalf("audit keberatan: %d", n)
	}
}

func fmt2(v any) string { b, _ := json.Marshal(v); return string(b) }

func TestFormerEmployeeCRUDAndImport(t *testing.T) {
	e := newEnv(t)
	hr := e.client().mustLogin("hr.ops@arunika.example")
	rec := e.client().mustLogin("rekruter.ops@arunika.example")
	expect(t, rec.do("GET", "/history/former-employees", nil), 403, "recruiter tanpa history.manage")
	expect(t, rec.do("POST", "/history/former-employees", formerBody("3201014507990901", "eligible", false)), 403, "recruiter membuat")
	b := formerBody("320101450799090", "eligible", false)
	expectFieldErr(t, hr.do("POST", "/history/former-employees", b), "nik", "NIK 15 digit")
	b = formerBody("3201014507990901", "tidak", true)
	b["evidenceRef"] = ""
	expectFieldErr(t, hr.do("POST", "/history/former-employees", b), "disciplinaryNote", "disiplin tanpa bukti")
	r := hr.do("POST", "/history/former-employees", formerBody("3201014507990901", "eligible", false))
	expect(t, r, 201, "buat")
	id := idOf(r, "id")
	if r := hr.do("POST", "/history/former-employees", formerBody("3201 0145 0799 0901", "tidak", false)); r.errCode() != "nik_exists" {
		t.Fatalf("NIK ganda (format berbeda): %s", r.Raw)
	}
	u := formerBody("", "perlu_verifikasi", false)
	u["expectedVersion"] = 9
	if r := hr.do("PUT", "/history/former-employees/"+id, u); r.errCode() != "stale_version" {
		t.Fatalf("versi basi: %s", r.Raw)
	}
	u["expectedVersion"] = 1
	expect(t, hr.do("PUT", "/history/former-employees/"+id, u), 200, "ubah")

	csv := "nik;nama;tanggal_berakhir;alasan_berakhir;status_rehire;disiplin_terverifikasi;catatan_disiplin;rujukan_bukti\n" +
		"3201014507990902;Baru Impor;2025-03-31;resign;eligible;tidak;;\n" +
		"3201014507990901;Eks Karyawan Uji;2025-06-30;kontrak_habis;tidak;tidak;;\n" +
		"12345;NIK Salah;2025-03-31;resign;eligible;tidak;;\n" +
		"3201014507990902;Ganda;2025-03-31;resign;eligible;tidak;;\n"
	pv := hr.do("POST", "/history/former-employees/import", map[string]any{"csv": csv, "commit": false})
	expect(t, pv, 200, "pratinjau")
	if pv.Body["created"] != 1.0 || pv.Body["updated"] != 1.0 || pv.Body["errors"] != 2.0 || pv.Body["committed"] != false {
		t.Fatalf("pratinjau: %s", pv.Raw)
	}
	if n := e.count(`SELECT count(*) FROM former_employees`); n != 1 {
		t.Fatalf("pratinjau tidak boleh menulis: %d", n)
	}
	expect(t, hr.do("POST", "/history/former-employees/import", map[string]any{"csv": csv, "commit": true}), 200, "impor")
	if n := e.count(`SELECT count(*) FROM former_employees WHERE archived_at IS NULL`); n != 2 {
		t.Fatalf("hasil impor: %d", n)
	}
	if st := e.scalar(`SELECT rehire_status FROM former_employees WHERE id = $1`, uuid.MustParse(id)); st != "tidak" {
		t.Fatalf("impor memperbarui data yang ada: %v", st)
	}
	again := hr.do("POST", "/history/former-employees/import", map[string]any{"csv": csv, "commit": true})
	if again.Body["created"] != 0.0 || again.Body["updated"] != 0.0 || again.Body["unchanged"] != 2.0 {
		t.Fatalf("impor ulang harus idempoten: %s", again.Raw)
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'history.former_employee_import'`); n != 2 {
		t.Fatalf("audit impor: %d", n)
	}
	if items := hr.do("GET", "/history/former-employees?nik=3201014507990902", nil).Body["items"].([]any); len(items) != 1 {
		t.Fatalf("cari NIK: %v", items)
	}
	if items := hr.do("GET", "/history/former-employees?q=impor", nil).Body["items"].([]any); len(items) != 1 {
		t.Fatalf("cari nama: %v", items)
	}
	cur := hr.do("GET", "/history/former-employees?nik=3201014507990901", nil).Body["items"].([]any)[0].(map[string]any)
	expectFieldErr(t, hr.do("POST", "/history/former-employees/"+id+"/archive", map[string]any{"reason": "x", "expectedVersion": cur["version"]}), "reason", "alasan arsip pendek")
	expect(t, hr.do("POST", "/history/former-employees/"+id+"/archive", map[string]any{"reason": "Data salah orang", "expectedVersion": cur["version"]}), 200, "arsipkan")
	if items := hr.do("GET", "/history/former-employees", nil).Body["items"].([]any); len(items) != 1 {
		t.Fatalf("arsip tidak tampil: %d", len(items))
	}
	if items := hr.do("GET", "/history/former-employees?archived=true", nil).Body["items"].([]any); len(items) != 2 {
		t.Fatalf("arsip tampil bila diminta: %d", len(items))
	}
	// Data diarsipkan tidak lagi memicu histori.
	_, a := e.applyAs("hist.f@contoh.test", "3201014507990901", "operator-produksi-karawang")
	if rv := reviewOf(detailOf(hr, a)); rv != nil {
		t.Fatalf("eks-karyawan diarsipkan tidak boleh memicu review: %v", rv)
	}
}
