package app

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Pekerjaan 2-10 bagian d: talent pool dapat dipakai staf (cari + undang melamar) dan pengumuman terkirim lewat email.

func poolNames(r resp) map[string]map[string]any {
	out := map[string]map[string]any{}
	items, _ := r.Body["items"].([]any)
	for _, it := range items {
		m := it.(map[string]any)
		out[m["fullName"].(string)] = m
	}
	return out
}

func TestTalentPoolStaffSearchAndInvite(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	jobs := map[string]string{}
	for _, s := range []string{"operator-produksi-karawang", "operator-forklift-karawang", "backend-engineer"} {
		jobs[s] = idOf(e.client().do("GET", "/jobs/"+s, nil), "id")
	}
	optIn := func(c *client, v bool) {
		t.Helper()
		expect(t, c.do("PUT", "/me/talent-pool", map[string]any{"optIn": v}), 200, "ubah persetujuan talent pool")
	}

	// A melamar operator (track OPERATOR) lalu opt-in; B opt-in tanpa lamaran; C opt-in lalu mencabut; D tidak pernah opt-in.
	a := e.registerVerified("pool.a@contoh.test", "Pool Arif", "3201014507996101")
	expect(t, a.do("POST", "/jobs/operator-produksi-karawang/apply", nil), 201, "A melamar")
	optIn(a, true)
	b := e.registerVerified("pool.b@contoh.test", "Pool Bunga", "3201014507996102")
	optIn(b, true)
	c := e.registerVerified("pool.c@contoh.test", "Pool Citra", "3201014507996103")
	optIn(c, true)
	optIn(c, false)
	e.registerVerified("pool.d@contoh.test", "Pool Dodi", "3201014507996104")
	cID, bID, aID := e.userID("pool.c@contoh.test").String(), e.userID("pool.b@contoh.test").String(), e.userID("pool.a@contoh.test").String()

	// Akses: examiner dan kandidat 403.
	expect(t, e.client().mustLogin("penguji@arunika.example").do("GET", "/staff/talent-pool", nil), 403, "examiner mencari")
	expect(t, a.do("GET", "/staff/talent-pool", nil), 403, "kandidat mencari")

	hr := e.client().mustLogin("hr.ops@arunika.example")
	r := hr.do("GET", "/staff/talent-pool", nil)
	expect(t, r, 200, "HR mencari")
	got := poolNames(r)
	if got["Pool Arif"] == nil || got["Pool Bunga"] == nil || got["Pool Citra"] != nil || got["Pool Dodi"] != nil {
		t.Fatalf("anggota talent pool salah: %s", r.Raw)
	}
	for _, bad := range []string{"email", "nik", "phone", "@contoh.test", "081234567890"} {
		if strings.Contains(string(r.Raw), bad) {
			t.Fatalf("hasil talent pool memuat %q: %s", bad, r.Raw)
		}
	}
	if la := got["Pool Arif"]["lastApplication"].(map[string]any); la["jobTitle"] != "Operator Produksi" || la["status"] != "active" {
		t.Fatalf("lamaran terakhir A: %v", la)
	}
	if got["Pool Bunga"]["lastApplication"] != nil || got["Pool Arif"]["education"] != "SMA_SMK" {
		t.Fatalf("ringkasan B/A: %s", r.Raw)
	}

	// Filter: track, jenjang, kata kunci (wildcard LIKE di-escape), validasi.
	if g := poolNames(hr.do("GET", "/staff/talent-pool?track=OPERATOR", nil)); g["Pool Arif"] == nil || g["Pool Bunga"] != nil {
		t.Fatalf("filter track: %v", g)
	}
	if g := poolNames(hr.do("GET", "/staff/talent-pool?minEducation=S1_D4", nil)); g["Pool Arif"] != nil || g["Pool Bunga"] != nil {
		t.Fatalf("filter jenjang S1/D4 memuat lulusan SMK: %v", g)
	}
	if g := poolNames(hr.do("GET", "/staff/talent-pool?q=bun", nil)); g["Pool Bunga"] == nil || g["Pool Arif"] != nil {
		t.Fatalf("filter kata kunci: %v", g)
	}
	if g := poolNames(hr.do("GET", "/staff/talent-pool?q=%25", nil)); len(g) != 0 {
		t.Fatalf("%% harus diperlakukan harfiah: %v", g)
	}
	expectFieldErr(t, hr.do("GET", "/staff/talent-pool?track=DIREKSI", nil), "track", "track tidak dikenal")
	expectFieldErr(t, hr.do("GET", "/staff/talent-pool?minEducation=S9", nil), "minEducation", "jenjang tidak dikenal")

	// Undangan: lowongan di luar scope 422, tidak tayang 409, sudah melamar 409, bukan anggota 404, ganda 409.
	inv := func(c *client, user, job string) resp {
		return c.do("POST", "/staff/talent-pool/"+user+"/invitations", map[string]any{"jobId": job})
	}
	expectFieldErr(t, inv(hr, bID, jobs["backend-engineer"]), "jobId", "lowongan unit lain")
	dataAnalyst := e.scalar(`SELECT id::text FROM job_openings WHERE slug = 'data-analyst'`).(string)
	expectFieldErr(t, inv(hr, bID, dataAnalyst), "jobId", "lowongan draft unit lain")
	if _, err := e.pool.Exec(ctx, `UPDATE job_openings SET status = 'closed', closed_at = now() WHERE slug = 'operator-forklift-karawang'`); err != nil {
		t.Fatal(err)
	}
	expectCode(t, inv(hr, bID, jobs["operator-forklift-karawang"]), 409, "job_not_open", "lowongan ditutup")
	expectCode(t, inv(hr, aID, jobs["operator-produksi-karawang"]), 409, "already_applied", "A sudah melamar")
	expect(t, inv(hr, cID, jobs["operator-produksi-karawang"]), 404, "C sudah mencabut persetujuan")
	expect(t, inv(hr, e.userID("pool.d@contoh.test").String(), jobs["operator-produksi-karawang"]), 404, "D tidak pernah opt-in")
	expect(t, inv(hr, bID, jobs["operator-produksi-karawang"]), 201, "undang B")
	expectCode(t, inv(hr, bID, jobs["operator-produksi-karawang"]), 409, "already_invited", "undang B dua kali")

	// Recruiter TI (scope satu lowongan) dapat mencari dan mengundang ke lowongannya, bukan ke lowongan lain.
	rti := e.client().mustLogin("rekruter.ti@arunika.example")
	expect(t, rti.do("GET", "/staff/talent-pool", nil), 200, "recruiter TI mencari")
	expectFieldErr(t, inv(rti, aID, jobs["operator-produksi-karawang"]), "jobId", "recruiter TI ke lowongan di luar scope")
	expect(t, inv(rti, aID, jobs["backend-engineer"]), 201, "recruiter TI mengundang A")

	// Persetujuan dicabut sesudah diundang dan sebelum worker berjalan: undangan tidak terkirim.
	optIn(a, false)
	e.worker.Drain(ctx)
	if n := e.count(`SELECT count(*) FROM email_deliveries WHERE template_key = 'talent_pool_invite' AND to_user_id = $1 AND status = 'sent'`, bID); n != 1 {
		t.Fatalf("email undangan B: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM notifications WHERE template_key = 'talent_pool_invite' AND user_id = $1`, bID); n != 1 {
		t.Fatalf("inbox undangan B: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM email_deliveries WHERE template_key = 'talent_pool_invite' AND to_user_id = $1`, aID); n != 0 {
		t.Fatalf("undangan terkirim ke kandidat yang mencabut persetujuan: %d", n)
	}
	g := poolNames(hr.do("GET", "/staff/talent-pool", nil))
	if ids := g["Pool Bunga"]["invitedJobIds"].([]any); len(ids) != 1 || ids[0] != jobs["operator-produksi-karawang"] {
		t.Fatalf("invitedJobIds B: %v", ids)
	}
	if g["Pool Arif"] != nil {
		t.Fatal("A yang mencabut persetujuan masih tampil")
	}

	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'talentpool.invite'`); n != 2 {
		t.Fatalf("audit undangan: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'talentpool.search'`); n < 5 {
		t.Fatalf("audit pencarian: %d", n)
	}
	if _, err := e.pool.Exec(ctx, `UPDATE talent_pool_invitations SET created_at = now()`); err == nil {
		t.Fatal("undangan talent pool dapat diubah")
	}
}

func TestAnnouncementEmailBroadcast(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	opJob := idOf(e.client().do("GET", "/jobs/operator-produksi-karawang", nil), "id")
	a, _ := e.applyAs("siar.a@contoh.test", "3201014507997101", "operator-produksi-karawang")
	_, appB := e.applyAs("siar.b@contoh.test", "3201014507997102", "operator-produksi-karawang")
	e.applyAs("siar.c@contoh.test", "3201014507997103", "backend-engineer")
	aID, bID, cID := e.userID("siar.a@contoh.test").String(), e.userID("siar.b@contoh.test").String(), e.userID("siar.c@contoh.test").String()
	// B menarik lamaran: bukan pelamar aktif, tidak menerima pengumuman lowongan.
	if _, err := e.pool.Exec(ctx, `UPDATE job_applications SET status = 'withdrawn' WHERE id = $1`, appB); err != nil {
		t.Fatal(err)
	}
	e.worker.Drain(ctx)

	hr := e.client().mustLogin("hr.ops@arunika.example")
	publish := func(body map[string]any, notify bool) resp {
		t.Helper()
		r := hr.do("POST", "/staff/announcements", body)
		expect(t, r, 201, "buat pengumuman")
		p := hr.do("POST", "/staff/announcements/"+idOf(r, "id")+"/publish", map[string]any{"version": r.Body["version"], "notify": notify})
		expect(t, p, 200, "terbitkan pengumuman")
		return p
	}
	sentTo := func(title string) map[string]bool {
		out := map[string]bool{}
		rows, err := e.pool.Query(ctx, `SELECT d.to_user_id::text FROM email_deliveries d JOIN notifications n ON n.event_id = d.event_id AND n.user_id = d.to_user_id
			WHERE d.template_key = 'announcement' AND d.status = 'sent' AND n.subject LIKE '%' || $1`, title)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				t.Fatal(err)
			}
			out[id] = true
		}
		return out
	}

	// Sasaran lowongan: hanya pelamar aktif lowongan itu.
	p := publish(annBody("Jadwal Psikotes Operator", "job", map[string]any{"targetJobId": opJob}), true)
	active := e.count(`SELECT count(DISTINCT candidate_user_id) FROM job_applications WHERE job_id = $1 AND status = 'active'`, opJob)
	if p.Body["notifiedCount"].(float64) != float64(active) || p.Body["notifiedAt"] == nil {
		t.Fatalf("notifiedCount %v, pelamar aktif %d", p.Body["notifiedCount"], active)
	}
	e.worker.Drain(ctx)
	got := sentTo("Jadwal Psikotes Operator")
	if !got[aID] || got[bID] || got[cID] || int64(len(got)) != active {
		t.Fatalf("penerima pengumuman lowongan: %v", got)
	}
	if n := e.count(`SELECT count(*) FROM notifications WHERE template_key = 'announcement' AND user_id = $1 AND body LIKE '%Isi pengumuman Jadwal Psikotes Operator%'`, aID); n != 1 {
		t.Fatalf("inbox A tanpa isi pengumuman: %d", n)
	}
	_ = a

	// Sasaran track STAFF: C (backend-engineer = STAFF) menerima, A (OPERATOR) tidak.
	publish(annBody("Info Track Staff", "track", map[string]any{"targetTrack": "STAFF"}), true)
	e.worker.Drain(ctx)
	if got := sentTo("Info Track Staff"); !got[cID] || got[aID] {
		t.Fatalf("penerima pengumuman track: %v", got)
	}

	// Tanpa pilihan kirim: tidak ada antrean.
	p = publish(annBody("Hanya Portal", "all", nil), false)
	if p.Body["notifiedAt"] != nil || e.count(`SELECT count(*) FROM outbox WHERE topic = 'announcement.published' AND aggregate_id = $1`, idOf(p, "id")) != 0 {
		t.Fatalf("pengumuman tanpa kirim diantre: %s", p.Raw)
	}

	// Terjadwal: antre mulai waktu tampil, belum terkirim sekarang.
	p = publish(annBody("Pengumuman Besok", "all", map[string]any{"visibleFrom": time.Now().Add(24 * time.Hour).UTC()}), true)
	e.worker.Drain(ctx)
	if n := e.count(`SELECT count(*) FROM outbox WHERE aggregate_id = $1 AND status = 'pending' AND available_at > now() + interval '23 hours'`, idOf(p, "id")); n == 0 || len(sentTo("Pengumuman Besok")) != 0 {
		t.Fatalf("pengumuman terjadwal terkirim lebih awal (antre %d)", n)
	}

	// Ditarik sebelum worker berjalan: tidak terkirim.
	p = publish(annBody("Pengumuman Salah", "all", nil), true)
	expect(t, hr.do("POST", "/staff/announcements/"+idOf(p, "id")+"/withdraw", map[string]any{"version": p.Body["version"], "reason": "Salah ketik jadwal"}), 200, "tarik")
	e.worker.Drain(ctx)
	if got := sentTo("Pengumuman Salah"); len(got) != 0 {
		t.Fatalf("pengumuman yang ditarik tetap terkirim: %v", got)
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'announcement.publish' AND (detail->>'notified_count') IS NOT NULL`); n != 4 {
		t.Fatalf("audit terbit dengan jumlah penerima: %d", n)
	}
}
