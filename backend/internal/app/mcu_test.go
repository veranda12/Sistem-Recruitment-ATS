package app

import (
	"context"
	"fmt"
	"testing"
	"time"

	"ats/db/sqlc"
	"ats/internal/platform"
	"ats/internal/recruitment"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Pekerjaan 2-5 (BRD tahap 4, 7, 8.5, UAT-22): klinik MCU, rujukan + surat untuk kandidat, hasil tanpa diagnosis,
// gerbang tahap MCU, akses terbatas dengan audit, anonimisasi data kesehatan.

// mcuApp: lamaran aktif pada lowongan track Staff (workflow track-staff) yang ditaruh di tahap interview_user.
func (e *env) mcuApp(t *testing.T, hr *client, slug, email, nik string) (*client, uuid.UUID) {
	t.Helper()
	reqID := requisitionDisetujui(t, e, "STAFF", 3)
	job := lowonganUji(hr, slug, map[string]any{"requisitionId": reqID, "workflowKey": "track-staff"})
	expect(t, job, 201, "lowongan track Staff")
	expect(t, hr.do("POST", "/staff/jobs/"+idOf(job, "id")+"/publish", map[string]any{"version": 1}), 200, "terbit")
	cand, app := e.applyAs(email, nik, slug)
	if _, err := e.pool.Exec(t.Context(), `UPDATE job_applications SET stage_key = 'interview_user' WHERE id = $1`, app); err != nil {
		t.Fatal(err)
	}
	return cand, app
}

func (e *env) moveTo(t *testing.T, c *client, app uuid.UUID, to string) resp {
	t.Helper()
	d := c.do("GET", "/applications/"+app.String(), nil)
	expect(t, d, 200, "detail lamaran")
	return c.do("POST", "/applications/"+app.String()+"/transitions", map[string]any{"kind": "manual", "to": to, "reason": "Uji MCU", "expectedVersion": d.Body["version"]})
}

func clinicID(t *testing.T, c *client) string {
	t.Helper()
	r := c.do("GET", "/mcu/clinics", nil)
	expect(t, r, 200, "daftar klinik")
	for _, it := range r.Body["items"].([]any) {
		if m := it.(map[string]any); m["name"] == "Klinik Sehat Arunika Karawang" {
			return fmt.Sprint(m["id"])
		}
	}
	t.Fatal("klinik seed tidak ditemukan")
	return ""
}

func TestMcuReferralResultAndGate(t *testing.T) {
	e := newEnv(t)
	hr := e.client().mustLogin("hr.ops@arunika.example")
	rec := e.client().mustLogin("rekruter.ops@arunika.example")
	cand, app := e.mcuApp(t, hr, "mcu-gerbang", "mcu.a@contoh.test", "3201014507990901")
	expect(t, e.moveTo(t, hr, app, "mcu"), 200, "ke tahap MCU")
	expectErrCode(t, e.moveTo(t, hr, app, "offering"), 409, "mcu_required", "tanpa hasil MCU")

	// Rujukan: validasi, klinik nonaktif ditolak, satu terjadwal per lamaran.
	cid := clinicID(t, hr)
	besok := time.Now().Add(26 * time.Hour).UTC()
	body := func(extra map[string]any) map[string]any {
		b := map[string]any{"clinicId": cid, "kind": "awal", "scheduledAt": besok.Format(time.RFC3339), "timezone": "Asia/Jakarta",
			"referralValidUntil": besok.AddDate(0, 0, 14).Format("2006-01-02")}
		for k, v := range extra {
			b[k] = v
		}
		return b
	}
	expectFieldErr(t, hr.do("POST", "/applications/"+app.String()+"/mcu", body(map[string]any{"scheduledAt": time.Now().Add(-2 * time.Hour).Format(time.RFC3339)})), "scheduledAt", "jadwal lampau")
	expectFieldErr(t, hr.do("POST", "/applications/"+app.String()+"/mcu", body(map[string]any{"referralValidUntil": besok.AddDate(0, 0, 120).Format("2006-01-02")})), "referralValidUntil", "masa berlaku > 90 hari")
	expect(t, rec.do("POST", "/applications/"+app.String()+"/mcu", body(nil)), 403, "recruiter tanpa mcu.manage")
	expect(t, e.client().mustLogin("hr.ti@arunika.example").do("POST", "/applications/"+app.String()+"/mcu", body(nil)), 404, "HR unit lain")
	r := hr.do("POST", "/applications/"+app.String()+"/mcu", body(nil))
	expect(t, r, 201, "buat rujukan")
	refID := idOf(r, "id")
	if r.Body["clinicName"] != "Klinik Sehat Arunika Karawang" || r.Body["instructions"] == "" {
		t.Fatalf("salinan klinik dan instruksi bawaan: %s", r.Raw)
	}
	expectErrCode(t, hr.do("POST", "/applications/"+app.String()+"/mcu", body(nil)), 409, "mcu_scheduled", "rujukan kedua")
	if n := e.count(`SELECT count(*) FROM outbox WHERE topic = 'mcu.scheduled' AND aggregate_id = $1`, refID); n != 1 {
		t.Fatalf("event rujukan: %d", n)
	}

	// Kandidat melihat surat rujukan tanpa hasil; detail staf tanpa data kesehatan.
	tl := cand.do("GET", fmt.Sprintf("/me/applications/%s/timeline", app), nil)
	m := tl.Body["mcu"].([]any)[0].(map[string]any)
	if m["clinicAddress"] == "" || m["fitStatus"] != nil || m["restrictionSummary"] != nil {
		t.Fatalf("surat rujukan kandidat: %s", tl.Raw)
	}
	sum := rec.do("GET", "/applications/"+app.String(), nil).Body["mcu"].(map[string]any)
	if sum["scheduled"] != float64(1) || sum["atStage"] != true || sum["canRead"] != false || sum["gateOk"] != false {
		t.Fatalf("ringkasan recruiter: %v", sum)
	}

	// Hasil: validasi tanpa diagnosis, versi basi, unfit tidak membuka gerbang dan tidak menolak otomatis.
	res := func(extra map[string]any) map[string]any {
		b := map[string]any{"fitStatus": "unfit", "examinedOn": time.Now().Format("2006-01-02"), "authorizedRef": "KSA/MCU/2026/001", "version": 1}
		for k, v := range extra {
			b[k] = v
		}
		return b
	}
	expectFieldErr(t, hr.do("POST", "/mcu/"+refID+"/result", res(map[string]any{"fitStatus": "fit_restricted"})), "restrictionSummary", "pembatasan wajib")
	expectFieldErr(t, hr.do("POST", "/mcu/"+refID+"/result", res(map[string]any{"fitStatus": "fit", "restrictionSummary": "Tidak boleh di ketinggian"})), "restrictionSummary", "fit tanpa pembatasan")
	expectFieldErr(t, hr.do("POST", "/mcu/"+refID+"/result", res(map[string]any{"examinedOn": time.Now().AddDate(0, 0, 3).Format("2006-01-02")})), "examinedOn", "tanggal periksa masa depan")
	expectFieldErr(t, hr.do("POST", "/mcu/"+refID+"/result", res(map[string]any{"authorizedRef": ""})), "authorizedRef", "nomor surat wajib")
	expect(t, rec.do("POST", "/mcu/"+refID+"/result", res(nil)), 403, "recruiter mencatat hasil")
	expectErrCode(t, hr.do("POST", "/mcu/"+refID+"/result", res(map[string]any{"version": 9})), 409, "stale_version", "versi basi")
	expect(t, hr.do("POST", "/mcu/"+refID+"/result", res(nil)), 200, "hasil unfit")
	if v := e.scalar(`SELECT status FROM job_applications WHERE id = $1`, app); v != "active" {
		t.Fatalf("unfit tidak menolak otomatis: %v", v)
	}
	expectErrCode(t, e.moveTo(t, hr, app, "offering"), 409, "mcu_required", "unfit tidak membuka gerbang")
	e.expectMcuFact(t, app, "unfit")
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'mcu.result_record' AND detail::text LIKE '%unfit%'`); n != 0 {
		t.Fatal("audit tidak memuat status kelayakan")
	}

	// MCU ulang: fit dengan pembatasan yang sudah kedaluwarsa tetap menahan; yang berlaku membuka gerbang.
	r2 := hr.do("POST", "/applications/"+app.String()+"/mcu", body(map[string]any{"kind": "ulang"}))
	expect(t, r2, 201, "rujukan ulang")
	ref2 := idOf(r2, "id")
	kemarin := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	expect(t, hr.do("POST", "/mcu/"+ref2+"/result", map[string]any{"fitStatus": "fit_restricted", "restrictionSummary": "Tidak bekerja di ketinggian",
		"examinedOn": time.Now().AddDate(0, 0, -10).Format("2006-01-02"), "resultValidUntil": kemarin, "authorizedRef": "KSA/MCU/2026/002", "version": 1}), 200, "hasil kedaluwarsa")
	expectErrCode(t, e.moveTo(t, hr, app, "offering"), 409, "mcu_required", "hasil kedaluwarsa")
	e.expectMcuFact(t, app, "unfit")
	if _, err := e.pool.Exec(t.Context(), `UPDATE mcu_referrals SET result_valid_until = current_date + 30 WHERE id = $1`, ref2); err != nil {
		t.Fatal(err)
	}
	if sum := rec.do("GET", "/applications/"+app.String(), nil).Body["mcu"].(map[string]any); sum["gateOk"] != true {
		t.Fatalf("gerbang terpenuhi: %v", sum)
	}
	// Fakta rule mcu.fit_status (pekerjaan 2-8) mengikuti gerbang: hasil terbaik yang berlaku.
	e.expectMcuFact(t, app, "fit_restricted")
	expect(t, e.moveTo(t, hr, app, "offering"), 200, "lanjut ke offering")
}

func (e *env) expectMcuFact(t *testing.T, app uuid.UUID, want string) {
	t.Helper()
	var got any
	if err := platform.WithTx(t.Context(), e.pool, func(tx pgx.Tx) error {
		f, err := recruitment.RuleFacts(t.Context(), sqlc.New(tx), app)
		got = f["mcu.fit_status"]
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("fakta mcu.fit_status = %v, mau %s", got, want)
	}
}

func TestMcuAccessAuditCancelAndPrivacy(t *testing.T) {
	e := newEnv(t)
	hr := e.client().mustLogin("hr.ops@arunika.example")
	rec := e.client().mustLogin("rekruter.ops@arunika.example")
	admin := e.client().mustLogin("admin@arunika.example")
	cand, app := e.mcuApp(t, hr, "mcu-akses", "mcu.b@contoh.test", "3201014507990902")
	expect(t, e.moveTo(t, hr, app, "mcu"), 200, "ke tahap MCU")

	// Klinik: CRUD, nama unik, nonaktif tidak dapat dipakai, recruiter tanpa izin.
	expect(t, rec.do("GET", "/mcu/clinics", nil), 403, "recruiter melihat klinik")
	expectFieldErr(t, hr.do("POST", "/mcu/clinics", map[string]any{"name": "Klinik Sehat Arunika Karawang", "address": "Jl. Lain 1", "city": "Karawang"}), "name", "nama ganda")
	cl := hr.do("POST", "/mcu/clinics", map[string]any{"name": "Klinik Uji Nonaktif", "address": "Jl. Uji No. 1", "city": "Bekasi"})
	expect(t, cl, 201, "klinik baru")
	expect(t, hr.do("PUT", "/mcu/clinics/"+idOf(cl, "id"), map[string]any{"name": "Klinik Uji Nonaktif", "address": "Jl. Uji No. 1", "city": "Bekasi",
		"active": false, "expectedVersion": 1}), 200, "nonaktifkan")
	expectErrCode(t, hr.do("PUT", "/mcu/clinics/"+idOf(cl, "id"), map[string]any{"name": "Klinik Uji", "address": "Jl. Uji No. 1", "city": "Bekasi",
		"expectedVersion": 1}), 409, "stale_version", "klinik versi basi")
	besok := time.Now().Add(30 * time.Hour).UTC()
	ref := func(clinic string) resp {
		return hr.do("POST", "/applications/"+app.String()+"/mcu", map[string]any{"clinicId": clinic, "kind": "awal", "scheduledAt": besok.Format(time.RFC3339),
			"timezone": "Asia/Jakarta", "referralValidUntil": besok.AddDate(0, 0, 7).Format("2006-01-02"), "instructions": "Puasa 8 jam."})
	}
	expectFieldErr(t, ref(idOf(cl, "id")), "clinicId", "klinik nonaktif")
	r := ref(clinicID(t, hr))
	expect(t, r, 201, "rujukan")
	refID := idOf(r, "id")
	if r.Body["instructions"] != "Puasa 8 jam." {
		t.Fatalf("instruksi khusus: %s", r.Raw)
	}

	// Batal: alasan wajib, kandidat diberi tahu, lalu jadwal ulang boleh.
	expectFieldErr(t, hr.do("POST", "/mcu/"+refID+"/cancel", map[string]any{"reason": "x", "version": 1}), "reason", "batal tanpa alasan")
	expect(t, hr.do("POST", "/mcu/"+refID+"/cancel", map[string]any{"reason": "Klinik tutup hari itu", "version": 1}), 200, "batal")
	if n := e.count(`SELECT count(*) FROM outbox WHERE topic = 'mcu.cancelled' AND aggregate_id = $1`, refID); n != 1 {
		t.Fatalf("event batal: %d", n)
	}
	expectErrCode(t, hr.do("POST", "/mcu/"+refID+"/result", map[string]any{"fitStatus": "fit", "examinedOn": time.Now().Format("2006-01-02"),
		"authorizedRef": "X/1/2", "version": 2}), 409, "invalid_status", "hasil untuk rujukan batal")
	r = ref(clinicID(t, hr))
	expect(t, r, 201, "jadwal ulang")
	expect(t, hr.do("POST", "/mcu/"+idOf(r, "id")+"/result", map[string]any{"fitStatus": "fit_restricted", "restrictionSummary": "Tidak mengangkat beban di atas 20 kg",
		"examinedOn": time.Now().Format("2006-01-02"), "authorizedRef": "KSA/MCU/2026/010", "version": 1}), 200, "hasil")

	// Rincian hasil: recruiter 403, unit lain 404, HR dan Super Admin melihat; setiap akses diaudit.
	expect(t, rec.do("GET", "/applications/"+app.String()+"/mcu", nil), 403, "recruiter membaca hasil")
	expect(t, e.client().mustLogin("hr.ti@arunika.example").do("GET", "/applications/"+app.String()+"/mcu", nil), 404, "HR unit lain")
	for range 2 {
		d := hr.do("GET", "/applications/"+app.String()+"/mcu", nil)
		expect(t, d, 200, "HR membaca hasil")
		if d.Body["items"].([]any)[0].(map[string]any)["restrictionSummary"] != "Tidak mengangkat beban di atas 20 kg" {
			t.Fatalf("rincian hasil: %s", d.Raw)
		}
	}
	expect(t, admin.do("GET", "/applications/"+app.String()+"/mcu", nil), 200, "Super Admin membaca hasil")
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'mcu.view' AND target_id = $1`, app.String()); n != 3 {
		t.Fatalf("audit akses MCU: %d", n)
	}
	// Kandidat tidak pernah menerima hasil; ekspor data kandidat memuatnya (hak akses subjek).
	if tl := cand.do("GET", fmt.Sprintf("/me/applications/%s/timeline", app), nil); len(tl.Body["mcu"].([]any)) != 1 {
		t.Fatalf("surat rujukan kandidat (batal tidak tampil): %s", tl.Raw)
	}

	// Anonimisasi: ringkasan pembatasan, nomor surat, dan instruksi dihapus; status dan jadwal tetap.
	// Penolakan dari tahap MCU tidak terkena gerbang (keputusan manusia beralasan).
	d := hr.do("GET", "/applications/"+app.String(), nil)
	expect(t, hr.do("POST", "/applications/"+app.String()+"/transitions", map[string]any{"kind": "reject", "reason": "Pembatasan tidak sesuai jabatan lini angkat",
		"expectedVersion": d.Body["version"]}), 200, "tolak dari tahap MCU")
	uid := e.userID("mcu.b@contoh.test")
	expect(t, admin.do("POST", "/admin/privacy/candidates/"+uid.String()+"/anonymize", map[string]any{"reason": "Permintaan penghapusan data uji",
		"confirmEmail": "mcu.b@contoh.test"}), 200, "anonimisasi")
	var leftover int64
	if err := e.pool.QueryRow(context.Background(), `SELECT count(*) FROM mcu_referrals WHERE application_id = $1
		AND (restriction_summary NOT IN ('', '[dihapus]') OR authorized_ref <> '' OR instructions <> '')`, app).Scan(&leftover); err != nil {
		t.Fatal(err)
	}
	if leftover != 0 {
		t.Fatalf("data kesehatan tersisa setelah anonimisasi: %d", leftover)
	}
}
