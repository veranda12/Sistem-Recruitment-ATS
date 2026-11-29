package app

import (
	"strings"
	"testing"
	"time"
)

// Paket 2 BRD: syarat pendidikan per lowongan (Bab 3.3, 8.4) dan kategori histori lamaran Hijau/Kuning (Bab 4.2, 4.3).

// setPendidikan mengganti riwayat pendidikan kandidat (profil lengkap selain itu tetap).
func setPendidikan(t *testing.T, c *client, name string, edu ...map[string]any) {
	t.Helper()
	prof := completeProfile(name, "Karawang", int(c.do("GET", "/me/profile", nil).Body["version"].(float64)))
	list := []any{}
	for _, e := range edu {
		list = append(list, e)
	}
	prof["education"] = list
	expect(t, c.do("PUT", "/me/profile", prof), 200, "ubah pendidikan "+name)
}

func pendidikan(level string, gpa any) map[string]any {
	m := map[string]any{"level": level, "institution": "Institusi Uji " + level, "major": "Teknik", "startYear": 2015, "endYear": 2019}
	if gpa != nil {
		m["gpa"] = gpa
	}
	return m
}

// lowonganTerbit membuat lowongan dari requisition disetujui lalu menerbitkannya; mengembalikan slug.
func lowonganTerbit(t *testing.T, hr *client, reqID, slug string, extra map[string]any) string {
	t.Helper()
	body := map[string]any{"requisitionId": reqID}
	for k, v := range extra {
		body[k] = v
	}
	r := lowonganUji(hr, slug, body)
	expect(t, r, 201, "buat "+slug)
	expect(t, hr.do("POST", "/staff/jobs/"+idOf(r, "id")+"/publish", map[string]any{"version": 1}), 200, "terbitkan "+slug)
	return slug
}

func TestApplyEducationMinimum(t *testing.T) {
	e := newEnv(t)
	hr := e.client().mustLogin("hr.ops@arunika.example")
	reqID := requisitionDisetujui(t, e, "STAFF", 5)
	s1 := lowonganTerbit(t, hr, reqID, "syarat-s1", map[string]any{"minEducation": "S1_D4"})
	ipk := lowonganTerbit(t, hr, reqID, "syarat-s1-ipk3", map[string]any{"minEducation": "S1_D4", "minGpa": 3.0})
	bebas := lowonganTerbit(t, hr, reqID, "tanpa-syarat", nil)

	if d := e.client().do("GET", "/jobs/"+ipk, nil); d.Body["minEducation"] != "S1_D4" || d.Body["minGpa"] != 3.0 {
		t.Fatalf("detail publik harus memuat syarat: %v %v", d.Body["minEducation"], d.Body["minGpa"])
	}
	apps := func(slug string) int64 {
		return e.count(`SELECT count(*) FROM job_applications a JOIN job_openings j ON j.id = a.job_id WHERE j.slug = $1`, slug)
	}

	d3 := e.registerVerified("pend.d3@contoh.test", "Kandidat D3", "3201014507997501")
	setPendidikan(t, d3, "Kandidat D3", pendidikan("SMA", nil), pendidikan("D3", 3.8))
	r := d3.do("POST", "/jobs/"+s1+"/apply", nil)
	expectErrCode(t, r, 409, "education_not_met", "D3 melamar syarat S1/D4")
	if !strings.Contains(string(r.Raw), "S1/D4") || !strings.Contains(string(r.Raw), "D3") {
		t.Fatalf("pesan harus menyebut syarat dan jenjang kandidat: %s", r.Raw)
	}
	smk := e.registerVerified("pend.smk@contoh.test", "Kandidat SMK", "3201014507997502")
	expectErrCode(t, smk.do("POST", "/jobs/"+s1+"/apply", nil), 409, "education_not_met", "SMK melamar syarat S1/D4")
	if n := apps(s1); n != 0 {
		t.Fatalf("lamaran yang ditolak tidak boleh tersimpan, ada %d", n)
	}

	d4 := e.registerVerified("pend.d4@contoh.test", "Kandidat D4", "3201014507997503")
	setPendidikan(t, d4, "Kandidat D4", pendidikan("D4", nil))
	expect(t, d4.do("POST", "/jobs/"+s1+"/apply", nil), 201, "D4 setara S1")
	sarjana := e.registerVerified("pend.s1@contoh.test", "Kandidat S1", "3201014507997504")
	setPendidikan(t, sarjana, "Kandidat S1", pendidikan("S1", 2.75))
	expect(t, sarjana.do("POST", "/jobs/"+s1+"/apply", nil), 201, "S1 tanpa syarat IPK")

	// IPK: kurang, kosong, lalu memenuhi.
	expectErrCode(t, sarjana.do("POST", "/jobs/"+ipk+"/apply", nil), 409, "education_not_met", "IPK 2,75 untuk minimal 3")
	expectErrCode(t, d4.do("POST", "/jobs/"+ipk+"/apply", nil), 409, "education_not_met", "IPK kosong")
	setPendidikan(t, sarjana, "Kandidat S1", pendidikan("S1", 3.25))
	expect(t, sarjana.do("POST", "/jobs/"+ipk+"/apply", nil), 201, "IPK 3,25 memenuhi")

	// Lowongan tanpa syarat: perilaku lama, kandidat SMK tetap bisa melamar.
	expect(t, smk.do("POST", "/jobs/"+bebas+"/apply", nil), 201, "tanpa syarat")
}

