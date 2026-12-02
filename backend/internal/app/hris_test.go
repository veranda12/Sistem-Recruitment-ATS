package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// Pekerjaan 2-7 (BRD 7.7, K-10, UAT-14): batch migrasi HRIS dengan validasi semua-atau-tidak, persetujuan empat mata,
// berkas CSV dan API tarik bertoken, hasil per item atomik dan idempoten, employee ID unik, pembatalan beralasan,
// kunci data karyawan, anonimisasi.

// hiredApps: n lamaran track Staff di satu lowongan, masing-masing melewati offer + data karyawan + tugas wajib
// sampai berstatus hired. Klien HR dan Admin dipakai ulang agar tidak kena batas login.
func (e *env) hiredApps(t *testing.T, hr, admin *client, slug string, n int) ([]*client, []uuid.UUID, []string) {
	t.Helper()
	reqID := requisitionDisetujui(t, e, "STAFF", n)
	job := lowonganUji(hr, slug, map[string]any{"requisitionId": reqID, "workflowKey": "track-staff", "quota": n})
	expect(t, job, 201, "lowongan")
	expect(t, hr.do("POST", "/staff/jobs/"+idOf(job, "id")+"/publish", map[string]any{"version": 1}), 200, "terbit")
	var cands []*client
	var apps []uuid.UUID
	var niks []string
	for i := 0; i < n; i++ {
		email := fmt.Sprintf("hris.%d@contoh.test", i)
		nik := fmt.Sprintf("32010145079909%02d", 40+i)
		cand, app := e.applyAs(email, nik, slug)
		if _, err := e.pool.Exec(t.Context(), `UPDATE job_applications SET stage_key = 'offering' WHERE id = $1`, app); err != nil {
			t.Fatal(err)
		}
		e.setCandidateAddress(t, email)
		path := "/applications/" + app.String()
		r := hr.do("POST", path+"/offers", offerBody(12))
		expect(t, r, 201, "buat offer")
		offerID := idOf(r, "id")
		expect(t, admin.do("POST", "/offers/"+offerID+"/decision", map[string]any{"decision": "approve", "version": 1}), 200, "setujui offer")
		expect(t, cand.do("POST", "/me/offers/"+offerID+"/respond", map[string]any{"decision": "accept", "confirm": true, "version": 2}), 200, "terima offer")
		onb := map[string]any{"bankName": "Bank Contoh", "bankAccountHolder": "Pelamar Uji", "bankAccount": fmt.Sprintf("12345678901%d", i),
			"bpjsTk": "12345678901", "npwp": "12.345.678.9-012.345", "uniformSize": "L", "shoeSize": 42, "emergencyName": "Ibu Uji",
			"emergencyRelation": "Ibu", "emergencyPhone": "081234567890", "version": 0}
		expect(t, cand.do("PUT", "/me/applications/"+app.String()+"/onboarding", onb), 200, "data karyawan")
		expect(t, hr.do("POST", "/offers/"+offerID+"/signature", map[string]any{"signedOn": time.Now().Format("2006-01-02"),
			"signedRef": fmt.Sprintf("ARS/PKWT/%03d", i), "version": 3}), 200, "tanda tangan")
		g := hr.do("GET", path+"/onboarding", nil)
		for _, it := range g.Body["tasks"].([]any) {
			if m := it.(map[string]any); m["required"] == true {
				expect(t, hr.do("POST", fmt.Sprintf("/onboarding/tasks/%v", m["id"]), map[string]any{"done": true, "version": m["version"]}), 200, "tugas")
			}
		}
		expect(t, e.moveTo(t, hr, app, "diterima"), 200, "diterima")
		cands, apps, niks = append(cands, cand), append(apps, app), append(niks, nik)
	}
	return cands, apps, niks
}

// withoutStrictLimits mengganti server uji dengan STRICT_SENSITIVE_LIMITS=false (setara instalasi ber-Redis untuk
// endpoint data pribadi). Cookie klien tetap berlaku karena sesi disimpan di PostgreSQL.
func (e *env) withoutStrictLimits(t *testing.T) {
	cfg := e.cfg
	cfg.StrictSensitiveLimits = false
	srv := httptest.NewServer(NewRouter(Deps{Cfg: cfg, Pool: e.pool, OrgID: e.orgID, Limiter: e.limiter}))
	t.Cleanup(srv.Close)
	e.srv = srv
}

