package app

import (
	"context"
	"fmt"
	"regexp"
	"sync"
	"testing"
	"time"
)

// Pekerjaan 2-4 (BRD 3.1): nomor PTK, PKWT/PKWTT, JD + kualifikasi, approval bertingkat, amandemen headcount,
// versi + notifikasi perubahan lowongan tayang.

const ptkJD = "Mengoperasikan dan merawat peralatan sesuai SOP unit."

func ptkBody(title string, headcount int, extra map[string]any) map[string]any {
	b := map[string]any{"unitCode": "OPS", "locationCode": "KRW", "title": title, "headcount": headcount, "employmentType": "contract",
		"contractMonths": 12, "justification": "Uji PTK lanjutan", "track": "STAFF", "reasonCategory": "penambahan",
		"jobDescription": ptkJD, "qualifications": "Minimal SMA/SMK sederajat."}
	for k, v := range extra {
		b[k] = v
	}
	return b
}

// ptkSubmitted: PTK dibuat dan diajukan HM; mengembalikan ID.
func ptkSubmitted(t *testing.T, hm *client, title string, headcount int) string {
	t.Helper()
	r := hm.do("POST", "/requisitions", ptkBody(title, headcount, nil))
	expect(t, r, 201, "buat PTK "+title)
	id := idOf(r, "id")
	expect(t, hm.do("POST", "/requisitions/"+id+"/submit", map[string]any{"version": 1}), 200, "ajukan PTK "+title)
	return id
}

func TestRequisitionNumberAndFields(t *testing.T) {
	e := newEnv(t)
	hm := e.client().mustLogin("hm.ops@arunika.example")
	year := time.Now().Year()
	re := regexp.MustCompile(fmt.Sprintf(`^PTK/%d/\d{4}$`, year))

	a := hm.do("POST", "/requisitions", ptkBody("PTK nomor satu", 2, nil))
	expect(t, a, 201, "PTK pertama")
	b := hm.do("POST", "/requisitions", ptkBody("PTK nomor dua", 2, map[string]any{"employmentType": "full_time", "contractMonths": 6}))
	expect(t, b, 201, "PTK PKWTT")
	na, nb := fmt.Sprint(a.Body["number"]), fmt.Sprint(b.Body["number"])
	if !re.MatchString(na) || !re.MatchString(nb) {
		t.Fatalf("format nomor: %q %q", na, nb)
	}
	var ia, ib int
	fmt.Sscanf(na[len(na)-4:], "%d", &ia)
	fmt.Sscanf(nb[len(nb)-4:], "%d", &ib)
	if ib != ia+1 {
		t.Fatalf("nomor harus berurutan: %s lalu %s", na, nb)
	}
	if b.Body["contractMonths"] != nil {
		t.Fatalf("PKWTT tidak menyimpan lama kontrak: %v", b.Body["contractMonths"])
	}
	if a.Body["jobDescription"] != ptkJD || a.Body["contractMonths"] != float64(12) {
		t.Fatalf("field PTK tidak tersimpan: %s", a.Raw)
	}

	// Validasi field wajib (BRD 3.1).
	expectFieldErr(t, hm.do("POST", "/requisitions", ptkBody("Tanpa JD", 1, map[string]any{"jobDescription": "  pendek  "})), "jobDescription", "JD pendek")
	expectFieldErr(t, hm.do("POST", "/requisitions", ptkBody("Tanpa kualifikasi", 1, map[string]any{"qualifications": ""})), "qualifications", "kualifikasi kosong")
	expectFieldErr(t, hm.do("POST", "/requisitions", ptkBody("PKWT tanpa lama", 1, map[string]any{"contractMonths": nil})), "contractMonths", "PKWT tanpa lama kontrak")
	expectFieldErr(t, hm.do("POST", "/requisitions", ptkBody("PKWT 61 bulan", 1, map[string]any{"contractMonths": 61})), "contractMonths", "PKWT di atas 60 bulan")

	// Nomor unik di bawah konkurensi: 20 insert paralel (binary lama pun mendapat nomor dari trigger).
	var wg sync.WaitGroup
	errs := make(chan error, 20)
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := e.pool.Exec(context.Background(), `INSERT INTO requisitions (org_id, unit_id, location_id, title, headcount, employment_type, requested_by, track)
				SELECT $1, u.id, l.id, $2, 1, 'contract', $3, 'STAFF' FROM units u, locations l WHERE u.org_id = $1 AND u.code = 'OPS' AND l.org_id = $1 AND l.code = 'KRW'`,
				e.orgID.String(), fmt.Sprintf("Paralel %02d", i), e.userID("hm.ops@arunika.example"))
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	if n := e.count(`SELECT count(DISTINCT number) FROM requisitions WHERE org_id = $1`, e.orgID.String()); n != e.count(`SELECT count(*) FROM requisitions WHERE org_id = $1`, e.orgID.String()) {
		t.Fatal("nomor PTK harus unik")
	}
	if n := e.count(`SELECT count(*) FROM requisitions WHERE title LIKE 'Paralel %' AND number ~ $1`, re.String()); n != 20 {
		t.Fatalf("insert paralel harus bernomor: %d", n)
	}
	last := e.scalar(`SELECT last_no FROM requisition_counters WHERE org_id = $1 AND year = $2`, e.orgID.String(), year)
	if fmt.Sprint(last) != fmt.Sprint(e.count(`SELECT count(*) FROM requisitions WHERE org_id = $1 AND number LIKE $2`, e.orgID.String(), fmt.Sprintf("PTK/%d/%%", year))) {
		t.Fatalf("penghitung tidak sesuai jumlah PTK tahun ini: %v", last)
	}
}