func TestMTJobRequiresMinEducation(t *testing.T) {
	e := newEnv(t)
	hr := e.client().mustLogin("hr.ops@arunika.example")
	mt := map[string]any{"track": "MT_S1_D4", "workflowKey": "track-mt-s1-d4"}
	with := func(extra map[string]any) map[string]any {
		m := map[string]any{}
		for k, v := range mt {
			m[k] = v
		}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}
	expectFieldErr(t, lowonganUji(hr, "mt-tanpa-syarat", mt), "minEducation", "MT tanpa syarat pendidikan")
	expectFieldErr(t, lowonganUji(hr, "mt-sma", with(map[string]any{"minEducation": "SMA_SMK"})), "minEducation", "MT syarat SMA/SMK")
	expectFieldErr(t, lowonganUji(hr, "mt-d3", with(map[string]any{"minEducation": "D3"})), "minEducation", "MT syarat D3")
	reqID := requisitionDisetujui(t, e, "MT_S1_D4", 3)
	expectFieldErr(t, lowonganUji(hr, "mt-warisan-tanpa-syarat", map[string]any{"requisitionId": reqID, "workflowKey": "track-mt-s1-d4"}), "minEducation",
		"MT warisan requisition tanpa syarat")
	expect(t, lowonganUji(hr, "mt-s1", with(map[string]any{"minEducation": "S1_D4"})), 201, "MT S1/D4")
	created := lowonganUji(hr, "mt-s2-ipk", with(map[string]any{"minEducation": "S2", "minGpa": 3.5}))
	expect(t, created, 201, "MT S2 dengan IPK")

	// Validasi nilai.
	expectFieldErr(t, lowonganUji(hr, "syarat-tak-dikenal", map[string]any{"track": "STAFF", "minEducation": "S1"}), "minEducation", "kode jenjang tak dikenal")
	expectFieldErr(t, lowonganUji(hr, "ipk-lebih-4", map[string]any{"track": "STAFF", "minEducation": "D3", "minGpa": 4.5}), "minGpa", "IPK > 4")
	expectFieldErr(t, lowonganUji(hr, "ipk-tanpa-jenjang", map[string]any{"track": "STAFF", "minGpa": 3}), "minGpa", "IPK tanpa jenjang")
	if n := e.count(`SELECT count(*) FROM job_openings WHERE slug IN ('mt-tanpa-syarat','mt-sma','mt-d3','mt-warisan-tanpa-syarat','syarat-tak-dikenal','ipk-lebih-4','ipk-tanpa-jenjang')`); n != 0 {
		t.Fatalf("lowongan tidak valid tidak boleh tersimpan, ada %d", n)
	}
	if v := e.scalar(`SELECT min_education || '/' || min_gpa::text FROM job_openings WHERE slug = 'mt-s2-ipk'`); v != "S2/3.50" {
		t.Fatalf("syarat tersimpan: %v", v)
	}
	if v := e.scalar(`SELECT detail->>'minEducation' FROM audit_logs WHERE action = 'job.create' AND target_id = $1`, idOf(created, "id")); v != "S2" {
		t.Fatalf("audit job.create harus memuat syarat: %v", v)
	}
	if v := e.scalar(`SELECT min_education FROM job_openings WHERE slug = 'management-trainee-teknologi'`); v != "S1_D4" {
		t.Fatalf("lowongan MT seed harus bersyarat S1/D4: %v", v)
	}
}