// integ: panggilan server-ke-server HRIS (tanpa cookie, tanpa Origin).
func (e *env) integ(method, path, token string, body any) resp {
	e.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, e.srv.URL+"/api/v1/integrations/hris"+path, rd)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := resp{Status: res.StatusCode, Raw: raw, Header: res.Header}
	_ = json.Unmarshal(raw, &out.Body)
	return out
}

func readyIDs(t *testing.T, c *client) map[string]map[string]any {
	t.Helper()
	r := c.do("GET", "/hris/ready", nil)
	expect(t, r, 200, "daftar siap migrasi")
	out := map[string]map[string]any{}
	for _, it := range r.Body["items"].([]any) {
		m := it.(map[string]any)
		out[m["applicationId"].(string)] = m
	}
	return out
}

func TestHRISMigrationFlow(t *testing.T) {
	e := newEnv(t)
	hr := e.client().mustLogin("hr.ops@arunika.example")
	admin := e.client().mustLogin("admin@arunika.example")
	rec := e.client().mustLogin("rekruter.ops@arunika.example")
	cands, apps, niks := e.hiredApps(t, hr, admin, "hris-alur", 3)
	a1, a2, a3 := apps[0], apps[1], apps[2]

	// Daftar siap: hanya pemegang hris.manage; NIK tersamar; tanpa kekurangan data.
	expect(t, rec.do("GET", "/hris/ready", nil), 403, "recruiter")
	ready := readyIDs(t, hr)
	for i, a := range apps {
		m, ok := ready[a.String()]
		if !ok || len(m["problems"].([]any)) != 0 || m["nikMasked"] != "************"+niks[i][12:] {
			t.Fatalf("lamaran %d tidak siap: %v", i, m)
		}
	}
	if r := hr.do("GET", "/hris/ready", nil); strings.Contains(string(r.Raw), niks[0]) {
		t.Fatal("daftar siap memuat NIK lengkap")
	}

	// Mapping: settings.manage; versi + riwayat; kolom wajib tambahan membuat semua lamaran tidak siap.
	m := admin.do("GET", "/hris/mapping", nil)
	expect(t, m, 200, "mapping bawaan")
	if m.Body["isDefault"] != true || m.Body["version"] != float64(0) {
		t.Fatalf("mapping bawaan: %s", m.Raw)
	}
	cols := m.Body["items"].([]any)
	for _, c := range cols {
		col := c.(map[string]any)
		switch col["field"] {
		case "nik":
			col["column"] = "NO_KTP"
		case "bpjs_kes":
			col["required"] = true
		}
	}
	expect(t, hr.do("PUT", "/hris/mapping", map[string]any{"items": cols, "expectedVersion": 0, "reason": "Format HRIS"}), 403, "HR mengubah mapping")
	bad := []any{map[string]any{"field": "nik", "column": "NIK"}, map[string]any{"field": "nik", "column": "KTP"}}
	r := admin.do("PUT", "/hris/mapping", map[string]any{"items": bad, "expectedVersion": 0, "reason": "Format HRIS"})
	expectFieldErr(t, r, "items", "tanpa ref")
	expectFieldErr(t, r, "items.1.field", "field ganda")
	expect(t, admin.do("PUT", "/hris/mapping", map[string]any{"items": cols, "expectedVersion": 0, "reason": "Format HRIS PT"}), 200, "simpan mapping")
	expectErrCode(t, admin.do("PUT", "/hris/mapping", map[string]any{"items": cols, "expectedVersion": 0, "reason": "Format HRIS PT"}), 409, "stale_version", "versi basi")
	if p := readyIDs(t, hr)[a1.String()]["problems"].([]any); len(p) != 1 || !strings.Contains(p[0].(string), "BPJS Kesehatan") {
		t.Fatalf("kekurangan data menurut mapping: %v", p)
	}
	r = hr.do("POST", "/hris/batches", map[string]any{"applicationIds": []uuid.UUID{a1, a2}})
	expectErrCode(t, r, 422, "hris_validation_failed", "validasi semua-atau-tidak")
	if n := e.count(`SELECT count(*) FROM hris_batches`); n != 0 {
		t.Fatalf("batch tidak boleh dibuat bila ada yang gagal: %d", n)
	}
	for _, c := range cols {
		if col := c.(map[string]any); col["field"] == "bpjs_kes" {
			col["required"] = false
		}
	}
	expect(t, admin.do("PUT", "/hris/mapping", map[string]any{"items": cols, "expectedVersion": 1, "reason": "BPJS Kesehatan opsional"}), 200, "mapping v2")
	if n := e.count(`SELECT count(*) FROM system_setting_history WHERE key = 'hris.mapping'`); n != 2 {
		t.Fatalf("riwayat mapping: %d", n)
	}

	// Batch: nomor berurutan, item antre, lamaran yang sama tidak boleh di dua batch aktif.
	expectFieldErr(t, hr.do("POST", "/hris/batches", map[string]any{"applicationIds": []uuid.UUID{}}), "applicationIds", "batch kosong")
	r = hr.do("POST", "/hris/batches", map[string]any{"applicationIds": []uuid.UUID{a2, a1}, "note": "Gelombang Desember"})
	expect(t, r, 201, "buat batch")
	b1 := idOf(r, "id")
	if !regexp.MustCompile(`^HRIS/\d{4}/0001$`).MatchString(idOf(r, "number")) || r.Body["status"] != "pending_approval" {
		t.Fatalf("batch: %s", r.Raw)
	}
	expectErrCode(t, hr.do("POST", "/hris/batches", map[string]any{"applicationIds": []uuid.UUID{a2, a3}}), 422, "hris_validation_failed", "lamaran sudah di batch aktif")
	if _, ok := readyIDs(t, hr)[a1.String()]; ok {
		t.Fatal("lamaran di batch aktif masih tampil siap")
	}

	// Empat mata: HR Admin tanpa hris.approve 403; pembuat tidak boleh menyetujui; versi basi 409.
	expect(t, hr.do("POST", "/hris/batches/"+b1+"/decision", map[string]any{"decision": "approve", "version": 1}), 403, "HR menyetujui")
	expectErrCode(t, admin.do("POST", "/hris/batches/"+b1+"/decision", map[string]any{"decision": "approve", "version": 9}), 409, "stale_version", "versi basi")
	expect(t, admin.do("POST", "/hris/batches/"+b1+"/decision", map[string]any{"decision": "approve", "version": 1}), 200, "setujui batch")
	r = admin.do("POST", "/hris/batches", map[string]any{"applicationIds": []uuid.UUID{a3}})
	expect(t, r, 201, "batch kedua oleh Admin")
	b2 := idOf(r, "id")
	expectErrCode(t, admin.do("POST", "/hris/batches/"+b2+"/decision", map[string]any{"decision": "approve", "version": 1}), 409, "same_approver", "pembuat menyetujui")

	// Data karyawan tidak dapat diubah kandidat setelah hired (aturan 2-6), jadi isi berkas tetap sama dengan yang divalidasi.
	onb := map[string]any{"bankName": "Bank Lain", "bankAccountHolder": "Pelamar Uji", "bankAccount": "", "uniformSize": "M", "shoeSize": 41,
		"emergencyName": "Ibu Uji", "emergencyRelation": "Ibu", "emergencyPhone": "081234567890", "version": 1}
	expectErrCode(t, cands[2].do("PUT", "/me/applications/"+a3.String()+"/onboarding", onb), 409, "application_inactive", "data terkunci")

	// Scope: HR unit lain 404; recruiter tanpa izin 403/404.
	hrTI := e.client().mustLogin("hr.ti@arunika.example")
	expect(t, hrTI.do("GET", "/hris/batches/"+b1, nil), 404, "HR unit lain")
	expect(t, rec.do("GET", "/hris/batches", nil), 403, "recruiter")
	d := hr.do("GET", "/hris/batches/"+b1, nil)
	expect(t, d, 200, "detail batch")
	if d.Body["canApprove"] != false || d.Body["canDownload"] != true || d.Body["status"] != "approved" || strings.Contains(string(d.Raw), niks[0]) {
		t.Fatalf("detail batch: %s", d.Raw)
	}

	// Berkas CSV: tanpa Redis + STRICT_SENSITIVE_LIMITS = 503 (sama dengan ekspor data pribadi).
	expect(t, hr.do("GET", "/hris/batches/"+b1+"/csv", nil), 503, "unduh tanpa limiter global")
	e.withoutStrictLimits(t)
	expectErrCode(t, hr.do("GET", "/hris/batches/"+b2+"/csv", nil), 409, "batch_not_approved", "unduh sebelum disetujui")
	code, body := hr.get("/api/v1/hris/batches/" + b1 + "/csv")
	if code != 200 || !bytes.HasPrefix(body, []byte("\xef\xbb\xbf")) || !bytes.Contains(body, []byte("\r\n")) {
		t.Fatalf("berkas CSV: %d %q", code, body[:min(len(body), 80)])
	}
	text := string(body)
	if !strings.Contains(strings.SplitN(text, "\r\n", 2)[0], "NO_KTP") || !strings.Contains(text, niks[0]) || !strings.Contains(text, niks[1]) ||
		strings.Contains(text, niks[2]) || strings.Count(text, "\r\n") != 3 || !strings.Contains(text, "123456789010") {
		t.Fatalf("isi CSV tidak sesuai mapping batch")
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'hris.csv_download' AND target_id = $1`, b1); n != 1 {
		t.Fatalf("audit unduh: %d", n)
	}
	items := d.Body["items"].([]any)
	ref := map[uuid.UUID]string{}
	for _, it := range items {
		m := it.(map[string]any)
		ref[uuid.MustParse(m["applicationId"].(string))] = m["id"].(string)
	}

	// Token integrasi: credentials.manage; ditampilkan sekali; hanya hash yang disimpan.
	expect(t, hr.do("POST", "/hris/clients", map[string]any{"name": "HRIS Uji"}), 403, "HR membuat token")
	cl := admin.do("POST", "/hris/clients", map[string]any{"name": "HRIS Uji"})
	expect(t, cl, 201, "buat token")
	token := cl.Body["token"].(string)
	if !strings.HasPrefix(token, "atsh_") || cl.Header.Get("Cache-Control") != "private, no-store" {
		t.Fatal("token integrasi tidak sesuai format")
	}
	if l := admin.do("GET", "/hris/clients", nil); strings.Contains(string(l.Raw), token) || strings.Contains(string(l.Raw), "tokenHash") {
		t.Fatal("daftar klien memuat token")
	}
	if n := e.count(`SELECT count(*) FROM integration_clients WHERE position(convert_to($1, 'UTF8') in token_hash) > 0`, token); n != 0 {
		t.Fatal("token tersimpan mentah")
	}

	// API tarik: token salah 401; item antre dari batch disetujui saja (batch kedua masih menunggu).
	expectErrCode(t, e.integ("GET", "/items", "atsh_salah", nil), 401, "integration_unauthorized", "token salah")
	expectErrCode(t, e.integ("GET", "/items", "", nil), 401, "integration_unauthorized", "tanpa token")
	pull := e.integ("GET", "/items", token, nil)
	expect(t, pull, 200, "tarik item")
	pitems := pull.Body["items"].([]any)
	if len(pitems) != 2 {
		t.Fatalf("item tertarik: %s", pull.Raw)
	}
	for _, it := range pitems {
		m := it.(map[string]any)
		rcd := m["record"].(map[string]any)
		if rcd["ref"] != m["ref"] || rcd["NO_KTP"] == nil || rcd["batch_number"] != m["batchNumber"] {
			t.Fatalf("record API: %v", m)
		}
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'hris.pull' AND actor_kind = 'system'`); n != 1 {
		t.Fatalf("audit tarik: %d", n)
	}

	// Hasil lewat API: berhasil, idempoten, tidak bisa diganti; gagal wajib pesan.
	r1 := e.integ("POST", "/items/"+ref[a1]+"/result", token, map[string]any{"status": "berhasil", "employeeId": "EMP-0001"})
	expect(t, r1, 200, "hasil berhasil")
	if r1.Body["outcome"] != "migrated" {
		t.Fatalf("hasil: %s", r1.Raw)
	}
	if r := e.integ("POST", "/items/"+ref[a1]+"/result", token, map[string]any{"status": "migrated", "employeeId": "EMP-0001"}); r.Status != 200 || r.Body["outcome"] != "unchanged" {
		t.Fatalf("hasil ulang: %d %s", r.Status, r.Raw)
	}
	expectErrCode(t, e.integ("POST", "/items/"+ref[a1]+"/result", token, map[string]any{"status": "migrated", "employeeId": "EMP-0009"}), 409, "already_migrated", "ganti employee ID")
	expectFieldErr(t, e.integ("POST", "/items/"+ref[a2]+"/result", token, map[string]any{"status": "gagal"}), "message", "gagal tanpa pesan")
	expectFieldErr(t, e.integ("POST", "/items/"+ref[a2]+"/result", token, map[string]any{"status": "berhasil", "employeeId": "EMP 1"}), "employeeId", "employee ID tidak sah")
	expect(t, e.integ("POST", "/items/"+uuid.NewString()+"/result", token, map[string]any{"status": "gagal", "message": "Tidak ada"}), 404, "referensi asing")
	expect(t, e.integ("POST", "/items/"+ref[a2]+"/result", token, map[string]any{"status": "gagal", "message": "Kode unit tidak dikenal"}), 200, "hasil gagal")

	// Impor CSV hasil: pratinjau tidak menyimpan; employee ID ganda dan referensi asing ditolak per baris.
	csvDup := "ref;status;employee_id;pesan\r\n" + ref[a2] + ";berhasil;emp-0001;\r\n" + uuid.NewString() + ";berhasil;EMP-0003;\r\n"
	pv := hr.do("POST", "/hris/batches/"+b1+"/results/import", map[string]any{"csv": csvDup, "commit": false})
	expect(t, pv, 200, "pratinjau impor")
	if pv.Body["errors"] != float64(2) || pv.Body["migrated"] != float64(0) {
		t.Fatalf("pratinjau: %s", pv.Raw)
	}
	csvOK := "ref,status,employee_id\r\n" + ref[a2] + ",berhasil,EMP-0002\r\n" + ref[a1] + ",berhasil,EMP-0001\r\n"
	pv = hr.do("POST", "/hris/batches/"+b1+"/results/import", map[string]any{"csv": csvOK, "commit": false})
	if pv.Body["migrated"] != float64(1) || pv.Body["unchanged"] != float64(1) {
		t.Fatalf("pratinjau sah: %s", pv.Raw)
	}
	if n := e.count(`SELECT count(*) FROM hris_items WHERE id = $1 AND status = 'failed'`, ref[a2]); n != 1 {
		t.Fatal("pratinjau menyimpan hasil")
	}
	expect(t, hr.do("POST", "/hris/batches/"+b1+"/results/import", map[string]any{"csv": csvOK, "commit": true}), 200, "terapkan impor")
	if n := e.count(`SELECT count(*) FROM hris_batches WHERE id = $1 AND status = 'closed' AND closed_at IS NOT NULL`, b1); n != 1 {
		t.Fatal("batch selesai harus tertutup")
	}
	if s := hr.do("GET", "/applications/"+a2.String(), nil).Body["hris"].(map[string]any); s["status"] != "migrated" || s["employeeId"] != "EMP-0002" {
		t.Fatalf("ringkasan HRIS di detail lamaran: %v", s)
	}

	// Token dicabut berlaku seketika.
	expect(t, admin.do("POST", "/hris/clients/"+idOf(cl, "id")+"/revoke", nil), 204, "cabut token")
	expect(t, e.integ("GET", "/items", token, nil), 401, "token dicabut")

	// Pembatalan migrasi tercatat: hris.approve + alasan; lamaran siap dimigrasi ulang, employee ID dapat dipakai lagi.
	expect(t, hr.do("POST", "/hris/items/"+ref[a1]+"/cancel", map[string]any{"reason": "Karyawan dihapus di HRIS", "version": 2}), 403, "HR membatalkan")
	expectFieldErr(t, admin.do("POST", "/hris/items/"+ref[a1]+"/cancel", map[string]any{"reason": "salah", "version": 2}), "reason", "alasan pendek")
	expect(t, admin.do("POST", "/hris/items/"+ref[a1]+"/cancel", map[string]any{"reason": "Karyawan dihapus di HRIS karena salah unit", "version": 2}), 200, "batalkan")
	if _, ok := readyIDs(t, hr)[a1.String()]; !ok {
		t.Fatal("lamaran batal harus siap dimigrasi ulang")
	}
	for _, action := range []string{"hris.batch_create", "hris.batch_decide", "hris.result", "hris.import", "hris.item_cancel", "integration.client_create", "integration.client_revoke"} {
		if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = $1`, action); n == 0 {
			t.Fatalf("audit %s tidak ada", action)
		}
	}

	// Anonimisasi: item antre batal; isi pesan galat dihapus; employee ID yang sudah pindah tetap.
	uid := e.userID("hris.2@contoh.test")
	expect(t, admin.do("POST", "/admin/privacy/candidates/"+uid.String()+"/anonymize", map[string]any{"reason": "Permintaan penghapusan data uji",
		"confirmEmail": "hris.2@contoh.test"}), 200, "anonimisasi")
	if n := e.count(`SELECT count(*) FROM hris_items WHERE application_id = $1 AND status = 'cancelled'`, a3); n != 1 {
		t.Fatal("item antre kandidat anonim harus batal")
	}
}

func TestHRISFailedThenRetryAndManual(t *testing.T) {
	e := newEnv(t)
	hr := e.client().mustLogin("hr.ops@arunika.example")
	admin := e.client().mustLogin("admin@arunika.example")
	_, apps, _ := e.hiredApps(t, hr, admin, "hris-ulang", 2)
	r := hr.do("POST", "/hris/batches", map[string]any{"applicationIds": apps})
	expect(t, r, 201, "batch")
	b := idOf(r, "id")
	expectFieldErr(t, admin.do("POST", "/hris/batches/"+b+"/decision", map[string]any{"decision": "reject", "note": "x", "version": 1}), "note", "alasan tolak")
	expect(t, admin.do("POST", "/hris/batches/"+b+"/decision", map[string]any{"decision": "reject", "note": "Mapping belum disepakati", "version": 1}), 200, "tolak")
	if n := e.count(`SELECT count(*) FROM hris_items WHERE batch_id = $1 AND status = 'cancelled'`, b); n != 2 {
		t.Fatalf("item batch ditolak harus batal: %d", n)
	}
	r = hr.do("POST", "/hris/batches", map[string]any{"applicationIds": apps})
	expect(t, r, 201, "batch ulang")
	b = idOf(r, "id")
	expect(t, admin.do("POST", "/hris/batches/"+b+"/decision", map[string]any{"decision": "approve", "version": 1}), 200, "setujui")
	d := hr.do("GET", "/hris/batches/"+b, nil)
	it := d.Body["items"].([]any)
	i0, i1 := it[0].(map[string]any)["id"].(string), it[1].(map[string]any)["id"].(string)

	// Manual: gagal lalu berhasil (HRIS mencoba ulang dengan ref yang sama); employee ID ganda ditolak.
	expect(t, hr.do("POST", "/hris/items/"+i0+"/result", map[string]any{"status": "gagal", "message": "NPWP ditolak HRIS"}), 200, "gagal")
	expect(t, hr.do("POST", "/hris/items/"+i0+"/result", map[string]any{"status": "berhasil", "employeeId": "K-100"}), 200, "berhasil sesudah gagal")
	expectErrCode(t, hr.do("POST", "/hris/items/"+i1+"/result", map[string]any{"status": "berhasil", "employeeId": "K-100"}), 409, "duplicate_employee_id", "employee ID ganda")
	expect(t, hr.do("POST", "/hris/items/"+i1+"/result", map[string]any{"status": "berhasil", "employeeId": "K-101"}), 200, "berhasil")
	if n := e.count(`SELECT count(*) FROM hris_items WHERE batch_id = $1 AND status = 'migrated' AND result_source = 'manual'`, b); n != 2 {
		t.Fatalf("hasil manual: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM hris_batches WHERE number LIKE 'HRIS/%/0002' AND status = 'closed'`); n != 1 {
		t.Fatal("batch kedua bernomor 0002 dan tertutup")
	}
}
