package app

import (
	"context"
	"fmt"
	"testing"
)

// Pekerjaan 2-10 bagian b: koreksi NIK berapproval empat mata (BRD 4.1, K-06, UAT-16).
func TestNikCorrectionFourEyes(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	admin := e.client().mustLogin("admin@arunika.example")
	hr := e.client().mustLogin("hr.ops@arunika.example")
	rec := e.client().mustLogin("rekruter.ops@arunika.example")

	cand, app := e.applyAs("nik.salah@contoh.test", "3201014507995101", "operator-produksi-karawang")
	e.registerVerified("nik.lain@contoh.test", "Pemilik NIK Lain", "3201014507995102")
	uid := e.userID("nik.salah@contoh.test").String()
	base := "/applications/" + app.String() + "/nik-corrections"

	expect(t, rec.do("GET", base, nil), 403, "recruiter tanpa izin koreksi")
	l := hr.do("GET", base, nil)
	expect(t, l, 200, "daftar koreksi")
	if len(l.Body["items"].([]any)) != 0 || l.Body["canRequest"] != true {
		t.Fatalf("daftar awal: %s", l.Raw)
	}
	body := func(nik string) map[string]any {
		return map[string]any{"nik": nik, "reason": "Salah ketik dua digit saat mendaftar", "evidenceNote": "KTP asli diperiksa di meja verifikasi berkas"}
	}
	expect(t, rec.do("POST", base, body("3201014507995199")), 403, "recruiter mengajukan")
	expectFieldErr(t, hr.do("POST", base, body("32010145")), "nik", "NIK pendek")
	expectFieldErr(t, hr.do("POST", base, body("3201014507995101")), "nik", "NIK sama")
	expectFieldErr(t, hr.do("POST", base, map[string]any{"nik": "3201014507995199", "reason": "salah", "evidenceNote": "KTP"}), "reason", "alasan pendek")
	expectCode(t, hr.do("POST", base, body("3201014507995102")), 409, "nik_in_use", "NIK milik akun lain")
	r := hr.do("POST", base, body("3201014507995199"))
	expect(t, r, 201, "ajukan koreksi")
	if r.Body["oldNikMasked"] != "************5101" || r.Body["newNikMasked"] != "************5199" {
		t.Fatalf("koreksi: %s", r.Raw)
	}
	cid := idOf(r, "id")
	expectCode(t, hr.do("POST", base, body("3201014507995198")), 409, "correction_pending", "satu koreksi menunggu")

	// Antrean persetujuan: hanya pemegang identity.correct_approve, bukan pengaju.
	q := admin.do("GET", "/approvals/queue", nil)
	found := false
	for _, it := range q.Body["items"].([]any) {
		m := it.(map[string]any)
		if m["kind"] == "nik_correction" && m["id"] == cid {
			found = m["nikCorrection"].(map[string]any)["newNikMasked"] == "************5199"
		}
	}
	if !found {
		t.Fatalf("antrean penyetuju tanpa koreksi NIK: %s", q.Raw)
	}
	for _, it := range hr.do("GET", "/approvals/queue", nil).Body["items"].([]any) {
		if it.(map[string]any)["kind"] == "nik_correction" {
			t.Fatal("pengaju tanpa izin memutus melihat koreksi di antreannya")
		}
	}
	expect(t, hr.do("POST", "/nik-corrections/"+cid+"/approve", map[string]any{"expectedVersion": 1}), 403, "pengaju menyetujui")
	expectCode(t, admin.do("POST", "/nik-corrections/"+cid+"/approve", map[string]any{"expectedVersion": 9}), 409, "stale_version", "versi basi")
	expectFieldErr(t, admin.do("POST", "/nik-corrections/"+cid+"/reject", map[string]any{"expectedVersion": 1, "note": "tidak"}), "note", "alasan tolak pendek")
	ok := admin.do("POST", "/nik-corrections/"+cid+"/approve", map[string]any{"expectedVersion": 1, "note": "Sesuai KTP"})
	expect(t, ok, 200, "setujui")
	if rc := ok.Body["reconciliation"].(map[string]any); rc["formerEmployeeMatch"] != false || rc["reviewsOpened"] != float64(0) {
		t.Fatalf("rekonsiliasi: %s", ok.Raw)
	}
	expectCode(t, admin.do("POST", "/nik-corrections/"+cid+"/approve", map[string]any{"expectedVersion": 2}), 409, "correction_closed", "putus dua kali")

	// NIK baru berlaku, snapshot lamaran (histori) tetap memakai NIK lama, nilai terenkripsi dihapus dari baris koreksi.
	if n := e.count(`SELECT count(*) FROM candidate_identities WHERE user_id::text = $1 AND nik_last4 = '5199' AND verification = 'verified'`, uid); n != 1 {
		t.Fatalf("identitas tidak berubah: %d", n)
	}
	if d := detailOf(hr, app); d.Body["snapshot"].(map[string]any)["nikMasked"] != "************5101" {
		t.Fatalf("snapshot lamaran berubah: %s", d.Raw)
	}
	if rv := admin.do("POST", "/applications/"+app.String()+"/reveal-identity", map[string]any{"reason": "Cek hasil koreksi NIK"}); rv.Body["nik"] != "3201014507995199" {
		t.Fatalf("reveal sesudah koreksi: %d", rv.Status)
	}
	if n := e.count(`SELECT count(*) FROM nik_corrections WHERE id::text = $1 AND status = 'approved' AND new_nik_ciphertext IS NULL
		AND new_blind_index IS NULL AND old_last4 = '5101' AND new_last4 = '5199' AND decided_by IS NOT NULL`, cid); n != 1 {
		t.Fatalf("baris koreksi: %d", n)
	}
	if p := cand.do("GET", "/me/profile", nil); p.Body["identity"].(map[string]any)["nikMasked"] != "************5199" {
		t.Fatalf("profil kandidat: %s", p.Raw)
	}
	e.worker.Drain(ctx)
	if n := e.count(`SELECT count(*) FROM email_deliveries WHERE template_key = 'nik_corrected' AND to_user_id::text = $1 AND status = 'sent'`, uid); n != 1 {
		t.Fatalf("email koreksi NIK: %d", n)
	}
	h := hr.do("GET", base, nil).Body["items"].([]any)
	if len(h) != 1 || h[0].(map[string]any)["status"] != "approved" || h[0].(map[string]any)["decidedByName"] == nil {
		t.Fatalf("riwayat koreksi: %v", h)
	}

	// Empat mata: Super Admin yang mengajukan tidak boleh memutus; pengaju lain membatalkan.
	own := admin.do("POST", base, body("3201014507995198"))
	expect(t, own, 201, "admin mengajukan")
	oid := idOf(own, "id")
	expectCode(t, admin.do("POST", "/nik-corrections/"+oid+"/approve", map[string]any{"expectedVersion": 1}), 409, "same_approver", "pengaju menyetujui sendiri")
	expect(t, hr.do("POST", "/nik-corrections/"+oid+"/cancel", map[string]any{"expectedVersion": 1}), 200, "batalkan")
	if n := e.count(`SELECT count(*) FROM nik_corrections WHERE id::text = $1 AND status = 'cancelled' AND new_nik_ciphertext IS NULL AND decided_by IS NULL`, oid); n != 1 {
		t.Fatalf("pembatalan: %d", n)
	}
	if _, err := e.pool.Exec(ctx, `UPDATE nik_corrections SET decided_by = requested_by, status = 'approved', decided_at = now(),
		new_nik_ciphertext = NULL WHERE id::text = $1`, oid); err == nil {
		t.Fatal("CHECK empat mata harus menolak penyetuju = pengaju")
	}

	// Rekonsiliasi: NIK baru cocok data eks-karyawan -> lamaran aktif dievaluasi ulang dan ditahan Need Review.
	expect(t, hr.do("POST", "/history/former-employees", formerBody("3201014507995177", "perlu_verifikasi", false)), 201, "data eks-karyawan")
	r = hr.do("POST", base, body("3201014507995177"))
	expect(t, r, 201, "koreksi ke NIK eks-karyawan")
	ok = admin.do("POST", "/nik-corrections/"+idOf(r, "id")+"/approve", map[string]any{"expectedVersion": 1})
	expect(t, ok, 200, "setujui koreksi eks-karyawan")
	if rc := ok.Body["reconciliation"].(map[string]any); rc["formerEmployeeMatch"] != true || rc["reviewsOpened"] != float64(1) || rc["applicationsChecked"] != float64(1) {
		t.Fatalf("rekonsiliasi eks-karyawan: %s", ok.Raw)
	}
	if rv := reviewOf(detailOf(hr, app)); rv == nil || rv["status"] != "open" {
		t.Fatalf("Need Review tidak terbuka: %v", rv)
	}

	// Akun tanpa identitas (NIK saat daftar bentrok, klaim terbuka) tidak bisa melamar: jalur tingkat kandidat, hanya scope
	// organisasi. Penyetuju = peran kustom HR Manager berscope organisasi (matriks BRD Lampiran C).
	claim := e.registerVerified("nik.klaim@contoh.test", "Pemilik Klaim", "3201014507995102")
	cuid := e.userID("nik.klaim@contoh.test").String()
	expectCode(t, claim.do("POST", "/jobs/operator-produksi-karawang/apply", nil), 409, "identity_pending", "akun klaim melamar")
	cbase := "/candidates/" + cuid + "/nik-corrections"
	expect(t, hr.do("GET", cbase, nil), 404, "HR berscope unit di jalur kandidat")
	expect(t, hr.do("POST", cbase, body("3201014507995155")), 404, "HR berscope unit mengajukan di jalur kandidat")
	r = admin.do("POST", cbase, body("3201014507995155"))
	expect(t, r, 201, "koreksi akun tanpa identitas")
	if r.Body["oldNikMasked"] != "-" {
		t.Fatalf("NIK lama akun tanpa identitas: %s", r.Raw)
	}
	kid := idOf(r, "id")
	for _, it := range admin.do("GET", "/approvals/queue", nil).Body["items"].([]any) {
		if it.(map[string]any)["id"] == kid {
			t.Fatal("pengaju melihat koreksinya sendiri di antrean")
		}
	}
	e.execSQL(`INSERT INTO roles (org_id, key, name) VALUES ($1, 'hr_manager', 'HR Manager')`, e.orgID)
	e.execSQL(`INSERT INTO role_permissions (role_id, permission_key) SELECT id, 'identity.correct_approve' FROM roles WHERE key = 'hr_manager'`)
	e.execSQL(`INSERT INTO scoped_role_assignments (org_id, user_id, role_id) SELECT $1, u.id, r.id FROM users u, roles r
		WHERE u.email = 'hr.ops@arunika.example' AND r.key = 'hr_manager'`, e.orgID)
	if l := hr.do("GET", cbase, nil); l.Status != 200 || l.Body["canRequest"] != false {
		t.Fatalf("HR Manager membaca jalur kandidat: %s", l.Raw)
	}
	ok = hr.do("POST", "/nik-corrections/"+kid+"/approve", map[string]any{"expectedVersion": 1})
	expect(t, ok, 200, "HR Manager menyetujui koreksi klaim")
	if ok.Body["reconciliation"].(map[string]any)["claimsResolved"] != float64(1) {
		t.Fatalf("klaim tidak diselesaikan: %s", ok.Raw)
	}
	if n := e.count(`SELECT count(*) FROM candidate_identities WHERE user_id::text = $1 AND nik_last4 = '5155'`, cuid); n != 1 {
		t.Fatalf("identitas baru: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM identity_claims WHERE claimant_user_id::text = $1 AND status = 'resolved' AND resolved_by IS NOT NULL`, cuid); n != 1 {
		t.Fatalf("klaim selesai: %d", n)
	}
	expect(t, claim.do("POST", "/jobs/operator-produksi-karawang/apply", nil), 201, "akun klaim melamar sesudah koreksi")

	// Anonimisasi menghapus alasan, bukti, dan 4 digit dari baris koreksi; koreksi menunggu dibatalkan.
	r = admin.do("POST", cbase, body("3201014507995156"))
	expect(t, r, 201, "koreksi sebelum anonimisasi")
	capp := e.scalar(`SELECT id::text FROM job_applications WHERE candidate_user_id::text = $1`, cuid)
	tl := claim.do("GET", fmt.Sprintf("/me/applications/%v/timeline", capp), nil)
	expect(t, claim.do("POST", fmt.Sprintf("/me/applications/%v/withdraw", capp), map[string]any{"version": tl.Body["version"]}), 200, "tarik lamaran")
	expect(t, admin.do("POST", "/admin/privacy/candidates/"+cuid+"/anonymize", map[string]any{"reason": "Permintaan penghapusan data",
		"confirmEmail": "nik.klaim@contoh.test"}), 200, "anonimkan")
	if n := e.count(`SELECT count(*) FROM nik_corrections WHERE user_id::text = $1 AND (reason <> '[dihapus]' OR new_last4 <> '' OR old_last4 <> ''
		OR status = 'pending' OR new_nik_ciphertext IS NOT NULL)`, cuid); n != 0 {
		t.Fatalf("koreksi tersisa sesudah anonimisasi: %d", n)
	}

	for _, a := range []string{"identity.correction_requested", "identity.correction_approved", "identity.correction_cancelled"} {
		if e.count(`SELECT count(*) FROM audit_logs WHERE action = $1`, a) == 0 {
			t.Errorf("audit %s tidak ada", a)
		}
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action LIKE 'identity.correction_%' AND (detail::text LIKE '%5199%' OR detail::text LIKE '%32010145%')`); n != 0 {
		t.Fatalf("audit memuat NIK: %d", n)
	}
}