func TestEducationSnapshotUnchanged(t *testing.T) {
	e := newEnv(t)
	hr := e.client().mustLogin("hr.ops@arunika.example")
	reqID := requisitionDisetujui(t, e, "STAFF", 3)
	a := lowonganTerbit(t, hr, reqID, "snapshot-a", map[string]any{"minEducation": "S1_D4"})
	b := lowonganTerbit(t, hr, reqID, "snapshot-b", map[string]any{"minEducation": "S1_D4"})
	c := e.registerVerified("pend.snapshot@contoh.test", "Kandidat Snapshot", "3201014507997505")
	setPendidikan(t, c, "Kandidat Snapshot", pendidikan("S1", 3.1))
	appA := idOf(c.do("POST", "/jobs/"+a+"/apply", nil), "applicationId")
	setPendidikan(t, c, "Kandidat Snapshot", pendidikan("D3", 3.1))
	if v := e.scalar(`SELECT profile->'profile'->'education'->0->>'level' FROM application_snapshots WHERE application_id = $1`, appA); v != "S1" {
		t.Fatalf("snapshot lamaran lama harus tetap S1: %v", v)
	}
	expectErrCode(t, c.do("POST", "/jobs/"+b+"/apply", nil), 409, "education_not_met", "lamaran baru memakai profil terbaru")
}

