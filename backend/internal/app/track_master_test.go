package app

import (
	"slices"
	"testing"
)

// Pekerjaan 2-9: track sebagai master data (migrasi 0040). Track bawaan tetap ada dengan aturan MT sebagai atribut,
// admin dapat menambah track yang langsung dipakai PTK/lowongan/pengaturan/laporan, dan track nonaktif tidak dapat
// dipilih untuk data baru tanpa merusak data lama.

func trackBody(code, name string, extra map[string]any) map[string]any {
	b := map[string]any{"code": code, "name": name, "programLabel": name + " / Program", "description": "Track uji",
		"sortOrder": 40, "active": true}
	for k, v := range extra {
		b[k] = v
	}
	return b
}

func TestTrackMasterDefaults(t *testing.T) {
	e := newEnv(t)
	if v := e.scalar(`SELECT string_agg(code || ':' || coalesce(min_education, '-') || ':' || requires_track_workflow::text, ',' ORDER BY sort_order)
		FROM tracks WHERE org_id = $1`, e.orgID.String()); v != "OPERATOR:-:false,STAFF:-:false,MT_S1_D4:S1_D4:true" {
		t.Fatalf("track bawaan: %v", v)
	}
	r := e.client().do("GET", "/tracks", nil)
	expect(t, r, 200, "daftar track publik")
	var codes []string
	for _, it := range r.Body["items"].([]any) {
		m := it.(map[string]any)
		codes = append(codes, m["code"].(string))
		if _, ada := m["programLabel"]; ada {
			t.Fatalf("daftar publik tidak memuat atribut admin: %v", m)
		}
	}
	if !slices.Equal(codes, []string{"OPERATOR", "STAFF", "MT_S1_D4"}) {
		t.Fatalf("urutan track publik: %v", codes)
	}
	// Penjaga terakhir: FK menolak track yang tidak ada di master.
	if _, err := e.pool.Exec(t.Context(), `UPDATE job_openings SET track = 'TIDAK_ADA' WHERE slug = 'operator-produksi-karawang'`); err == nil {
		t.Fatal("FK harus menolak track di luar master")
	}
}

