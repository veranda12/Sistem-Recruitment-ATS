package app

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// Paket 4: pengumuman bertarget dan persetujuan talent pool.

func annBody(title, target string, extra map[string]any) map[string]any {
	b := map[string]any{"title": title, "body": "Isi pengumuman " + title, "targetType": target, "visibleFrom": time.Now().Add(-time.Hour).UTC()}
	for k, v := range extra {
		b[k] = v
	}
	return b
}

// createAnn membuat pengumuman lalu (bila publish) menerbitkannya; mengembalikan id dan versi terakhir.
func createAnn(t *testing.T, hr *client, body map[string]any, publish bool) (string, float64) {
	t.Helper()
	r := hr.do("POST", "/staff/announcements", body)
	expect(t, r, 201, "buat pengumuman "+body["title"].(string))
	id, ver := idOf(r, "id"), r.Body["version"].(float64)
	if publish {
		p := hr.do("POST", "/staff/announcements/"+id+"/publish", map[string]any{"version": ver})
		expect(t, p, 200, "terbitkan "+body["title"].(string))
		ver = p.Body["version"].(float64)
	}
	return id, ver
}

func titles(r resp, key string) []string {
	out := []string{}
	items, _ := r.Body[key].([]any)
	for _, it := range items {
		out = append(out, it.(map[string]any)["title"].(string))
	}
	return out
}

