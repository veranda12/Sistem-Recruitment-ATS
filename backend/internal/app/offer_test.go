package app

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// Pekerjaan 2-6 (BRD 2.4, 3.5, 7.8/K-07, 8.5, UAT-07): template kontrak berversi, offer dengan persetujuan empat mata,
// konfirmasi elektronik kandidat, pencatatan tanda tangan basah, data karyawan terenkripsi, checklist onboarding,
// gerbang tahap offering, akses terbatas, anonimisasi.

// offerApp: lamaran aktif track Staff yang ditaruh di tahap offering.
func (e *env) offerApp(t *testing.T, hr *client, slug, email, nik string) (*client, uuid.UUID) {
	t.Helper()
	cand, app := e.mcuApp(t, hr, slug, email, nik)
	if _, err := e.pool.Exec(t.Context(), `UPDATE job_applications SET stage_key = 'offering' WHERE id = $1`, app); err != nil {
		t.Fatal(err)
	}
	return cand, app
}

func (e *env) setCandidateAddress(t *testing.T, email string) {
	t.Helper()
	if _, err := e.pool.Exec(t.Context(), `UPDATE candidate_profiles SET address = 'Jl. Uji Coba No. 7', city = 'Karawang'
		WHERE user_id = (SELECT id FROM users WHERE email = $1)`, email); err != nil {
		t.Fatal(err)
	}
}

func offerBody(months any) map[string]any {
	join := time.Now().AddDate(0, 1, 0).Format("2006-01-02")
	respond := time.Now().AddDate(0, 0, 7).Format("2006-01-02")
	ctype := "pkwt"
	if months == nil {
		ctype = "pkwtt"
	}
	return map[string]any{"contractType": ctype, "contractMonths": months, "joinDate": join, "respondBy": respond,
		"terms": "Gaji pokok grade 3A Rp 7.250.000; tunjangan transport; BPJS."}
}

func offerOf(t *testing.T, c *client, app uuid.UUID) map[string]any {
	t.Helper()
	r := c.do("GET", "/applications/"+app.String()+"/offers", nil)
	expect(t, r, 200, "daftar offer")
	items := r.Body["items"].([]any)
	if len(items) == 0 {
		t.Fatal("offer tidak ada")
	}
	return items[0].(map[string]any)
}