func TestTrackMasterAdminCRUD(t *testing.T) {
	e := newEnv(t)
	admin := e.client().mustLogin("admin@arunika.example")
	hr := e.client().mustLogin("hr.ops@arunika.example")

	expect(t, hr.do("POST", "/admin/tracks", trackBody("SUPERVISOR", "Supervisor", nil)), 403, "HR tanpa settings.manage")
	expectFieldErr(t, admin.do("POST", "/admin/tracks", trackBody("supervisor", "Supervisor", nil)), "code", "kode huruf kecil")
	expectFieldErr(t, admin.do("POST", "/admin/tracks", trackBody("SUPERVISOR", "S", nil)), "name", "nama terlalu pendek")
	expectFieldErr(t, admin.do("POST", "/admin/tracks", trackBody("SUPERVISOR", "Supervisor", map[string]any{"minEducation": "S9"})), "minEducation", "jenjang tak dikenal")
	expectFieldErr(t, admin.do("POST", "/admin/tracks", trackBody("SUPERVISOR", "Supervisor", map[string]any{"requiresTrackWorkflow": true})),
		"requiresTrackWorkflow", "wajib workflow ber-track padahal belum ada")
	expectErrCode(t, admin.do("POST", "/admin/tracks", trackBody("STAFF", "Staff kedua", nil)), 409, "track_exists", "kode sudah ada")

	r := admin.do("POST", "/admin/tracks", trackBody("SUPERVISOR", "Supervisor", map[string]any{"minEducation": "D3"}))
	expect(t, r, 201, "tambah track")
	if r.Body["version"] != float64(1) || r.Body["active"] != true {
		t.Fatalf("track baru: %s", r.Raw)
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'admin.track_create' AND target_id = 'SUPERVISOR'`); n != 1 {
		t.Fatalf("audit track_create: %d", n)
	}
	l := admin.do("GET", "/admin/tracks", nil)
	expect(t, l, 200, "daftar track admin")
	items := l.Body["items"].([]any)
	if last := items[len(items)-1].(map[string]any); last["code"] != "SUPERVISOR" || last["usage"] == nil {
		t.Fatalf("track baru di daftar admin (urut sortOrder, dengan pemakaian): %v", last)
	}

	// Ubah: versi basi 409, kode dari path tidak dapat diganti lewat body.
	upd := trackBody("LAIN", "Supervisor Produksi", map[string]any{"minEducation": "D3", "expectedVersion": 9})
	expectErrCode(t, admin.do("PUT", "/admin/tracks/SUPERVISOR", upd), 409, "stale_version", "versi basi")
	upd["expectedVersion"] = 1
	r = admin.do("PUT", "/admin/tracks/SUPERVISOR", upd)
	expect(t, r, 200, "ubah track")
	if r.Body["code"] != "SUPERVISOR" || r.Body["name"] != "Supervisor Produksi" || r.Body["version"] != float64(2) {
		t.Fatalf("hasil ubah: %s", r.Raw)
	}
	expect(t, admin.do("PUT", "/admin/tracks/TIDAK_ADA", upd), 404, "track tidak ada")
	if v := e.scalar(`SELECT detail->'before'->>'name' FROM audit_logs WHERE action = 'admin.track_update' AND target_id = 'SUPERVISOR'`); v != "Supervisor" {
		t.Fatalf("audit track_update memuat nilai sebelum: %v", v)
	}
}

func TestTrackMasterNewTrackUsable(t *testing.T) {
	e := newEnv(t)
	admin := e.client().mustLogin("admin@arunika.example")
	hr := e.client().mustLogin("hr.ops@arunika.example")
	expect(t, admin.do("POST", "/admin/tracks", trackBody("SUPERVISOR", "Supervisor", map[string]any{"minEducation": "D3"})), 201, "tambah track")

	// PTK dan lowongan memakai track baru; syarat pendidikan minimal dari master (D3).
	reqID := requisitionDisetujui(t, e, "SUPERVISOR", 2)
	expectFieldErr(t, lowonganUji(hr, "spv-sma", map[string]any{"requisitionId": reqID, "minEducation": "SMA_SMK"}), "minEducation", "pendidikan di bawah minimal track")
	expectFieldErr(t, lowonganUji(hr, "spv-tanpa", map[string]any{"requisitionId": reqID}), "minEducation", "tanpa syarat pendidikan")
	j := lowonganUji(hr, "spv-d3", map[string]any{"requisitionId": reqID, "minEducation": "D3"})
	expect(t, j, 201, "lowongan track baru")
	if j.Body["track"] != "SUPERVISOR" {
		t.Fatalf("track warisan PTK: %v", j.Body["track"])
	}
	jobID := idOf(j, "id")
	expect(t, e.client().do("GET", "/jobs?track=SUPERVISOR", nil), 200, "filter portal track baru")
	expect(t, hr.do("GET", "/reports/mpp?"+mppRange+"&track=SUPERVISOR", nil), 200, "filter MPP track baru")

	// Pengaturan per track muncul otomatis dan dapat diubah.
	s := admin.do("GET", "/admin/settings", nil)
	keys := []string{}
	for _, it := range s.Body["items"].([]any) {
		keys = append(keys, it.(map[string]any)["key"].(string))
	}
	for _, k := range []string{"history.cooldown_months.SUPERVISOR", "ai.enabled.psikotes.SUPERVISOR", "history.cooldown_months.OPERATOR"} {
		if !slices.Contains(keys, k) {
			t.Fatalf("pengaturan %s tidak ada di daftar", k)
		}
	}
	expect(t, admin.do("PUT", "/admin/settings/history.cooldown_months.SUPERVISOR", map[string]any{"value": 9, "expectedVersion": 0, "reason": "Kebijakan supervisor"}), 200, "atur cooldown track baru")
	expect(t, admin.do("PUT", "/admin/settings/history.cooldown_months.TIDAK_ADA", map[string]any{"value": 9, "expectedVersion": 0, "reason": "x"}), 404, "kunci track tak dikenal")

	// Editor workflow menawarkan track baru untuk field rule job.track.
	wfID := e.scalar(`SELECT id::text FROM workflows WHERE org_id = $1 AND key = 'standar'`, e.orgID.String()).(string)
	wf := admin.do("GET", "/workflows/"+wfID, nil)
	expect(t, wf, 200, "buka workflow")
	fields := wf.Body["catalog"].(map[string]any)["fields"].(map[string]any)
	vals, _ := fields["job.track"].(map[string]any)["values"].([]any)
	if !slices.Contains(vals, any("SUPERVISOR")) {
		t.Fatalf("pilihan job.track: %v", vals)
	}

	// Nonaktif: tidak dapat dipilih untuk data baru, draft tidak dapat terbit, data lama dan filter tetap berjalan.
	off := trackBody("SUPERVISOR", "Supervisor", map[string]any{"minEducation": "D3", "active": false, "expectedVersion": 1})
	expect(t, admin.do("PUT", "/admin/tracks/SUPERVISOR", off), 200, "nonaktifkan track")
	hm := e.client().mustLogin("hm.ops@arunika.example")
	expectFieldErr(t, hm.do("POST", "/requisitions", map[string]any{"unitCode": "OPS", "locationCode": "KRW", "title": "Permintaan nonaktif",
		"headcount": 1, "employmentType": "contract", "track": "SUPERVISOR", "jobDescription": "Mengawasi lini produksi sesuai SOP.",
		"qualifications": "Minimal D3.", "contractMonths": 12, "reasonCategory": "penambahan"}), "track", "PTK track nonaktif")
	expectFieldErr(t, lowonganUji(hr, "spv-baru", map[string]any{"requisitionId": reqID, "minEducation": "D3"}), "track", "lowongan track nonaktif")
	expectErrCode(t, hr.do("POST", "/staff/jobs/"+jobID+"/publish", map[string]any{"version": 1}), 409, "track_inactive", "terbit track nonaktif")
	expect(t, e.client().do("GET", "/jobs?track=SUPERVISOR", nil), 200, "filter track nonaktif tetap sah")
	if n := e.count(`SELECT count(*) FROM job_openings WHERE track = 'SUPERVISOR'`); n != 1 {
		t.Fatalf("lowongan lama track nonaktif tetap ada: %d", n)
	}
	pub := e.client().do("GET", "/tracks", nil)
	for _, it := range pub.Body["items"].([]any) {
		if m := it.(map[string]any); m["code"] == "SUPERVISOR" && m["active"] != false {
			t.Fatalf("track nonaktif di daftar publik: %v", m)
		}
	}
}

// Aturan MT kini dari atribut master: mematikan requires_track_workflow membuat MT boleh memakai workflow umum.
func TestTrackMasterMTRuleFromAttributes(t *testing.T) {
	e := newEnv(t)
	admin := e.client().mustLogin("admin@arunika.example")
	hr := e.client().mustLogin("hr.ops@arunika.example")
	expectFieldErr(t, lowonganUji(hr, "mt-standar-1", map[string]any{"track": "MT_S1_D4", "minEducation": "S1_D4"}), "workflowKey", "MT dengan workflow umum")
	mt := map[string]any{"name": "Management Trainee S1/D4", "programLabel": "Management Trainee S1/D4", "description": "",
		"minEducation": "S1_D4", "requiresTrackWorkflow": false, "sortOrder": 30, "active": true, "expectedVersion": 1}
	expect(t, admin.do("PUT", "/admin/tracks/MT_S1_D4", mt), 200, "matikan wajib workflow MT")
	expect(t, lowonganUji(hr, "mt-standar-2", map[string]any{"track": "MT_S1_D4", "minEducation": "S1_D4"}), 201, "MT dengan workflow umum sesudah diubah")
	// Menyalakan kembali boleh karena workflow ber-track MT sudah ada (seed).
	mt["requiresTrackWorkflow"], mt["expectedVersion"] = true, 2
	expect(t, admin.do("PUT", "/admin/tracks/MT_S1_D4", mt), 200, "nyalakan lagi wajib workflow MT")
	expectFieldErr(t, lowonganUji(hr, "mt-standar-3", map[string]any{"track": "MT_S1_D4", "minEducation": "S1_D4"}), "workflowKey", "MT dengan workflow umum lagi")
}
