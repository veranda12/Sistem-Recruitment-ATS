package app

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
)

// Pekerjaan 2-10 bagian a: permintaan hak subjek data (UAT-21), consent log, pembekuan akun (K-06).
func TestDataSubjectRequests(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	// Email belum terverifikasi: permintaan ditolak (pemohon belum terbukti pemilik email).
	raw := e.client()
	expect(t, raw.do("POST", "/auth/register", map[string]any{"email": "belum.verif@contoh.test", "password": testPassword, "fullName": "Belum Verifikasi",
		"nik": "3201014507997401", "acceptPrivacy": true}), 202, "register")
	raw.mustLogin("belum.verif@contoh.test")
	expectCode(t, raw.do("POST", "/me/data-requests", map[string]any{"kind": "access", "detail": "Saya ingin salinan data saya."}), 409, "email_unverified", "email belum verifikasi")

	cand := e.registerVerified("dsar@contoh.test", "Dina Subjek", "3201014507997402")
	uid := e.userID("dsar@contoh.test").String()
	if n := e.count(`SELECT count(*) FROM consent_events WHERE user_id::text = $1 AND purpose = 'privacy_notice' AND granted AND source = 'candidate'`, uid); n != 1 {
		t.Fatalf("consent pemberitahuan privasi saat daftar: %d", n)
	}
	expect(t, cand.do("POST", "/me/data-requests", map[string]any{"kind": "lain", "detail": "pendek"}), 422, "validasi jenis + uraian")
	acc := cand.do("POST", "/me/data-requests", map[string]any{"kind": "access", "detail": "Mohon salinan seluruh data saya di portal ini."})
	expect(t, acc, 201, "ajukan akses")
	if acc.Body["verificationMethod"] != "account_session" || acc.Body["status"] != "submitted" || acc.Body["verificationNote"] != nil {
		t.Fatalf("permintaan akses: %s", acc.Raw)
	}
	accID := idOf(acc, "id")
	expectCode(t, cand.do("POST", "/me/data-requests", map[string]any{"kind": "access", "detail": "Permintaan kedua yang sama jenisnya."}), 409, "request_open", "satu permintaan terbuka per jenis")

	// Consent WhatsApp: setuju lalu cabut = dua baris; nilai sama tidak menambah baris.
	expect(t, cand.do("PUT", "/me/notification-preferences", map[string]any{"whatsapp": true}), 200, "setuju WA")
	expect(t, cand.do("PUT", "/me/notification-preferences", map[string]any{"whatsapp": true}), 200, "setuju WA lagi")
	expect(t, cand.do("PUT", "/me/notification-preferences", map[string]any{"whatsapp": false}), 200, "cabut WA")
	expect(t, cand.do("PUT", "/me/talent-pool", map[string]any{"optIn": true}), 200, "talent pool")
	mine := cand.do("GET", "/me/privacy", nil)
	expect(t, mine, 200, "privasi saya")
	purposes := map[string]int{}
	for _, c := range mine.Body["consents"].([]any) {
		purposes[c.(map[string]any)["purpose"].(string)]++
	}
	if purposes["privacy_notice"] != 1 || purposes["whatsapp"] != 2 || purposes["talent_pool"] != 1 || len(mine.Body["requests"].([]any)) != 1 {
		t.Fatalf("consent log kandidat: %v / %s", purposes, mine.Raw)
	}

	admin := e.client().mustLogin("admin@arunika.example")
	hr := e.client().mustLogin("hr.ops@arunika.example")
	expect(t, hr.do("GET", "/admin/privacy/requests", nil), 403, "HR berscope unit")
	q := admin.do("GET", "/admin/privacy/requests", nil)
	expect(t, q, 200, "antrean")
	items := q.Body["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["candidateEmail"] != "dsar@contoh.test" || items[0].(map[string]any)["overdue"] != false {
		t.Fatalf("antrean: %s", q.Raw)
	}
	// Tenggat bawaan 72 jam.
	if h := e.scalar(`SELECT round(extract(epoch FROM due_at - created_at) / 3600)::int FROM data_subject_requests WHERE id::text = $1`, accID); fmt.Sprint(h) != "72" {
		t.Fatalf("tenggat %v jam", h)
	}

	expectCode(t, admin.do("POST", "/admin/privacy/requests/"+accID+"/start", map[string]any{"expectedVersion": 9}), 409, "stale_version", "mulai versi basi")
	st := admin.do("POST", "/admin/privacy/requests/"+accID+"/start", map[string]any{"expectedVersion": 1})
	expect(t, st, 200, "mulai proses")
	expectCode(t, cand.do("POST", "/me/data-requests/"+accID+"/cancel", nil), 409, "request_not_cancellable", "batal setelah diproses")
	code, _ := cand.get("/api/v1/me/data-requests/" + accID + "/export")
	if code != 409 {
		t.Fatalf("unduh sebelum dipenuhi: %d", code)
	}
	expect(t, admin.do("POST", "/admin/privacy/requests/"+accID+"/complete", map[string]any{"expectedVersion": 2, "outcome": "fulfilled", "response": "ok"}), 422, "tanggapan terlalu pendek")
	done := admin.do("POST", "/admin/privacy/requests/"+accID+"/complete", map[string]any{"expectedVersion": 2, "outcome": "fulfilled",
		"response": "Salinan data tersedia di halaman Privasi akun Anda selama 7 hari."})
	expect(t, done, 200, "penuhi akses")
	if done.Body["status"] != "completed" || done.Body["exportAvailable"] != true {
		t.Fatalf("akses dipenuhi: %s", done.Raw)
	}
	code, body := cand.get("/api/v1/me/data-requests/" + accID + "/export")
	var exp struct {
		Data map[string][]any `json:"data"`
	}
	_ = json.Unmarshal(body, &exp)
	if code != 200 || len(exp.Data["permintaan_data"]) != 1 || len(exp.Data["persetujuan"]) != 3 || len(exp.Data["talent_pool"]) != 1 {
		t.Fatalf("unduh salinan %d: %s", code, body)
	}
	other := e.registerVerified("lain.dsar@contoh.test", "Kandidat Lain", "3201014507997403")
	if code, _ := other.get("/api/v1/me/data-requests/" + accID + "/export"); code != 404 {
		t.Fatalf("kandidat lain mengunduh: %d", code)
	}
	e.worker.Drain(ctx)
	if n := e.count(`SELECT count(*) FROM email_deliveries WHERE template_key = 'data_request_closed' AND to_user_id::text = $1 AND status = 'sent'`, uid); n != 1 {
		t.Fatalf("email tanggapan: %d", n)
	}

	// Permintaan dari kanal resmi lain: catatan verifikasi wajib.
	rec := func(body map[string]any) resp {
		return admin.do("POST", "/admin/privacy/candidates/"+uid+"/requests", body)
	}
	expect(t, rec(map[string]any{"kind": "correction", "detail": "Nama di profil salah ketik."}), 422, "tanpa catatan verifikasi")
	man := rec(map[string]any{"kind": "correction", "detail": "Nama di profil salah ketik.", "verificationNote": "Surat bertanda tangan + KTP diperiksa di kantor HR"})
	expect(t, man, 201, "catat permintaan manual")
	if man.Body["channel"] != "manual" || man.Body["verificationMethod"] != "manual_document" {
		t.Fatalf("permintaan manual: %s", man.Raw)
	}
	// Tenggat lewat: tampil sebagai terlambat.
	if _, err := e.pool.Exec(ctx, `UPDATE data_subject_requests SET due_at = now() - interval '1 hour' WHERE id::text = $1`, idOf(man, "id")); err != nil {
		t.Fatal(err)
	}
	if q := admin.do("GET", "/admin/privacy/requests", nil); q.Body["items"].([]any)[0].(map[string]any)["overdue"] != true {
		t.Fatalf("terlambat: %s", q.Raw)
	}

	// Penghapusan: batal selama belum diproses; lamaran aktif = 409 lalu ditolak beralasan; sesudah lamaran ditarik dipenuhi.
	er := cand.do("POST", "/me/data-requests", map[string]any{"kind": "erasure", "detail": "Hapus semua data saya."})
	expect(t, er, 201, "ajukan hapus")
	expect(t, cand.do("POST", "/me/data-requests/"+idOf(er, "id")+"/cancel", nil), 200, "batal hapus")
	app := cand.do("POST", "/jobs/operator-produksi-karawang/apply", nil)
	expect(t, app, 201, "lamar")
	er = cand.do("POST", "/me/data-requests", map[string]any{"kind": "erasure", "detail": "Hapus semua data saya, saya tidak lagi melamar."})
	expect(t, er, 201, "ajukan hapus lagi")
	erID := idOf(er, "id")
	complete := func(v int, confirm string) resp {
		return admin.do("POST", "/admin/privacy/requests/"+erID+"/complete", map[string]any{"expectedVersion": v, "outcome": "fulfilled",
			"response": "Data Anda sudah dianonimkan sesuai permintaan.", "confirmEmail": confirm})
	}
	expect(t, complete(1, "salah@contoh.test"), 422, "konfirmasi email salah")
	expectCode(t, complete(1, "dsar@contoh.test"), 409, "active_applications", "lamaran aktif")
	expect(t, admin.do("POST", "/admin/privacy/requests/"+erID+"/complete", map[string]any{"expectedVersion": 1, "outcome": "partially_fulfilled",
		"response": "Sebagian data dihapus.", "confirmEmail": "dsar@contoh.test"}), 422, "hapus sebagian tidak diizinkan")
	rj := admin.do("POST", "/admin/privacy/requests/"+erID+"/reject", map[string]any{"expectedVersion": 1,
		"response": "Lamaran Anda masih berjalan. Tarik lamaran terlebih dahulu lalu ajukan kembali."})
	expect(t, rj, 200, "tolak beralasan")
	if rj.Body["status"] != "rejected" || rj.Body["outcome"] != "refused" {
		t.Fatalf("ditolak: %s", rj.Raw)
	}
	tl := cand.do("GET", "/me/applications/"+idOf(app, "applicationId")+"/timeline", nil)
	expect(t, cand.do("POST", "/me/applications/"+idOf(app, "applicationId")+"/withdraw", map[string]any{"version": tl.Body["version"]}), 200, "tarik lamaran")
	expect(t, cand.do("PUT", "/me/notification-preferences", map[string]any{"whatsapp": true}), 200, "setuju WA sebelum hapus")
	er = cand.do("POST", "/me/data-requests", map[string]any{"kind": "erasure", "detail": "Lamaran sudah saya tarik, mohon hapus data saya."})
	expect(t, er, 201, "ajukan hapus ketiga")
	erID = idOf(er, "id")
	expect(t, complete(1, "dsar@contoh.test"), 200, "penuhi hapus")
	checks := map[string]int64{
		`SELECT count(*) FROM users WHERE id::text = $1 AND anonymized_at IS NOT NULL AND status = 'disabled'`:                                         1,
		`SELECT count(*) FROM data_subject_requests WHERE user_id::text = $1 AND detail <> '[dihapus]'`:                                                0,
		`SELECT count(*) FROM data_subject_requests WHERE user_id::text = $1 AND status IN ('submitted', 'in_progress')`:                               0,
		`SELECT count(*) FROM data_subject_requests WHERE user_id::text = $1 AND kind = 'correction' AND status = 'rejected'`:                          1,
		`SELECT count(*) FROM data_subject_requests WHERE user_id::text = $1 AND kind = 'erasure' AND status = 'completed' AND handled_by IS NOT NULL`: 1,
		`SELECT count(*) FROM data_subject_requests WHERE user_id::text = $1 AND export_until IS NOT NULL`:                                             0,
		`SELECT count(*) FROM consent_events WHERE user_id::text = $1 AND purpose = 'whatsapp' AND NOT granted AND source = 'erasure'`:                 1,
		`SELECT count(*) FROM audit_logs WHERE target_id = $1 AND action = 'privacy.anonymize'`:                                                        1,
	}
	for sql, want := range checks {
		if n := e.count(sql, uid); n != want {
			t.Errorf("sesudah penghapusan %d (ingin %d): %s", n, want, sql)
		}
	}
	if _, err := e.pool.Exec(ctx, `UPDATE consent_events SET granted = true WHERE user_id::text = $1`, uid); err == nil {
		t.Fatal("consent log harus append-only")
	}

	// Pembekuan akun: sesi dicabut, login ditolak, lalu aktif kembali.
	oid := e.userID("lain.dsar@contoh.test").String()
	fr := func(freeze bool, reason string) resp {
		return admin.do("POST", "/admin/privacy/candidates/"+oid+"/freeze", map[string]any{"freeze": freeze, "reason": reason})
	}
	expect(t, fr(true, "pendek"), 422, "alasan pendek")
	expect(t, fr(true, "Akun dipakai orang lain untuk melamar atas nama kandidat"), 200, "bekukan")
	expectCode(t, fr(true, "Akun dipakai orang lain untuk melamar atas nama kandidat"), 409, "already_frozen", "bekukan dua kali")
	if r := other.do("GET", "/me/profile", nil); r.Status != 401 {
		t.Fatalf("sesi akun beku masih berlaku: %d", r.Status)
	}
	if r := e.client().login("lain.dsar@contoh.test"); r.Status == 200 {
		t.Fatal("akun beku masih bisa masuk")
	}
	d := admin.do("GET", "/admin/privacy/candidates/"+oid, nil)
	if d.Body["candidate"].(map[string]any)["frozenAt"] == nil {
		t.Fatalf("detail kandidat beku: %s", d.Raw)
	}
	expect(t, fr(false, "Pemilik akun sudah diverifikasi ulang di kantor HR"), 200, "aktifkan kembali")
	e.client().mustLogin("lain.dsar@contoh.test")
	expectCode(t, admin.do("POST", "/admin/privacy/candidates/"+uid+"/freeze", map[string]any{"freeze": true, "reason": "Akun yang sudah dianonimkan"}), 409, "already_anonymized", "bekukan akun anonim")
	for _, a := range []string{"privacy.request_submitted", "privacy.request_started", "privacy.request_completed", "privacy.request_rejected",
		"privacy.request_recorded", "privacy.request_cancelled", "privacy.account_frozen", "privacy.account_unfrozen", "candidate.whatsapp_opt_in"} {
		if e.count(`SELECT count(*) FROM audit_logs WHERE action = $1`, a) == 0 {
			t.Errorf("audit %s tidak ada", a)
		}
	}
}
