package app

import "testing"

// Paket 1 lanjutan: workflow lowongan harus sesuai track (BRD 3.3, 8.3) dan lowongan hanya terbit dari PTK yang
// disetujui (BRD 3.1). Test lama tidak diubah; test ini memakai helper di track_test.go.

func expectErrCode(t *testing.T, r resp, status int, code, what string) {
	t.Helper()
	expect(t, r, status, what)
	if got := r.errCode(); got != code {
		t.Fatalf("%s: kode galat %q, harap %q: %s", what, got, code, r.Raw)
	}
}

func TestJobWorkflowMatchesTrack(t *testing.T) {
	e := newEnv(t)
	// Seed: template track terikat ke track-nya, workflow standar tetap umum (track NULL).
	for key, want := range map[string]string{"track-operator": "OPERATOR", "track-staff": "STAFF", "track-mt-s1-d4": "MT_S1_D4"} {
		if v := e.scalar(`SELECT track FROM workflows WHERE org_id = $1 AND key = $2`, e.orgID.String(), key); v != want {
			t.Fatalf("workflow %s: track %v, harap %s", key, v, want)
		}
	}
	if n := e.count(`SELECT count(*) FROM workflows WHERE org_id = $1 AND key = 'standar' AND track IS NULL`, e.orgID.String()); n != 1 {
		t.Fatalf("workflow standar harus umum (track NULL), dapat %d", n)
	}

	hr := e.client().mustLogin("hr.ops@arunika.example")
	ditolak := []struct{ slug, track, wf string }{
		{"wf-op-pakai-staff", "OPERATOR", "track-staff"},
		{"wf-op-pakai-mt", "OPERATOR", "track-mt-s1-d4"},
		{"wf-staff-pakai-op", "STAFF", "track-operator"},
		{"wf-mt-pakai-standar", "MT_S1_D4", "standar"},
		{"wf-mt-pakai-op", "MT_S1_D4", "track-operator"},
	}
	for _, c := range ditolak {
		expectFieldErr(t, lowonganUji(hr, c.slug, map[string]any{"track": c.track, "workflowKey": c.wf}), "workflowKey", c.slug)
	}
	// Track yang diwarisi dari requisition MT juga diperiksa: workflow standar ditolak setelah pewarisan.
	reqID := requisitionDisetujui(t, e, "MT_S1_D4", 3)
	expectFieldErr(t, lowonganUji(hr, "wf-mt-warisan-standar", map[string]any{"requisitionId": reqID}), "workflowKey", "MT warisan dengan workflow standar")
	if n := e.count(`SELECT count(*) FROM job_openings WHERE slug LIKE 'wf-%'`); n != 0 {
		t.Fatalf("lowongan yang ditolak tidak boleh tersimpan, ada %d", n)
	}

	diterima := []struct{ slug, track, wf string }{
		{"wf-op-pakai-op", "OPERATOR", "track-operator"},
		{"wf-op-pakai-standar", "OPERATOR", "standar"},
		{"wf-staff-pakai-staff", "STAFF", "track-staff"},
		{"wf-staff-pakai-standar", "STAFF", "standar"},
		{"wf-mt-pakai-mt", "MT_S1_D4", "track-mt-s1-d4"},
	}
	for _, c := range diterima {
		expect(t, lowonganUji(hr, c.slug, map[string]any{"track": c.track, "workflowKey": c.wf, "minEducation": "S1_D4"}), 201, c.slug)
		if v := e.scalar(`SELECT w.key || '/' || j.track FROM job_openings j JOIN workflows w ON w.id = j.workflow_id WHERE j.slug = $1`, c.slug); v != c.wf+"/"+c.track {
			t.Fatalf("%s: tersimpan %v", c.slug, v)
		}
	}
	expect(t, lowonganUji(hr, "wf-mt-warisan-mt", map[string]any{"requisitionId": reqID, "workflowKey": "track-mt-s1-d4", "minEducation": "S1_D4"}), 201, "MT warisan dengan workflow MT")
	if n := e.count(`SELECT count(*) FROM audit_logs a JOIN job_openings j ON j.id::text = a.target_id WHERE a.action = 'job.create' AND j.slug LIKE 'wf-%'`); n != 6 {
		t.Fatalf("audit job.create hanya untuk 6 lowongan yang dibuat, dapat %d", n)
	}
}