func TestOfferFlowOnboardingAndGate(t *testing.T) {
	e := newEnv(t)
	hr := e.client().mustLogin("hr.ops@arunika.example")
	rec := e.client().mustLogin("rekruter.ops@arunika.example")
	admin := e.client().mustLogin("admin@arunika.example")
	const nik = "3201014507990911"
	cand, app := e.offerApp(t, hr, "offer-alur", "offer.a@contoh.test", nik)
	path := "/applications/" + app.String()
	expectErrCode(t, e.moveTo(t, hr, app, "diterima"), 409, "offer_required", "diterima tanpa offer")

	// Akses: recruiter hanya melihat ringkasan status; HR unit lain 404.
	expect(t, rec.do("GET", path+"/offers", nil), 403, "recruiter membaca offer")
	expect(t, rec.do("POST", path+"/offers", offerBody(12)), 403, "recruiter membuat offer")
	expect(t, e.client().mustLogin("hr.ti@arunika.example").do("GET", path+"/offers", nil), 404, "HR unit lain")
	sum := rec.do("GET", path, nil).Body["offer"].(map[string]any)
	if sum["atStage"] != true || sum["gateOk"] != false || sum["canManage"] != false {
		t.Fatalf("ringkasan offer recruiter: %v", sum)
	}
	if _, ok := sum["terms"]; ok {
		t.Fatal("ringkasan tidak boleh memuat ketentuan")
	}

	// Buat: alamat kandidat wajib untuk PKWT, validasi, satu offer berjalan, nomor berurutan.
	expectErrCode(t, hr.do("POST", path+"/offers", offerBody(12)), 409, "profile_incomplete", "alamat kosong")
	e.setCandidateAddress(t, "offer.a@contoh.test")
	bad := offerBody(12)
	bad["contractType"] = ""
	expectFieldErr(t, hr.do("POST", path+"/offers", bad), "contractType", "jenis kosong tidak sah")
	bad = offerBody(12)
	bad["respondBy"] = time.Now().AddDate(0, 2, 0).Format("2006-01-02")
	expectFieldErr(t, hr.do("POST", path+"/offers", bad), "respondBy", "batas jawaban sesudah bergabung")
	r := hr.do("POST", path+"/offers", offerBody(12))
	expect(t, r, 201, "buat offer")
	offerID := idOf(r, "id")
	if !regexp.MustCompile(`^OL/\d{4}/0001$`).MatchString(idOf(r, "number")) {
		t.Fatalf("nomor offer: %s", r.Raw)
	}
	expectErrCode(t, hr.do("POST", path+"/offers", offerBody(12)), 409, "offer_open", "offer kedua")
	if n := e.count(`SELECT count(*) FROM offers WHERE id = $1 AND contract_body LIKE '%{{nik}}%' AND contract_body NOT LIKE '%`+nik+`%'`, offerID); n != 1 {
		t.Fatal("dokumen beku tidak boleh menyimpan NIK")
	}
	// Staf melihat NIK tersamar; kandidat belum melihat offer yang belum disetujui.
	o := offerOf(t, hr, app)
	if body := o["contractBody"].(string); strings.Contains(body, nik) || !strings.Contains(body, "************0911") {
		t.Fatalf("NIK staf harus tersamar: %s", body)
	}
	if tl := cand.do("GET", "/me/applications/"+app.String()+"/timeline", nil); len(tl.Body["offers"].([]any)) != 0 {
		t.Fatalf("offer menunggu persetujuan terlihat kandidat: %s", tl.Raw)
	}

	// Persetujuan: HR Admin tanpa offers.approve 403, Super Admin menyetujui; email terbit tanpa gaji.
	expect(t, hr.do("POST", "/offers/"+offerID+"/decision", map[string]any{"decision": "approve", "version": 1}), 403, "HR menyetujui")
	q := admin.do("GET", "/approvals/queue", nil)
	found := false
	for _, it := range q.Body["items"].([]any) {
		if m := it.(map[string]any); m["kind"] == "offer" && m["id"] == offerID {
			found = true
		}
	}
	if !found {
		t.Fatalf("offer tidak ada di antrean persetujuan: %s", q.Raw)
	}
	expect(t, admin.do("POST", "/offers/"+offerID+"/decision", map[string]any{"decision": "approve", "version": 1}), 200, "setujui")
	if n := e.count(`SELECT count(*) FROM outbox WHERE topic = 'offer.issued' AND aggregate_id = $1`, offerID); n != 1 {
		t.Fatalf("event offer terbit: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM outbox WHERE topic = 'offer.issued' AND aggregate_id = $1 AND payload::text LIKE '%7.250.000%'`, offerID); n != 0 {
		t.Fatal("payload email memuat gaji")
	}

	// Kandidat: dokumen dengan NIK lengkap miliknya; terima wajib centang; Idempotency-Key mengembalikan respons sama.
	tl := cand.do("GET", "/me/applications/"+app.String()+"/timeline", nil)
	co := tl.Body["offers"].([]any)[0].(map[string]any)
	if !strings.Contains(co["contractBody"].(string), nik) || tl.Header.Get("Cache-Control") != "private, no-store" {
		t.Fatalf("dokumen kandidat: %s", tl.Raw)
	}
	expectFieldErr(t, cand.do("POST", "/me/offers/"+offerID+"/respond", map[string]any{"decision": "accept", "version": 2}), "confirm", "tanpa centang")
	key := "offer-terima-" + offerID[:8]
	acc := cand.do("POST", "/me/offers/"+offerID+"/respond", map[string]any{"decision": "accept", "confirm": true, "version": 2}, "Idempotency-Key", key)
	expect(t, acc, 200, "terima")
	again := cand.do("POST", "/me/offers/"+offerID+"/respond", map[string]any{"decision": "accept", "confirm": true, "version": 2}, "Idempotency-Key", key)
	if again.Status != 200 || !reflect.DeepEqual(acc.Body, again.Body) {
		t.Fatalf("replay idempoten: %d %s", again.Status, again.Raw)
	}
	expectErrCode(t, cand.do("POST", "/me/offers/"+offerID+"/respond", map[string]any{"decision": "accept", "confirm": true, "version": 2}), 409, "invalid_status", "terima dua kali tanpa kunci")
	if n := e.count(`SELECT count(*) FROM onboarding_tasks WHERE application_id = $1`, app); n != 4 {
		t.Fatalf("tugas onboarding tersalin (umum 4, Staff tanpa tambahan): %d", n)
	}

	// Data karyawan: hanya kandidat sendiri, terenkripsi, staf melihat 4 digit terakhir.
	onb := map[string]any{"bankName": "Bank Contoh", "bankAccountHolder": "Pelamar Uji", "bankAccount": "1234-5678-9012",
		"bpjsTk": "12345678901", "npwp": "12.345.678.9-012.345", "uniformSize": "L", "shoeSize": 42, "emergencyName": "Ibu Uji",
		"emergencyRelation": "Ibu", "emergencyPhone": "081234567890", "version": 0}
	other := e.registerVerified("offer.lain@contoh.test", "Orang Lain", "3201014507990919")
	expect(t, other.do("PUT", "/me/applications/"+app.String()+"/onboarding", onb), 404, "kandidat lain")
	pr := cand.do("PUT", "/me/applications/"+app.String()+"/onboarding", onb)
	expect(t, pr, 200, "simpan data karyawan")
	if pr.Body["bankAccountLast4"] != "9012" || strings.Contains(string(pr.Raw), "123456789012") || pr.Body["complete"] != true {
		t.Fatalf("respons data karyawan: %s", pr.Raw)
	}
	if n := e.count(`SELECT count(*) FROM onboarding_profiles WHERE application_id = $1
		AND position(convert_to('123456789012', 'UTF8') in sensitive_ciphertext) = 0`, app); n != 1 {
		t.Fatal("nomor rekening tersimpan mentah")
	}
	// Perbarui tanpa mengetik ulang nomor: nilai lama dipertahankan.
	onb["bankAccount"], onb["bpjsTk"], onb["npwp"], onb["version"] = "", "", "", 1
	onb["uniformSize"] = "XL"
	expect(t, cand.do("PUT", "/me/applications/"+app.String()+"/onboarding", onb), 200, "perbarui")
	expect(t, rec.do("GET", path+"/onboarding", nil), 403, "recruiter membaca onboarding")
	g := hr.do("GET", path+"/onboarding", nil)
	expect(t, g, 200, "HR membaca onboarding")
	if p := g.Body["profile"].(map[string]any); p["bankAccountLast4"] != "9012" || p["npwpLast4"] != "2345" || p["uniformSize"] != "XL" {
		t.Fatalf("profil tersamar: %s", g.Raw)
	}
	expect(t, hr.do("POST", path+"/onboarding/reveal", map[string]any{"reason": "Pendaftaran payroll"}), 403, "HR tanpa onboarding.reveal")
	expectFieldErr(t, admin.do("POST", path+"/onboarding/reveal", map[string]any{"reason": "pendek"}), "reason", "alasan pendek")
	rv := admin.do("POST", path+"/onboarding/reveal", map[string]any{"reason": "Pendaftaran payroll bulan berjalan"})
	expect(t, rv, 200, "reveal")
	if rv.Body["bankAccount"] != "123456789012" || rv.Body["npwp"] != "123456789012345" {
		t.Fatalf("reveal: %v", rv.Body["bankAccount"] != nil)
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'onboarding.reveal' AND target_id = $1 AND reason <> ''`, app.String()); n != 1 {
		t.Fatalf("audit reveal: %d", n)
	}
	// Cetak dokumen dengan NIK lengkap: identity.reveal + alasan + audit.
	expect(t, rec.do("POST", "/offers/"+offerID+"/reveal", map[string]any{"reason": "Cetak kontrak untuk tanda tangan"}), 403, "recruiter mencetak dokumen")
	dr := hr.do("POST", "/offers/"+offerID+"/reveal", map[string]any{"reason": "Cetak kontrak untuk tanda tangan"})
	expect(t, dr, 200, "dokumen NIK lengkap")
	if !strings.Contains(dr.Body["contractBody"].(string), nik) {
		t.Fatal("dokumen reveal tanpa NIK lengkap")
	}

	// Gerbang: tanda tangan + data lengkap + tugas wajib selesai.
	expectErrCode(t, e.moveTo(t, hr, app, "diterima"), 409, "offer_required", "belum ditandatangani")
	expectFieldErr(t, hr.do("POST", "/offers/"+offerID+"/signature", map[string]any{"signedOn": time.Now().AddDate(0, 0, 3).Format("2006-01-02"),
		"signedRef": "ARS/PKWT/001", "version": 3}), "signedOn", "tanggal masa depan")
	expect(t, hr.do("POST", "/offers/"+offerID+"/signature", map[string]any{"signedOn": time.Now().Format("2006-01-02"),
		"signedRef": "ARS/PKWT/001", "version": 3}), 200, "catat tanda tangan")
	expectErrCode(t, e.moveTo(t, hr, app, "diterima"), 409, "offer_required", "tugas wajib belum selesai")
	if s := hr.do("GET", path, nil).Body["offer"].(map[string]any); s["signed"] != true || s["profileComplete"] != true || s["gateOk"] != false {
		t.Fatalf("ringkasan gerbang: %v", s)
	}
	for _, it := range g.Body["tasks"].([]any) {
		m := it.(map[string]any)
		if m["required"] == true {
			expect(t, rec.do("POST", fmt.Sprintf("/onboarding/tasks/%v", m["id"]), map[string]any{"done": true, "version": m["version"]}), 403, "recruiter menandai tugas")
			expect(t, hr.do("POST", fmt.Sprintf("/onboarding/tasks/%v", m["id"]), map[string]any{"done": true, "version": m["version"]}), 200, "tandai tugas")
		}
	}
	expect(t, e.moveTo(t, hr, app, "diterima"), 200, "diterima")
}

func TestOfferTemplatesDeclineExpiryWithdrawAndPrivacy(t *testing.T) {
	e := newEnv(t)
	hr := e.client().mustLogin("hr.ops@arunika.example")
	admin := e.client().mustLogin("admin@arunika.example")

	// Template: seed sah, draf berversi, penerbit harus berbeda dari penyunting terakhir, placeholder divalidasi.
	tp := hr.do("GET", "/offer-templates", nil)
	expect(t, tp, 200, "daftar template")
	drafts := tp.Body["drafts"].([]any)
	if len(drafts) != 4 || len(tp.Body["versions"].([]any)) != 4 || tp.Body["canPublish"] != false {
		t.Fatalf("template seed: %s", tp.Raw)
	}
	for _, d := range drafts {
		m := d.(map[string]any)
		pv := hr.do("POST", "/offer-templates/preview", map[string]any{"kind": m["kind"], "track": m["track"], "body": m["body"]})
		if pv.Status != 200 || len(pv.Body["fieldErrors"].(map[string]any)) != 0 || strings.Contains(pv.Body["rendered"].(string), "{{") {
			t.Fatalf("template seed %v tidak sah: %s", m["kind"], pv.Raw)
		}
	}
	var pkwt map[string]any
	for _, d := range drafts {
		if m := d.(map[string]any); m["kind"] == "pkwt" {
			pkwt = m
		}
	}
	draft := func(c *client, body string, ver any) resp {
		return c.do("PUT", "/offer-templates/draft", map[string]any{"kind": "pkwt", "track": "", "title": "PKWT revisi", "body": body,
			"note": "Revisi Legal", "expectedVersion": ver})
	}
	expectFieldErr(t, draft(hr, pkwt["body"].(string)+" {{gaji}}", 1), "body", "placeholder tak dikenal")
	expect(t, draft(hr, pkwt["body"].(string)+"\nPasal 5. Kerahasiaan.", 1), 200, "simpan draf")
	expectErrCode(t, draft(hr, pkwt["body"].(string), 1), 409, "stale_version", "draf versi basi")
	expect(t, hr.do("POST", "/offer-templates/publish", map[string]any{"kind": "pkwt", "track": "", "draftVersion": 2}), 403, "HR menerbitkan")
	pub := admin.do("POST", "/offer-templates/publish", map[string]any{"kind": "pkwt", "track": "", "draftVersion": 2})
	expect(t, pub, 201, "terbit v2")
	if pub.Body["version"] != float64(2) {
		t.Fatalf("versi terbit: %s", pub.Raw)
	}
	expect(t, draft(admin, pkwt["body"].(string), 2), 200, "admin menyunting")
	expectErrCode(t, admin.do("POST", "/offer-templates/publish", map[string]any{"kind": "pkwt", "track": "", "draftVersion": 3}), 409, "same_author", "penyunting menerbitkan")
	if _, err := e.pool.Exec(t.Context(), `UPDATE contract_templates SET body = 'x' WHERE version = 1`); err == nil {
		t.Fatal("versi terbit harus immutable")
	}

	cand, app := e.offerApp(t, hr, "offer-tolak", "offer.b@contoh.test", "3201014507990912")
	e.setCandidateAddress(t, "offer.b@contoh.test")
	path := "/applications/" + app.String()

	// Template terbaru dipakai; penyetuju menolak dengan alasan; pembuat tidak boleh menyetujui sendiri.
	r := hr.do("POST", path+"/offers", offerBody(6))
	expect(t, r, 201, "offer 1")
	o1 := idOf(r, "id")
	if !strings.Contains(offerOf(t, hr, app)["contractBody"].(string), "Pasal 5. Kerahasiaan.") {
		t.Fatal("offer tidak memakai versi template terbaru")
	}
	expectFieldErr(t, admin.do("POST", "/offers/"+o1+"/decision", map[string]any{"decision": "reject", "version": 1}), "note", "tolak tanpa alasan")
	expect(t, admin.do("POST", "/offers/"+o1+"/decision", map[string]any{"decision": "reject", "note": "Grade tidak sesuai PTK", "version": 1}), 200, "tolak")
	r = admin.do("POST", path+"/offers", offerBody(nil))
	expect(t, r, 201, "offer 2 oleh Super Admin (PKWTT)")
	o2 := idOf(r, "id")
	expectErrCode(t, admin.do("POST", "/offers/"+o2+"/decision", map[string]any{"decision": "approve", "version": 1}), 409, "same_approver", "empat mata")
	expect(t, hr.do("POST", "/offers/"+o2+"/withdraw", map[string]any{"reason": "Salah jenis kontrak", "version": 1}), 200, "tarik sebelum terbit")
	if n := e.count(`SELECT count(*) FROM outbox WHERE topic = 'offer.withdrawn' AND aggregate_id = $1`, o2); n != 0 {
		t.Fatal("offer yang belum terbit tidak perlu diberitahukan")
	}

	// Kandidat menolak: lamaran tetap aktif, gerbang tetap tertutup, keputusan di HR.
	r = hr.do("POST", path+"/offers", offerBody(6))
	expect(t, r, 201, "offer 3")
	o3 := idOf(r, "id")
	expect(t, admin.do("POST", "/offers/"+o3+"/decision", map[string]any{"decision": "approve", "version": 1}), 200, "setujui 3")
	expect(t, cand.do("POST", "/me/offers/"+o3+"/respond", map[string]any{"decision": "decline", "reason": "Lokasi terlalu jauh", "version": 2}), 200, "kandidat menolak")
	if s := hr.do("GET", path, nil).Body; s["status"] != "active" || s["offer"].(map[string]any)["openStatus"] != "" {
		t.Fatalf("lamaran setelah offer ditolak: %v %v", s["status"], s["offer"])
	}
	expectErrCode(t, e.moveTo(t, hr, app, "diterima"), 409, "offer_required", "offer ditolak kandidat")

	// Kedaluwarsa: kandidat tidak dapat menerima setelah batas jawaban; HR menarik dan kandidat diberi tahu.
	r = hr.do("POST", path+"/offers", offerBody(6))
	expect(t, r, 201, "offer 4")
	o4 := idOf(r, "id")
	expect(t, admin.do("POST", "/offers/"+o4+"/decision", map[string]any{"decision": "approve", "version": 1}), 200, "setujui 4")
	if _, err := e.pool.Exec(t.Context(), `UPDATE offers SET respond_by = current_date - 1 WHERE id = $1`, o4); err != nil {
		t.Fatal(err)
	}
	if offerOf(t, hr, app)["expired"] != true {
		t.Fatal("penanda kedaluwarsa")
	}
	expectErrCode(t, cand.do("POST", "/me/offers/"+o4+"/respond", map[string]any{"decision": "accept", "confirm": true, "version": 2}), 409, "offer_expired", "terima lewat batas")
	expect(t, hr.do("POST", "/offers/"+o4+"/withdraw", map[string]any{"reason": "Batas jawaban lewat", "version": 2}), 200, "tarik")
	if n := e.count(`SELECT count(*) FROM outbox WHERE topic = 'offer.withdrawn' AND aggregate_id = $1`, o4); n != 1 {
		t.Fatalf("event tarik: %d", n)
	}
	tl := cand.do("GET", "/me/applications/"+app.String()+"/timeline", nil)
	for _, it := range tl.Body["offers"].([]any) {
		if m := it.(map[string]any); m["status"] == "withdrawn" && m["contractBody"] != "" {
			t.Fatal("dokumen offer yang ditarik tidak ditampilkan lagi")
		}
	}

	// Penolakan dari tahap offering tidak terkena gerbang; anonimisasi menghapus ketentuan dan dokumen.
	d := hr.do("GET", path, nil)
	expect(t, hr.do("POST", path+"/transitions", map[string]any{"kind": "reject", "reason": "Kandidat menolak penawaran akhir",
		"expectedVersion": d.Body["version"]}), 200, "tolak dari tahap offering")
	uid := e.userID("offer.b@contoh.test")
	code, body := admin.get("/api/v1/admin/privacy/candidates/" + uid.String() + "/export")
	var exp struct {
		Data map[string][]map[string]any `json:"data"`
	}
	_ = json.Unmarshal(body, &exp)
	if code != 200 || len(exp.Data["offer"]) != 2 {
		t.Fatalf("ekspor offer (hanya yang terbit) %d: %d", code, len(exp.Data["offer"]))
	}
	expect(t, admin.do("POST", "/admin/privacy/candidates/"+uid.String()+"/anonymize", map[string]any{"reason": "Permintaan penghapusan data uji",
		"confirmEmail": "offer.b@contoh.test"}), 200, "anonimisasi")
	if n := e.count(`SELECT count(*) FROM offers WHERE application_id = $1 AND (terms <> '[dihapus]' OR contract_body <> '[dihapus]' OR letter_body <> '[dihapus]')`, app); n != 0 {
		t.Fatalf("isi offer tersisa setelah anonimisasi: %d", n)
	}
}