func TestHistoryCategory(t *testing.T) {
	e := newEnv(t)
	hr := e.client().mustLogin("hr.ops@arunika.example")
	admin := e.client().mustLogin("admin@arunika.example")
	cand := e.registerVerified("histori@contoh.test", "Kandidat Histori", "3201014507997506")
	setPendidikan(t, cand, "Kandidat Histori", pendidikan("S1", 3.4))

	tolak := func(staff *client, appID, alasan string) {
		t.Helper()
		d := staff.do("GET", "/applications/"+appID, nil)
		expect(t, staff.do("POST", "/applications/"+appID+"/transitions", map[string]any{"kind": "reject", "reason": alasan, "expectedVersion": d.Body["version"]}), 200, "tolak")
	}
	mundur := func(appID string, months int) {
		t.Helper()
		if _, err := e.pool.Exec(t.Context(), `UPDATE job_applications SET stage_entered_at = now() - make_interval(months => $2) WHERE id = $1`, appID, months); err != nil {
			t.Fatal(err)
		}
	}
	kategori := func(staff *client, appID string) map[string]any {
		t.Helper()
		r := staff.do("GET", "/applications/"+appID, nil)
		expect(t, r, 200, "detail lamaran")
		return r.Body["historyCategory"].(map[string]any)
	}
	alasan := func(h map[string]any) []any { return h["reasons"].([]any) }

	// Ditolak 2 bulan lalu di track OPERATOR, lalu melamar OPERATOR lagi: Kuning. Melamar MT: Hijau.
	lama := idOf(cand.do("POST", "/jobs/operator-produksi-karawang/apply", nil), "applicationId")
	tolak(hr, lama, "Belum memenuhi hasil tes")
	mundur(lama, 2)
	baru := idOf(cand.do("POST", "/jobs/operator-forklift-karawang/apply", nil), "applicationId")
	before := e.scalar(`SELECT status || '/' || stage_key || '/' || version FROM job_applications WHERE id = $1`, baru)
	h := kategori(hr, baru)
	if h["category"] != "KUNING" || len(alasan(h)) != 1 || !strings.Contains(h["note"].(string), "bukan penolakan otomatis") {
		t.Fatalf("harap KUNING dengan satu alasan dan catatan peninjauan manusia: %v", h)
	}
	r0 := alasan(h)[0].(map[string]any)
	if r0["track"] != "OPERATOR" || r0["visible"] != true || r0["applicationId"] != lama || r0["stage"] == "" || r0["cooldownMonths"] != 6.0 || r0["settingVersion"] != 0.0 {
		t.Fatalf("alasan Kuning: %v", r0)
	}
	if after := e.scalar(`SELECT status || '/' || stage_key || '/' || version FROM job_applications WHERE id = $1`, baru); after != before {
		t.Fatalf("kategori tidak boleh mengubah lamaran: %v -> %v", before, after)
	}
	mt := idOf(cand.do("POST", "/jobs/management-trainee-teknologi/apply", nil), "applicationId")
	if h := kategori(admin, mt); h["category"] != "HIJAU" {
		t.Fatalf("track lain harus HIJAU: %v", h)
	}

	// 7 bulan lalu dengan cooldown bawaan 6: Hijau. Cooldown diubah ke 12: Kuning dengan versi pengaturan 1.
	mundur(lama, 7)
	if h := kategori(hr, baru); h["category"] != "HIJAU" {
		t.Fatalf("lewat cooldown 6 bulan harus HIJAU: %v", h)
	}
	const key = "history.cooldown_months.OPERATOR"
	expect(t, admin.do("PUT", "/admin/settings/"+key, map[string]any{"value": 12, "expectedVersion": 0, "reason": "Kebijakan cooldown HR"}), 200, "cooldown 12")
	h = kategori(hr, baru)
	if r := alasan(h); h["category"] != "KUNING" || len(r) != 1 || r[0].(map[string]any)["cooldownMonths"] != 12.0 || r[0].(map[string]any)["settingVersion"] != 1.0 {
		t.Fatalf("cooldown 12 harus KUNING dengan versi 1: %v", h)
	}
	if n := e.count(`SELECT count(*) FROM system_setting_history WHERE key = $1`, key); n != 1 {
		t.Fatalf("riwayat pengaturan cooldown: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'settings.update' AND target_id = $1`, key); n != 1 {
		t.Fatalf("audit pengaturan cooldown: %d", n)
	}
	// Perubahan terjadwal besok belum berlaku: tetap 12 (versi 1).
	expect(t, admin.do("PUT", "/admin/settings/"+key, map[string]any{"value": 3, "expectedVersion": 1, "reason": "Rencana cooldown baru",
		"effectiveAt": time.Now().Add(24 * time.Hour).Format(time.RFC3339)}), 200, "cooldown terjadwal")
	if r := alasan(kategori(hr, baru)); len(r) != 1 || r[0].(map[string]any)["cooldownMonths"] != 12.0 {
		t.Fatalf("cooldown terjadwal tidak boleh berlaku sebelum waktunya: %v", r)
	}

	// Nilai cooldown tidak valid.
	for _, v := range []any{0, -1, 61, "abc"} {
		expectFieldErr(t, admin.do("PUT", "/admin/settings/"+key, map[string]any{"value": v, "expectedVersion": 2, "reason": "Uji nilai salah"}), "value", "cooldown tidak valid")
	}

	// Ditarik dan diterima tidak memicu Kuning.
	if _, err := e.pool.Exec(t.Context(), `UPDATE job_applications SET status = 'withdrawn' WHERE id = $1`, lama); err != nil {
		t.Fatal(err)
	}
	if h := kategori(hr, baru); h["category"] != "HIJAU" {
		t.Fatalf("ditarik tidak memicu Kuning: %v", h)
	}
	if _, err := e.pool.Exec(t.Context(), `UPDATE job_applications SET status = 'hired' WHERE id = $1`, lama); err != nil {
		t.Fatal(err)
	}
	if h := kategori(hr, baru); h["category"] != "HIJAU" {
		t.Fatalf("diterima tidak memicu Kuning: %v", h)
	}

	// Akses: examiner dan kandidat tidak dapat membuka detail lamaran staf.
	expect(t, e.client().mustLogin("penguji@arunika.example").do("GET", "/applications/"+baru, nil), 403, "examiner")
	expect(t, cand.do("GET", "/applications/"+baru, nil), 403, "kandidat")
}

func TestHistoryCategoryOutsideScope(t *testing.T) {
	e := newEnv(t)
	cand := e.registerVerified("histori.scope@contoh.test", "Kandidat Lintas Unit", "3201014507997507")
	// Ditolak di lowongan STAFF unit TI, lalu melamar lowongan STAFF unit OPS.
	ti := idOf(cand.do("POST", "/jobs/backend-engineer/apply", nil), "applicationId")
	hrTI := e.client().mustLogin("hr.ti@arunika.example")
	d := hrTI.do("GET", "/applications/"+ti, nil)
	expect(t, hrTI.do("POST", "/applications/"+ti+"/transitions", map[string]any{"kind": "reject", "reason": "Belum sesuai kebutuhan", "expectedVersion": d.Body["version"]}), 200, "tolak di TI")
	ops := idOf(cand.do("POST", "/jobs/supervisor-quality-control/apply", nil), "applicationId")

	rec := e.client().mustLogin("rekruter.ops@arunika.example")
	r := rec.do("GET", "/applications/"+ops, nil)
	expect(t, r, 200, "recruiter OPS")
	h := r.Body["historyCategory"].(map[string]any)
	reasons := h["reasons"].([]any)
	if h["category"] != "KUNING" || len(reasons) != 1 || r.Body["hiddenOtherApplications"] != 1.0 || len(r.Body["otherApplications"].([]any)) != 0 {
		t.Fatalf("kategori dihitung dari semua lamaran, detail TI tetap tersembunyi: %v / %v", h, r.Body["otherApplications"])
	}
	r0 := reasons[0].(map[string]any)
	if r0["visible"] != false || r0["track"] != "STAFF" || r0["rejectedAt"] == nil {
		t.Fatalf("alasan di luar scope: %v", r0)
	}
	for _, k := range []string{"applicationId", "jobTitle", "stage"} {
		if _, ok := r0[k]; ok {
			t.Fatalf("alasan di luar scope tidak boleh memuat %s: %v", k, r0)
		}
	}
	if strings.Contains(string(r.Raw), "Backend Engineer") {
		t.Fatalf("judul lowongan TI bocor ke recruiter OPS")
	}
}