func TestRequisitionTwoLevelApproval(t *testing.T) {
	e := newEnv(t)
	hm := e.client().mustLogin("hm.ops@arunika.example")
	hr := e.client().mustLogin("hr.ops@arunika.example")
	admin := e.client().mustLogin("admin@arunika.example")

	// Kebutuhan 2 (< 10): satu level, HR memutus final.
	kecil := ptkSubmitted(t, hm, "PTK kecil", 2)
	if r := hr.do("POST", "/requisitions/"+kecil+"/approve", map[string]any{"version": 2, "note": "Sesuai MPP"}); r.Status != 200 || r.Body["status"] != "approved" {
		t.Fatalf("PTK satu level: %s", r.Raw)
	}

	// Kebutuhan 12: HR lalu Manajemen.
	besar := ptkSubmitted(t, hm, "PTK besar", 12)
	d := hr.do("GET", "/requisitions/"+besar, nil)
	expect(t, d, 200, "rincian PTK")
	if d.Body["stageName"] != "Persetujuan PTK level 1 dari 2 (HR)" || len(d.Body["capacities"].([]any)) != 1 {
		t.Fatalf("rincian level 1: %s", d.Raw)
	}
	r := hr.do("POST", "/requisitions/"+besar+"/approve", map[string]any{"version": 2, "note": "Anggaran tersedia"})
	expect(t, r, 200, "HR setujui level 1")
	if r.Body["status"] != "submitted" || r.Body["approvalLevel"] != float64(2) {
		t.Fatalf("PTK harus tetap submitted di level 2: %s", r.Raw)
	}
	expectErrCode(t, hr.do("POST", "/requisitions/"+besar+"/approve", map[string]any{"version": 3}), 403, "forbidden", "HR tanpa izin Manajemen")
	expect(t, e.client().mustLogin("hr.ti@arunika.example").do("POST", "/requisitions/"+besar+"/approve", map[string]any{"version": 3}), 404, "HR unit lain")
	if n := len(hr.do("GET", "/requisitions/"+besar, nil).Body["capacities"].([]any)); n != 0 {
		t.Fatalf("HR tidak lagi punya kapasitas di level 2: %d", n)
	}
	expectErrCode(t, admin.do("POST", "/requisitions/"+besar+"/approve", map[string]any{"version": 2}), 409, "stale_version", "versi basi")
	r = admin.do("POST", "/requisitions/"+besar+"/approve", map[string]any{"version": 3, "note": "Disetujui direksi"})
	expect(t, r, 200, "Manajemen setujui")
	if r.Body["status"] != "approved" {
		t.Fatalf("PTK harus approved: %s", r.Raw)
	}
	d = hm.do("GET", "/requisitions/"+besar, nil)
	ap := d.Body["approvals"].([]any)
	if len(ap) != 2 || ap[0].(map[string]any)["levelName"] != "HR" || ap[1].(map[string]any)["levelName"] != "Manajemen" {
		t.Fatalf("jejak dua level: %s", d.Raw)
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'requisition.approve' AND target_id = $1`, besar); n != 2 {
		t.Fatalf("audit per level: %d", n)
	}
	if _, err := e.pool.Exec(t.Context(), `UPDATE requisition_approvals SET note = 'x' WHERE requisition_id = $1`, besar); err == nil {
		t.Fatal("jejak keputusan harus menolak UPDATE")
	}

	// Empat mata: Super Admin memutus level 1 (sebagai pemegang requisitions.approve) tidak boleh memutus level 2.
	empat := ptkSubmitted(t, hm, "PTK empat mata", 15)
	expect(t, admin.do("POST", "/requisitions/"+empat+"/approve", map[string]any{"version": 2, "note": "Level 1 oleh admin"}), 200, "admin level 1")
	expectErrCode(t, admin.do("POST", "/requisitions/"+empat+"/approve", map[string]any{"version": 3}), 409, "same_approver", "admin dua level")

	// Tolak di level 2 mengakhiri PTK.
	tolak := ptkSubmitted(t, hm, "PTK ditolak manajemen", 10)
	expect(t, hr.do("POST", "/requisitions/"+tolak+"/approve", map[string]any{"version": 2}), 200, "HR level 1")
	expect(t, admin.do("POST", "/requisitions/"+tolak+"/reject", map[string]any{"version": 3}), 422, "tolak tanpa alasan")
	if r := admin.do("POST", "/requisitions/"+tolak+"/reject", map[string]any{"version": 3, "note": "Di luar anggaran"}); r.Body["status"] != "rejected" {
		t.Fatalf("tolak level 2: %s", r.Raw)
	}

	// Level dibekukan saat diajukan: ambang 0 (tanpa Manajemen) hanya berlaku untuk pengajuan berikutnya.
	beku := ptkSubmitted(t, hm, "PTK beku", 20)
	expect(t, admin.do("PUT", "/admin/settings/requisition.mgmt_min_headcount", map[string]any{"value": 0, "expectedVersion": 0, "reason": "Tanpa level manajemen"}), 200, "ambang 0")
	baru := ptkSubmitted(t, hm, "PTK setelah ambang 0", 20)
	if v := e.scalar(`SELECT approval_levels FROM requisitions WHERE id = $1`, beku); fmt.Sprint(v) != "2" {
		t.Fatalf("PTK lama tetap dua level: %v", v)
	}
	if r := hr.do("POST", "/requisitions/"+baru+"/approve", map[string]any{"version": 2}); r.Body["status"] != "approved" {
		t.Fatalf("ambang 0 = satu level: %s", r.Raw)
	}
}

func TestRequisitionLevelSLA(t *testing.T) {
	e := newEnv(t)
	hm := e.client().mustLogin("hm.ops@arunika.example")
	hr := e.client().mustLogin("hr.ops@arunika.example")
	adminID := e.userID("admin@arunika.example")
	hrID := e.userID("hr.ops@arunika.example")
	id := ptkSubmitted(t, hm, "PTK SLA bertingkat", 12)
	// Level 1 diputus sebelum lewat SLA; level 2 baru mulai dihitung sejak itu.
	if _, err := e.pool.Exec(t.Context(), `UPDATE requisitions SET submitted_at = now() - interval '47 hours', level_entered_at = now() - interval '47 hours' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	expect(t, hr.do("POST", "/requisitions/"+id+"/approve", map[string]any{"version": 2}), 200, "HR level 1")
	if n := e.sweep(2 * time.Hour); n != 0 {
		t.Fatalf("level 2 baru masuk; belum lewat SLA: %d", n)
	}
	if n := e.sweep(49 * time.Hour); n != 1 {
		t.Fatalf("level 2 lewat SLA: %d", n)
	}
	if n := e.sweep(50 * time.Hour); n != 0 {
		t.Fatalf("breach dicatat sekali: %d", n)
	}
	rem := func(u fmt.Stringer) int64 {
		return e.count(`SELECT count(*) FROM outbox WHERE topic = 'approval.sla_reminder' AND aggregate_id = $1 AND payload->>'userId' = $2`, id, u.String())
	}
	if rem(adminID) != 1 || rem(hrID) != 0 {
		t.Fatalf("pengingat level 2 hanya ke pemegang izin Manajemen: admin %d, hr %d", rem(adminID), rem(hrID))
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'approval.sla_breached' AND target_id = $1 AND detail->>'level' = '2'`, id); n != 1 {
		t.Fatalf("audit breach level 2: %d", n)
	}
	q := e.client().mustLogin("admin@arunika.example").do("GET", "/approvals/queue", nil)
	found := false
	for _, it := range q.Body["items"].([]any) {
		m := it.(map[string]any)
		if m["id"] == id {
			found = m["breached"] == true && m["stageName"] == "Persetujuan PTK level 2 dari 2 (Manajemen)"
		}
	}
	if !found {
		t.Fatalf("antrean Manajemen memuat PTK level 2 lewat SLA: %s", q.Raw)
	}
}

func TestRequisitionAmendment(t *testing.T) {
	e := newEnv(t)
	hm := e.client().mustLogin("hm.ops@arunika.example")
	hr := e.client().mustLogin("hr.ops@arunika.example")
	admin := e.client().mustLogin("admin@arunika.example")
	reqID := requisitionDisetujui(t, e, "STAFF", 2)
	job := lowonganUji(hr, "amandemen-kuota", map[string]any{"requisitionId": reqID, "quota": 2})
	expect(t, job, 201, "lowongan kuota 2")
	jobID := idOf(job, "id")
	expectFieldErr(t, hr.do("PATCH", "/staff/jobs/"+jobID, map[string]any{"expectedVersion": 1, "quota": 3}), "quota", "kuota melebihi headcount")

	expectFieldErr(t, hm.do("POST", "/requisitions/"+reqID+"/amendments", map[string]any{"headcountTo": 2, "reason": "Tambahan lini kedua"}), "headcountTo", "tidak menambah")
	expectFieldErr(t, hm.do("POST", "/requisitions/"+reqID+"/amendments", map[string]any{"headcountTo": 3, "reason": "pendek"}), "reason", "alasan pendek")
	expect(t, e.client().mustLogin("hr.ti@arunika.example").do("POST", "/requisitions/"+reqID+"/amendments", map[string]any{"headcountTo": 3, "reason": "Tambahan lini kedua"}), 404, "unit lain")
	a := hm.do("POST", "/requisitions/"+reqID+"/amendments", map[string]any{"headcountTo": 3, "reason": "Tambahan lini kedua mulai Januari"})
	expect(t, a, 201, "ajukan amandemen")
	amID := idOf(a, "id")
	expectErrCode(t, hm.do("POST", "/requisitions/"+reqID+"/amendments", map[string]any{"headcountTo": 4, "reason": "Tambahan lini ketiga"}), 409, "amendment_open", "dua amandemen terbuka")
	d := hm.do("GET", "/requisitions/"+reqID, nil)
	if d.Body["canAmend"] != false || len(d.Body["amendments"].([]any)) != 1 {
		t.Fatalf("rincian amandemen: %s", d.Raw)
	}
	// Antrean HR memuat amandemen.
	found := false
	for _, it := range hr.do("GET", "/approvals/queue", nil).Body["items"].([]any) {
		if m := it.(map[string]any); m["id"] == amID && m["kind"] == "requisition_amendment" && m["requisitionId"] == reqID {
			found = true
		}
	}
	if !found {
		t.Fatal("amandemen harus ada di antrean HR")
	}
	expectErrCode(t, hr.do("POST", "/requisition-amendments/"+amID+"/approve", map[string]any{"version": 9}), 409, "stale_version", "versi basi")
	expect(t, hr.do("POST", "/requisition-amendments/"+amID+"/approve", map[string]any{"version": 1, "note": "Sesuai MPP revisi"}), 200, "HR setujui amandemen")
	if v := e.scalar(`SELECT headcount FROM requisitions WHERE id = $1`, reqID); fmt.Sprint(v) != "3" {
		t.Fatalf("headcount naik ke 3: %v", v)
	}
	expect(t, hr.do("PATCH", "/staff/jobs/"+jobID, map[string]any{"expectedVersion": 1, "quota": 3}), 200, "kuota 3 setelah amandemen")

	// Amandemen ke >= 10 butuh Manajemen; pengaju tidak dapat menyetujui; pembatalan oleh pengaju.
	b := hr.do("POST", "/requisitions/"+reqID+"/amendments", map[string]any{"headcountTo": 10, "reason": "Ekspansi line baru tahun depan"})
	expect(t, b, 201, "amandemen besar oleh HR")
	bID := idOf(b, "id")
	expectErrCode(t, hr.do("POST", "/requisition-amendments/"+bID+"/approve", map[string]any{"version": 1}), 409, "self_approval", "pengaju menyetujui sendiri")
	expect(t, e.client().mustLogin("rekruter.ops@arunika.example").do("POST", "/requisition-amendments/"+bID+"/cancel", map[string]any{"version": 1}), 403, "bukan pengaju membatalkan")
	expect(t, admin.do("POST", "/requisition-amendments/"+bID+"/approve", map[string]any{"version": 1, "note": "Level 1"}), 200, "admin level 1")
	if v := e.scalar(`SELECT headcount FROM requisitions WHERE id = $1`, reqID); fmt.Sprint(v) != "3" {
		t.Fatalf("headcount belum berubah sebelum level 2: %v", v)
	}
	expectErrCode(t, admin.do("POST", "/requisition-amendments/"+bID+"/approve", map[string]any{"version": 2}), 409, "same_approver", "admin dua level amandemen")
	expect(t, hr.do("POST", "/requisition-amendments/"+bID+"/cancel", map[string]any{"version": 2}), 200, "pengaju membatalkan")
	if v := e.scalar(`SELECT status FROM requisition_amendments WHERE id = $1`, bID); v != "cancelled" {
		t.Fatalf("status batal: %v", v)
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE target_id = $1 AND action LIKE 'requisition.amendment_%'`, reqID); n != 5 {
		t.Fatalf("audit amandemen (2 submit, 2 approve, 1 cancel): %d", n)
	}
}

func TestJobContentVersioning(t *testing.T) {
	e := newEnv(t)
	hr := e.client().mustLogin("hr.ops@arunika.example")
	hmID := e.userID("hm.ops@arunika.example")
	reqID := requisitionDisetujui(t, e, "STAFF", 5)
	job := lowonganUji(hr, "versi-konten", map[string]any{"requisitionId": reqID, "quota": 2, "description": "JD awal", "requirements": "Syarat awal"})
	expect(t, job, 201, "lowongan draft")
	jobID := idOf(job, "id")

	// Draft: tanpa alasan, tanpa versi, tanpa notifikasi.
	r := hr.do("PUT", "/staff/jobs/"+jobID+"/content", map[string]any{"expectedVersion": 1, "description": "JD draft", "requirements": "Syarat awal"})
	expect(t, r, 200, "ubah draft")
	if n := e.count(`SELECT count(*) FROM job_content_versions WHERE job_id = $1`, jobID); n != 0 {
		t.Fatalf("draft tidak berversi: %d", n)
	}
	expect(t, hr.do("POST", "/staff/jobs/"+jobID+"/publish", map[string]any{"version": 2}), 200, "terbit")
	_, app1 := e.applyAs("versi.a@contoh.test", "3201014507990811", "versi-konten")
	_, app2 := e.applyAs("versi.b@contoh.test", "3201014507990812", "versi-konten")
	cand3, app3 := e.applyAs("versi.c@contoh.test", "3201014507990813", "versi-konten")
	tl := cand3.do("GET", fmt.Sprintf("/me/applications/%s/timeline", app3), nil)
	expect(t, cand3.do("POST", fmt.Sprintf("/me/applications/%s/withdraw", app3), map[string]any{"version": tl.Body["version"]}), 200, "tarik lamaran ketiga")

	expectFieldErr(t, hr.do("PUT", "/staff/jobs/"+jobID+"/content", map[string]any{"expectedVersion": 3, "description": "JD baru", "requirements": "Syarat awal"}), "reason", "tayang tanpa alasan")
	expectErrCode(t, hr.do("PUT", "/staff/jobs/"+jobID+"/content", map[string]any{"expectedVersion": 1, "description": "JD baru", "requirements": "Syarat awal", "reason": "Penyesuaian shift kerja"}), 409, "stale_version", "versi basi")
	expect(t, e.client().mustLogin("hr.ti@arunika.example").do("PUT", "/staff/jobs/"+jobID+"/content", map[string]any{"expectedVersion": 3, "description": "x", "requirements": "y", "reason": "Penyesuaian shift kerja"}), 404, "unit lain")
	r = hr.do("PUT", "/staff/jobs/"+jobID+"/content", map[string]any{"expectedVersion": 3, "description": "JD baru: shift malam", "requirements": "Syarat awal", "reason": "Penyesuaian shift kerja"})
	expect(t, r, 200, "ubah konten tayang")
	if r.Body["notified"] != float64(2) {
		t.Fatalf("hanya pelamar aktif diberi tahu: %s", r.Raw)
	}
	for _, a := range []fmt.Stringer{app1, app2} {
		if n := e.count(`SELECT count(*) FROM outbox WHERE topic = 'job.content_changed' AND aggregate_id = $1`, a.String()); n != 1 {
			t.Fatalf("event untuk %s: %d", a, n)
		}
	}
	if n := e.count(`SELECT count(*) FROM outbox WHERE topic = 'job.content_changed' AND aggregate_id = $1`, app3.String()); n != 0 {
		t.Fatal("lamaran yang ditarik tidak diberi tahu")
	}
	// Tanpa perubahan: tidak menaikkan versi.
	same := hr.do("PUT", "/staff/jobs/"+jobID+"/content", map[string]any{"expectedVersion": 4, "description": "JD baru: shift malam", "requirements": "Syarat awal", "reason": "Tidak berubah apa pun"})
	if same.Body["job"].(map[string]any)["version"] != float64(4) {
		t.Fatalf("tanpa perubahan versi tetap: %s", same.Raw)
	}
	// Kuota lowongan tayang: berversi dan dikabarkan ke HM PTK, tidak ke kandidat.
	expect(t, hr.do("PATCH", "/staff/jobs/"+jobID, map[string]any{"expectedVersion": 4, "quota": 3}), 200, "kuota tayang")
	if n := e.count(`SELECT count(*) FROM outbox WHERE topic = 'job.quota_changed' AND payload->>'userId' = $1`, hmID.String()); n != 1 {
		t.Fatalf("kabar kuota ke HM: %d", n)
	}
	v := hr.do("GET", "/staff/jobs/"+jobID+"/content", nil)
	expect(t, v, 200, "konten dan riwayat versi")
	if v.Body["description"] != "JD baru: shift malam" || v.Body["version"] != float64(5) {
		t.Fatalf("konten terkini: %s", v.Raw)
	}
	items := v.Body["versions"].([]any)
	if len(items) != 2 || items[0].(map[string]any)["kind"] != "quota" || items[1].(map[string]any)["kind"] != "content" {
		t.Fatalf("riwayat versi: %s", v.Raw)
	}
	ch := items[1].(map[string]any)["changes"].(map[string]any)["description"].(map[string]any)
	if ch["from"] != "JD draft" || ch["to"] != "JD baru: shift malam" || items[1].(map[string]any)["notified"] != float64(2) {
		t.Fatalf("isi versi konten: %v", ch)
	}
	if _, err := e.pool.Exec(t.Context(), `DELETE FROM job_content_versions WHERE job_id = $1`, jobID); err == nil {
		t.Fatal("riwayat versi harus menolak DELETE")
	}
	// Worker mengirim email ke kandidat dengan template baru.
	e.worker.Drain(context.Background())
	if n := e.count(`SELECT count(*) FROM notifications WHERE template_key = 'job_content_changed'`); n != 2 {
		t.Fatalf("notifikasi kandidat: %d", n)
	}
	expect(t, hr.do("POST", "/staff/jobs/"+jobID+"/close", map[string]any{"version": 5}), 200, "tutup")
	expectErrCode(t, hr.do("PUT", "/staff/jobs/"+jobID+"/content", map[string]any{"expectedVersion": 6, "description": "a", "requirements": "b", "reason": "Setelah ditutup"}), 409, "invalid_status", "lowongan ditutup")
}