func has(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func TestAnnouncementValidationAndAccess(t *testing.T) {
	e := newEnv(t)
	hr := e.client().mustLogin("hr.ops@arunika.example")
	jobs := map[string]string{}
	for _, s := range []string{"operator-produksi-karawang", "backend-engineer"} {
		jobs[s] = idOf(e.client().do("GET", "/jobs/"+s, nil), "id")
	}

	// 6. Tanpa izin: recruiter dan examiner 403 (staf), kandidat 403 (jenis akun).
	expect(t, e.client().mustLogin("rekruter.ops@arunika.example").do("POST", "/staff/announcements", annBody("Coba", "all", nil)), 403, "recruiter membuat")
	expect(t, e.client().mustLogin("penguji@arunika.example").do("GET", "/staff/announcements", nil), 403, "examiner membaca daftar staf")
	cand := e.registerVerified("pengumuman.akses@contoh.test", "Kandidat Akses", "3201014507995101")
	expect(t, cand.do("POST", "/staff/announcements", annBody("Coba", "all", nil)), 403, "kandidat membuat")

	// 1. Validasi 422 per field.
	from := time.Now().UTC()
	cases := []struct {
		name  string
		body  map[string]any
		field string
	}{
		{"judul terlalu pendek", annBody("ab", "all", nil), "title"},
		{"judul terlalu panjang", annBody(strings.Repeat("j", 201), "all", nil), "title"},
		{"isi kosong", annBody("Judul sah", "all", map[string]any{"body": "   "}), "body"},
		{"isi > 5000", annBody("Judul sah", "all", map[string]any{"body": strings.Repeat("x", 5001)}), "body"},
		{"sasaran tidak dikenal", annBody("Judul sah", "unit", nil), "targetType"},
		{"akhir sama dengan mulai", annBody("Judul sah", "all", map[string]any{"visibleFrom": from, "visibleUntil": from}), "visibleUntil"},
		{"akhir sebelum mulai", annBody("Judul sah", "all", map[string]any{"visibleFrom": from, "visibleUntil": from.Add(-time.Minute)}), "visibleUntil"},
		{"tanpa waktu mulai", map[string]any{"title": "Judul sah", "body": "Isi", "targetType": "all"}, "visibleFrom"},
		{"track tanpa track", annBody("Judul sah", "track", nil), "targetTrack"},
		{"track tidak dikenal", annBody("Judul sah", "track", map[string]any{"targetTrack": "DIREKSI"}), "targetTrack"},
		{"job tanpa lowongan", annBody("Judul sah", "job", nil), "targetJobId"},
		{"job tidak ada", annBody("Judul sah", "job", map[string]any{"targetJobId": "00000000-0000-0000-0000-000000000001"}), "targetJobId"},
		{"job di luar scope unit", annBody("Judul sah", "job", map[string]any{"targetJobId": jobs["backend-engineer"]}), "targetJobId"},
	}
	for _, tc := range cases {
		r := hr.do("POST", "/staff/announcements", tc.body)
		expect(t, r, 422, tc.name)
		if fe := r.Body["error"].(map[string]any)["fieldErrors"].(map[string]any); fe[tc.field] == nil {
			t.Fatalf("%s: fieldErrors %s tidak ada: %s", tc.name, tc.field, r.Raw)
		}
	}
	if n := e.count(`SELECT count(*) FROM announcements`); n != 0 {
		t.Fatalf("pengumuman tidak sah tersimpan: %d", n)
	}

	// Pengumuman lowongan unit lain tidak terlihat dan tidak dapat diubah oleh HR unit OPS.
	hrTI := e.client().mustLogin("hr.ti@arunika.example")
	tiID, tiVer := createAnn(t, hrTI, annBody("Info Backend", "job", map[string]any{"targetJobId": jobs["backend-engineer"]}), false)
	if has(titles(hr.do("GET", "/staff/announcements", nil), "items"), "Info Backend") {
		t.Fatal("pengumuman lowongan unit lain terlihat")
	}
	expect(t, hr.do("POST", "/staff/announcements/"+tiID+"/publish", map[string]any{"version": tiVer}), 404, "terbitkan pengumuman unit lain")

	// 5. Versi basi 409; 6. withdraw beralasan, diaudit, baris tetap ada; pengumuman ditarik tidak dapat diubah.
	id, ver := createAnn(t, hr, annBody("Jadwal Psikotes", "all", nil), true)
	upd := hr.do("PUT", "/staff/announcements/"+id, annBody("Jadwal Psikotes (revisi)", "all", map[string]any{"version": ver}))
	expect(t, upd, 200, "ubah pengumuman terbit")
	if upd.Body["version"].(float64) != ver+1 || upd.Body["status"] != "published" {
		t.Fatalf("hasil ubah: %s", upd.Raw)
	}
	expectCode(t, hr.do("PUT", "/staff/announcements/"+id, annBody("Basi", "all", map[string]any{"version": ver})), 409, "stale_version", "ubah dengan versi basi")
	expectCode(t, hr.do("POST", "/staff/announcements/"+id+"/withdraw", map[string]any{"version": ver, "reason": "Jadwal berubah"}), 409, "stale_version", "tarik dengan versi basi")
	expect(t, hr.do("POST", "/staff/announcements/"+id+"/withdraw", map[string]any{"version": ver + 1, "reason": "x"}), 422, "tarik tanpa alasan")
	wd := hr.do("POST", "/staff/announcements/"+id+"/withdraw", map[string]any{"version": ver + 1, "reason": "Jadwal psikotes diundur"})
	expect(t, wd, 200, "tarik pengumuman")
	if n := e.count(`SELECT count(*) FROM announcements WHERE id = $1 AND status = 'withdrawn' AND withdraw_reason = 'Jadwal psikotes diundur' AND withdrawn_at IS NOT NULL`, id); n != 1 {
		t.Fatal("baris pengumuman ditarik tidak ada atau berubah")
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'announcement.withdraw' AND target_id = $1 AND reason = 'Jadwal psikotes diundur' AND actor_user_id = $2`,
		id, e.userID("hr.ops@arunika.example")); n != 1 {
		t.Fatal("audit penarikan")
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE target_type = 'announcement' AND target_id = $1 AND action IN ('announcement.create','announcement.publish','announcement.update')`, id); n != 3 {
		t.Fatalf("audit buat/terbit/ubah: %d", n)
	}
	expectCode(t, hr.do("PUT", "/staff/announcements/"+id, annBody("Lagi", "all", map[string]any{"version": wd.Body["version"]})), 409, "announcement_withdrawn", "ubah pengumuman ditarik")
	expectCode(t, hr.do("POST", "/staff/announcements/"+id+"/publish", map[string]any{"version": wd.Body["version"]}), 409, "invalid_status", "terbitkan ulang pengumuman ditarik")
	expect(t, hr.do("DELETE", "/staff/announcements/"+id, nil), 404, "hapus pengumuman tidak tersedia")
}

func TestAnnouncementVisibility(t *testing.T) {
	e := newEnv(t)
	hr := e.client().mustLogin("hr.ops@arunika.example")
	pub := e.client()
	opID := idOf(pub.do("GET", "/jobs/operator-produksi-karawang", nil), "id")
	now := time.Now().UTC()

	createAnn(t, hr, annBody("Umum Terbit", "all", nil), true)
	createAnn(t, hr, annBody("Operator Terbit", "track", map[string]any{"targetTrack": "OPERATOR"}), true)
	createAnn(t, hr, annBody("Staff Terbit", "track", map[string]any{"targetTrack": "STAFF"}), true)
	createAnn(t, hr, annBody("Masih Draft", "all", nil), false)
	createAnn(t, hr, annBody("Mulai Besok", "all", map[string]any{"visibleFrom": now.Add(24 * time.Hour)}), true)
	createAnn(t, hr, annBody("Sudah Lewat", "all", map[string]any{"visibleFrom": now.Add(-48 * time.Hour), "visibleUntil": now.Add(-24 * time.Hour)}), true)
	wid, wver := createAnn(t, hr, annBody("Sudah Ditarik", "all", nil), true)
	expect(t, hr.do("POST", "/staff/announcements/"+wid+"/withdraw", map[string]any{"version": wver, "reason": "Salah informasi"}), 200, "tarik")
	createAnn(t, hr, annBody("Khusus Operator Produksi", "job", map[string]any{"targetJobId": opID}), true)
	xss := "<script>window.__xss=1</script><b>tebal</b>"
	createAnn(t, hr, annBody("Isi Berbahaya", "all", map[string]any{"body": xss}), true)

	// 2 + 3. Portal: hanya terbit dan dalam periode; target job tidak tampil di portal.
	all := titles(pub.do("GET", "/announcements", nil), "items")
	for _, want := range []string{"Umum Terbit", "Operator Terbit", "Staff Terbit", "Isi Berbahaya"} {
		if !has(all, want) {
			t.Fatalf("%q tidak tampil di portal: %v", want, all)
		}
	}
	for _, not := range []string{"Masih Draft", "Mulai Besok", "Sudah Lewat", "Sudah Ditarik", "Khusus Operator Produksi"} {
		if has(all, not) {
			t.Fatalf("%q tidak boleh tampil di portal: %v", not, all)
		}
	}
	op := titles(pub.do("GET", "/announcements?track=OPERATOR", nil), "items")
	if !has(op, "Operator Terbit") || !has(op, "Umum Terbit") || has(op, "Staff Terbit") {
		t.Fatalf("filter track OPERATOR: %v", op)
	}
	expect(t, pub.do("GET", "/announcements?track=DIREKSI", nil), 422, "track tidak dikenal")

	// Target job hanya di detail lowongan itu.
	if d := titles(pub.do("GET", "/jobs/operator-produksi-karawang", nil), "announcements"); len(d) != 1 || d[0] != "Khusus Operator Produksi" {
		t.Fatalf("pengumuman di detail lowongan target: %v", d)
	}
	if d := titles(pub.do("GET", "/jobs/supervisor-quality-control", nil), "announcements"); len(d) != 0 {
		t.Fatalf("pengumuman bocor ke lowongan lain: %v", d)
	}

	// 4. Isi dikembalikan apa adanya sebagai teks (klien wajib merender sebagai teks; dibuktikan di E2E).
	raw := string(pub.do("GET", "/announcements", nil).Raw)
	var body struct {
		Items []struct{ Title, Body string } `json:"items"`
	}
	_ = json.Unmarshal([]byte(raw), &body)
	for _, it := range body.Items {
		if it.Title == "Isi Berbahaya" && it.Body != xss {
			t.Fatalf("isi diubah: %q", it.Body)
		}
	}

	// 7. Kandidat yang melamar lowongan target melihat pengumumannya; kandidat lain tidak.
	x := e.registerVerified("pengumuman.x@contoh.test", "Kandidat X", "3201014507995201")
	expect(t, x.do("POST", "/jobs/operator-produksi-karawang/apply", nil), 201, "X melamar")
	y := e.registerVerified("pengumuman.y@contoh.test", "Kandidat Y", "3201014507995202")
	expect(t, y.do("POST", "/jobs/supervisor-quality-control/apply", nil), 201, "Y melamar lowongan lain")
	if got := titles(x.do("GET", "/me/announcements", nil), "items"); len(got) != 1 || got[0] != "Khusus Operator Produksi" {
		t.Fatalf("pengumuman kandidat X: %v", got)
	}
	if got := titles(y.do("GET", "/me/announcements", nil), "items"); len(got) != 0 {
		t.Fatalf("pengumuman kandidat Y: %v", got)
	}
	expect(t, hr.do("GET", "/me/announcements", nil), 403, "staf ke endpoint kandidat")
}

func TestTalentPoolConsent(t *testing.T) {
	e := newEnv(t)
	c := e.registerVerified("talentpool@contoh.test", "Kandidat Talent", "3201014507995301")
	uid := e.userID("talentpool@contoh.test")

	// 8. Bawaan tidak setuju; teks dan versi persetujuan dari server.
	g := c.do("GET", "/me/talent-pool", nil)
	expect(t, g, 200, "status awal")
	if g.Body["optedIn"] != false || g.Body["consentVersion"] == "" || len(g.Body["consentText"].(string)) < 50 || g.Body["since"] != nil {
		t.Fatalf("status awal: %s", g.Raw)
	}
	expect(t, c.do("PUT", "/me/talent-pool", map[string]any{}), 422, "tanpa optIn")

	in := c.do("PUT", "/me/talent-pool", map[string]any{"optIn": true})
	expect(t, in, 200, "opt-in")
	if in.Body["optedIn"] != true || in.Body["since"] == nil || in.Body["agreedVersion"] != g.Body["consentVersion"] {
		t.Fatalf("opt-in: %s", in.Raw)
	}
	expect(t, c.do("PUT", "/me/talent-pool", map[string]any{"optIn": true}), 200, "opt-in ulang (idempoten)")
	if n := e.count(`SELECT count(*) FROM talent_pool_consents WHERE user_id = $1`, uid); n != 1 {
		t.Fatalf("riwayat setelah opt-in ganda: %d", n)
	}
	out := c.do("PUT", "/me/talent-pool", map[string]any{"optIn": false})
	expect(t, out, 200, "cabut")
	if out.Body["optedIn"] != false {
		t.Fatalf("cabut: %s", out.Raw)
	}
	if n := e.count(`SELECT count(*) FROM talent_pool_consents WHERE user_id = $1`, uid); n != 2 {
		t.Fatalf("riwayat setelah cabut: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM talent_pool_consents WHERE user_id = $1 AND source = 'candidate' AND consent_version = $2
		AND opted_in = (id = (SELECT min(id) FROM talent_pool_consents WHERE user_id = $1))`, uid, g.Body["consentVersion"]); n != 2 {
		t.Fatal("isi riwayat: baris pertama setuju, kedua cabut, versi sama")
	}
	// Riwayat append-only: UPDATE dan DELETE ditolak trigger.
	for _, sql := range []string{`UPDATE talent_pool_consents SET opted_in = true WHERE user_id = $1`, `DELETE FROM talent_pool_consents WHERE user_id = $1`} {
		if _, err := e.pool.Exec(context.Background(), sql, uid); err == nil {
			t.Fatalf("riwayat dapat diubah: %s", sql)
		}
	}

	// 9. Staf tidak dapat mengubah persetujuan kandidat; kandidat lain hanya melihat miliknya.
	hr := e.client().mustLogin("hr.ops@arunika.example")
	expect(t, hr.do("PUT", "/me/talent-pool", map[string]any{"optIn": true}), 403, "staf mengubah persetujuan")
	other := e.registerVerified("talentpool.lain@contoh.test", "Kandidat Lain", "3201014507995302")
	expect(t, c.do("PUT", "/me/talent-pool", map[string]any{"optIn": true}), 200, "opt-in lagi")
	if r := other.do("GET", "/me/talent-pool", nil); r.Body["optedIn"] != false {
		t.Fatalf("kandidat lain melihat status orang lain: %s", r.Raw)
	}
	if n := e.count(`SELECT count(*) FROM talent_pool_consents WHERE user_id = $1`, e.userID("talentpool.lain@contoh.test")); n != 0 {
		t.Fatal("riwayat kandidat lain tercipta")
	}

	// F15. Detail lamaran staf hanya memuat status opt-in.
	ap := c.do("POST", "/jobs/operator-produksi-karawang/apply", nil)
	expect(t, ap, 201, "melamar")
	det := e.client().mustLogin("rekruter.ops@arunika.example").do("GET", "/applications/"+idOf(ap, "applicationId"), nil)
	expect(t, det, 200, "detail lamaran")
	if tp, ok := det.Body["talentPool"].(map[string]any); !ok || tp["optedIn"] != true || len(tp) != 1 {
		t.Fatalf("talentPool di detail lamaran: %v", det.Body["talentPool"])
	}

	// 10. Ekspor privasi memuat riwayat; 11. anonimisasi tetap berhasil dan mencabut persetujuan.
	admin := e.client().mustLogin("admin@arunika.example")
	sub := e.registerVerified("talentpool.subjek@contoh.test", "Subjek Talent", "3201014507995303")
	subID := e.userID("talentpool.subjek@contoh.test")
	expect(t, sub.do("PUT", "/me/talent-pool", map[string]any{"optIn": true}), 200, "subjek opt-in")
	code, body := admin.get("/api/v1/admin/privacy/candidates/" + subID.String() + "/export")
	var exp struct {
		Data map[string][]map[string]any `json:"data"`
	}
	_ = json.Unmarshal(body, &exp)
	if code != 200 || len(exp.Data["talent_pool"]) != 1 || exp.Data["talent_pool"][0]["opted_in"] != true || exp.Data["talent_pool"][0]["consent_version"] == nil {
		t.Fatalf("ekspor talent_pool %d: %v", code, exp.Data["talent_pool"])
	}
	expect(t, admin.do("POST", "/admin/privacy/candidates/"+subID.String()+"/anonymize",
		map[string]any{"reason": "Permintaan subjek data DSR-2026-11", "confirmEmail": "talentpool.subjek@contoh.test"}), 200, "anonimkan")
	if n := e.count(`SELECT count(*) FROM talent_pool_consents WHERE user_id = $1`, subID); n != 2 {
		t.Fatalf("riwayat setelah anonimisasi: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM talent_pool_consents WHERE id = (SELECT max(id) FROM talent_pool_consents WHERE user_id = $1)
		AND NOT opted_in AND source = 'erasure'`, subID); n != 1 {
		t.Fatal("anonimisasi tidak mencabut persetujuan")
	}
}