func TestPublishRequiresApprovedRequisition(t *testing.T) {
	e := newEnv(t)
	hr := e.client().mustLogin("hr.ops@arunika.example")
	published := func(id string) int64 {
		return e.count(`SELECT count(*) FROM audit_logs WHERE action = 'job.published' AND target_id = $1`, id)
	}

	// Draft tanpa PTK boleh dibuat, tetapi tidak dapat diterbitkan; data dan audit tidak berubah.
	tanpa := lowonganUji(hr, "terbit-tanpa-ptk", map[string]any{"track": "STAFF"})
	expect(t, tanpa, 201, "draft tanpa PTK")
	tanpaID := idOf(tanpa, "id")
	expectErrCode(t, hr.do("POST", "/staff/jobs/"+tanpaID+"/publish", map[string]any{"version": 1}), 409, "requisition_required", "terbit tanpa PTK")
	if v := e.scalar(`SELECT status || '/' || version FROM job_openings WHERE id = $1`, tanpaID); v != "draft/1" {
		t.Fatalf("lowongan tanpa PTK berubah: %v", v)
	}
	if n := published(tanpaID); n != 0 {
		t.Fatalf("audit job.published tidak boleh ada, dapat %d", n)
	}
	expect(t, e.client().do("GET", "/jobs/terbit-tanpa-ptk", nil), 404, "draft tanpa PTK tidak tampil di portal")

	// Dari PTK disetujui: versi basi tetap 409 stale_version, versi benar terbit, tampil di portal, tercatat audit.
	reqID := requisitionDisetujui(t, e, "STAFF", 3)
	dari := lowonganUji(hr, "terbit-dari-ptk", map[string]any{"requisitionId": reqID})
	expect(t, dari, 201, "draft dari PTK")
	dariID := idOf(dari, "id")
	expectErrCode(t, hr.do("POST", "/staff/jobs/"+dariID+"/publish", map[string]any{"version": 7}), 409, "stale_version", "terbit dengan versi basi")
	expect(t, hr.do("POST", "/staff/jobs/"+dariID+"/publish", map[string]any{"version": 1}), 200, "terbit dari PTK")
	expect(t, e.client().do("GET", "/jobs/terbit-dari-ptk", nil), 200, "tampil di portal")
	if n := published(dariID); n != 1 {
		t.Fatalf("audit job.published harus 1, dapat %d", n)
	}

	// Data lama (dibuat sebelum aturan workflow per track): workflow track lain ditolak saat terbit.
	lama := lowonganUji(hr, "terbit-data-lama", map[string]any{"requisitionId": reqID})
	expect(t, lama, 201, "draft data lama")
	lamaID := idOf(lama, "id")
	if _, err := e.pool.Exec(t.Context(), `UPDATE job_openings SET workflow_id = (SELECT id FROM workflows WHERE org_id = $2 AND key = 'track-operator') WHERE id = $1`,
		lamaID, e.orgID.String()); err != nil {
		t.Fatal(err)
	}
	expectErrCode(t, hr.do("POST", "/staff/jobs/"+lamaID+"/publish", map[string]any{"version": 1}), 409, "workflow_track_mismatch", "terbit dengan workflow track lain")
	if v := e.scalar(`SELECT status FROM job_openings WHERE id = $1`, lamaID); v != "draft" {
		t.Fatalf("lowongan data lama harus tetap draft: %v", v)
	}

	// Lowongan terbit dari seed (tanpa PTK) tetap dapat ditutup: aturan hanya berlaku saat terbit.
	seedID := e.scalar(`SELECT id::text FROM job_openings WHERE slug = 'operator-produksi-karawang'`).(string)
	ver := e.scalar(`SELECT version FROM job_openings WHERE id = $1`, seedID)
	expect(t, hr.do("POST", "/staff/jobs/"+seedID+"/close", map[string]any{"version": ver}), 200, "tutup lowongan lama tanpa PTK")

	// Tanpa izin terbit tetap 403 (perilaku lama tidak berubah).
	rekrut := e.client().mustLogin("rekruter.ops@arunika.example")
	expect(t, rekrut.do("POST", "/staff/jobs/"+tanpaID+"/publish", map[string]any{"version": 1}), 403, "recruiter tanpa jobs.publish")
}
