package app

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Paket 5: laporan MPP Fulfillment per PTK. Semua angka di bawah dihitung manual dari fixture.
// Login dibatasi 20/menit per IP (10 tanpa Redis), jadi fixture dibagi ke beberapa test dan klien staf dipakai ulang.

// Semua PTK fixture disetujui 10 Nov 2026 pukul 10.00 WIB (03.00 UTC), kecuali yang disebut lain.
var mppApproved = time.Date(2026, 11, 10, 3, 0, 0, 0, time.UTC)

const mppRange = "from=2026-11-01&to=2026-11-30"
const mppDay = 24 * time.Hour

// ptkPada membuat PTK disetujui di unit OPS (HM OPS mengajukan, HR OPS menyetujui) lalu mematok waktu persetujuannya.
func (e *env) ptkPada(t *testing.T, hm, hr *client, track string, headcount int, title string, decided time.Time) string {
	t.Helper()
	r := hm.do("POST", "/requisitions", map[string]any{"unitCode": "OPS", "locationCode": "KRW", "title": title, "headcount": headcount,
		"employmentType": "contract", "justification": "Uji MPP", "track": track, "jobDescription": "Mengoperasikan dan merawat peralatan sesuai SOP unit.", "qualifications": "Minimal SMA/SMK sederajat.", "contractMonths": 12, "reasonCategory": "penambahan"})
	expect(t, r, 201, "buat PTK "+title)
	id := idOf(r, "id")
	expect(t, hm.do("POST", "/requisitions/"+id+"/submit", map[string]any{"version": 1}), 200, "ajukan PTK")
	expect(t, hr.do("POST", "/requisitions/"+id+"/approve", map[string]any{"version": 2, "note": "Sesuai anggaran"}), 200, "setujui PTK")
	e.execSQL(`UPDATE requisitions SET decided_at = $2 WHERE id = $1`, id, decided)
	return id
}

// lamar: kandidat baru melamar lowongan; mengembalikan ID lamaran.
func (e *env) lamar(t *testing.T, slug, email, nik string) string {
	t.Helper()
	c := e.registerVerified(email, "Kandidat MPP", nik)
	r := c.do("POST", "/jobs/"+slug+"/apply", nil)
	expect(t, r, 201, "melamar "+slug)
	return idOf(r, "applicationId")
}

// diterimaPada menandai lamaran diterima dengan waktu hire tertentu: status lamaran + satu baris histori transisi
// (bentuk yang sama dengan hasil workflow; transition_history append-only, INSERT diizinkan).
func (e *env) diterimaPada(appID string, at time.Time) {
	e.execSQL(`UPDATE job_applications SET status = 'hired' WHERE id = $1`, appID)
	e.execSQL(`INSERT INTO transition_history (org_id, application_id, execution_id, workflow_version_id, from_stage, to_stage,
		from_status, to_status, trigger, actor_kind, reason, created_at)
		SELECT org_id, id, gen_random_uuid(), workflow_version_id, stage_key, 'diterima', 'active', 'hired', 'manual', 'staff', 'fixture uji MPP', $2
		FROM job_applications WHERE id = $1`, appID, at)
}

func mppRows(t *testing.T, r resp) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	rows, _ := r.Body["rows"].([]any)
	for _, x := range rows {
		m := x.(map[string]any)
		out[m["title"].(string)] = m
	}
	return out
}

func checkNums(t *testing.T, what string, m map[string]any, want map[string]float64) {
	t.Helper()
	for k, v := range want {
		if got, _ := m[k].(float64); got != v {
			t.Fatalf("%s.%s = %v, ingin %v (%v)", what, k, m[k], v, m)
		}
	}
}

func TestMPPReportCountsAndFilters(t *testing.T) {
	e := newEnv(t)
	hr := e.client().mustLogin("hr.ops@arunika.example")
	hm := e.client().mustLogin("hm.ops@arunika.example")

	// 1. PTK A (OPERATOR, headcount 3): 5 pelamar di dua lowongan dari PTK yang sama: 2 diterima, 1 aktif, 1 ditolak,
	// 1 ditarik -> lamaran 5, kandidat 5, aktif 1, diterima 2, gap 3-2 = 1, terpenuhi 2/3 = 66,666... -> 66,67 (setengah ke atas),
	// time-to-fill kosong karena belum penuh. Total kuota 2 + 1 = 3.
	reqA := e.ptkPada(t, hm, hr, "OPERATOR", 3, "Operator Line 1", mppApproved)
	lowonganTerbit(t, hr, reqA, "mpp-a1", map[string]any{"quota": 2})
	lowonganTerbit(t, hr, reqA, "mpp-a2", map[string]any{"quota": 1})
	a := []string{
		e.lamar(t, "mpp-a1", "mpp.a1@contoh.test", "3201014507994001"),
		e.lamar(t, "mpp-a1", "mpp.a2@contoh.test", "3201014507994002"),
		e.lamar(t, "mpp-a1", "mpp.a3@contoh.test", "3201014507994003"),
		e.lamar(t, "mpp-a2", "mpp.a4@contoh.test", "3201014507994004"),
		e.lamar(t, "mpp-a2", "mpp.a5@contoh.test", "3201014507994005"),
	}
	e.diterimaPada(a[0], mppApproved.Add(3*mppDay))
	e.diterimaPada(a[1], mppApproved.Add(5*mppDay))
	e.execSQL(`UPDATE job_applications SET status = 'rejected' WHERE id = $1`, a[3])
	e.execSQL(`UPDATE job_applications SET status = 'withdrawn' WHERE id = $1`, a[4])

	// 3. PTK B (STAFF, headcount 2): satu kandidat melamar dua lowongan dari PTK yang sama -> lamaran 2, kandidat unik 1.
	reqB := e.ptkPada(t, hm, hr, "STAFF", 2, "Staf Gudang", mppApproved)
	lowonganTerbit(t, hr, reqB, "mpp-b1", nil)
	lowonganTerbit(t, hr, reqB, "mpp-b2", nil)
	b := e.registerVerified("mpp.b@contoh.test", "Kandidat B", "3201014507994011")
	expect(t, b.do("POST", "/jobs/mpp-b1/apply", nil), 201, "B melamar b1")
	expect(t, b.do("POST", "/jobs/mpp-b2/apply", nil), 201, "B melamar b2")

	// 7. PTK draft, diajukan, ditolak, dibatalkan (decided_at dipatok di rentang) tidak muncul.
	mk := func(title string) string {
		r := hm.do("POST", "/requisitions", map[string]any{"unitCode": "OPS", "locationCode": "KRW", "title": title, "headcount": 1,
			"employmentType": "contract", "justification": "Uji", "track": "OPERATOR", "jobDescription": "Mengoperasikan dan merawat peralatan sesuai SOP unit.", "qualifications": "Minimal SMA/SMK sederajat.", "contractMonths": 12, "reasonCategory": "penambahan"})
		expect(t, r, 201, "buat "+title)
		return idOf(r, "id")
	}
	mk("PTK Draft")
	sub := mk("PTK Diajukan")
	expect(t, hm.do("POST", "/requisitions/"+sub+"/submit", map[string]any{"version": 1}), 200, "ajukan")
	rej := mk("PTK Ditolak")
	expect(t, hm.do("POST", "/requisitions/"+rej+"/submit", map[string]any{"version": 1}), 200, "ajukan")
	expect(t, hr.do("POST", "/requisitions/"+rej+"/reject", map[string]any{"version": 2, "note": "Tidak dianggarkan"}), 200, "tolak")
	can := mk("PTK Dibatalkan")
	expect(t, hm.do("POST", "/requisitions/"+can+"/cancel", map[string]any{"version": 1}), 200, "batalkan")
	e.execSQL(`UPDATE requisitions SET decided_at = $1 WHERE title LIKE 'PTK %'`, mppApproved)

	r := hr.do("GET", "/reports/mpp?"+mppRange, nil)
	expect(t, r, 200, "laporan MPP")
	rows := mppRows(t, r)
	if len(rows) != 2 || rows["Operator Line 1"] == nil || rows["Staf Gudang"] == nil {
		t.Fatalf("PTK di laporan, ingin hanya A dan B: %v", rows)
	}
	checkNums(t, "A", rows["Operator Line 1"], map[string]float64{"headcount": 3, "totalQuota": 3, "applications": 5, "candidates": 5,
		"active": 1, "hired": 2, "gap": 1, "filledPercent": 66.67})
	if rows["Operator Line 1"]["timeToFillDays"] != nil || rows["Operator Line 1"]["filledDate"] != nil {
		t.Fatal("PTK belum penuh harus tanpa time-to-fill")
	}
	checkNums(t, "B", rows["Staf Gudang"], map[string]float64{"headcount": 2, "applications": 2, "candidates": 1, "active": 2, "hired": 0, "gap": 2, "filledPercent": 0})
	if rows["Operator Line 1"]["approvedDate"] != "2026-11-10" || rows["Operator Line 1"]["unitCode"] != "OPS" {
		t.Fatalf("tanggal/unit: %v", rows["Operator Line 1"])
	}
	if r.Body["definitions"].(map[string]any)["candidates"] == nil || r.Body["range"].(map[string]any)["timezone"] != "Asia/Jakarta" {
		t.Fatal("definisi dan zona waktu wajib dicantumkan")
	}

	// 6. Filter track dan unit; nilai tidak dikenal 422. 11. Rentang lebih dari 2 tahun 422.
	if op := mppRows(t, hr.do("GET", "/reports/mpp?"+mppRange+"&track=OPERATOR", nil)); len(op) != 1 || op["Operator Line 1"] == nil {
		t.Fatalf("filter track OPERATOR: %v", op)
	}
	if n := len(mppRows(t, hr.do("GET", "/reports/mpp?"+mppRange+"&unit=OPS", nil))); n != 2 {
		t.Fatalf("filter unit OPS: %d", n)
	}
	if n := len(mppRows(t, hr.do("GET", "/reports/mpp?"+mppRange+"&unit=TI", nil))); n != 0 {
		t.Fatalf("filter unit TI untuk HR OPS: %d", n)
	}
	expect(t, hr.do("GET", "/reports/mpp?"+mppRange+"&track=DIREKSI", nil), 422, "track tidak dikenal")
	expect(t, hr.do("GET", "/reports/mpp?"+mppRange+"&unit=XYZ", nil), 422, "unit tidak dikenal")
	expect(t, hr.do("GET", "/reports/mpp?from=2023-01-01&to=2026-11-30", nil), 422, "rentang > 2 tahun")

	// 10. Recruiter tanpa reports.read 403; tanpa reports.export, minta ekspor MPP 403.
	rec := e.client().mustLogin("rekruter.ops@arunika.example")
	expect(t, rec.do("GET", "/reports/mpp", nil), 403, "recruiter laporan MPP")
	expect(t, rec.do("POST", "/reports/exports", map[string]any{"kind": "mpp"}), 403, "recruiter ekspor MPP")
	expect(t, hr.do("POST", "/reports/exports", map[string]any{"kind": "mpp", "from": "2026-11-01", "to": "2026-11-30", "track": "DIREKSI"}), 422, "ekspor track tidak dikenal")
}

func TestMPPReportFillTimeTotalsAndExport(t *testing.T) {
	e := newEnv(t)
	hr := e.client().mustLogin("hr.ops@arunika.example")
	hm := e.client().mustLogin("hm.ops@arunika.example")

	// 2 + 4. PTK C (STAFF, headcount 2): 3 diterima (+4, +10, +15 hari) -> gap 0 (bukan -1), terpenuhi 100,00,
	// time-to-fill = hire ke-2 (kursi terakhir) = 10 hari, bukan hire terakhir (15).
	reqC := e.ptkPada(t, hm, hr, "STAFF", 2, "Staf Administrasi", mppApproved)
	lowonganTerbit(t, hr, reqC, "mpp-c1", map[string]any{"quota": 2})
	for i, d := range []int{4, 10, 15} {
		e.diterimaPada(e.lamar(t, "mpp-c1", fmt.Sprintf("mpp.c%d@contoh.test", i), fmt.Sprintf("320101450799402%d", i)), mppApproved.Add(time.Duration(d)*mppDay))
	}
	// 4. PTK D (OPERATOR, headcount 1): disetujui X, satu-satunya hire X+10 hari -> time-to-fill 10.
	// Judul diawali "=" untuk uji SafeCell.
	reqD := e.ptkPada(t, hm, hr, "OPERATOR", 1, "=HYPERLINK(\"x\") Forklift", mppApproved)
	lowonganTerbit(t, hr, reqD, "mpp-d1", nil)
	e.diterimaPada(e.lamar(t, "mpp-d1", "mpp.d@contoh.test", "3201014507994031"), mppApproved.Add(10*mppDay))
	// PTK tanpa pelamar untuk ringkasan track.
	e.ptkPada(t, hm, hr, "STAFF", 2, "Staf Perencanaan", mppApproved)
	e.ptkPada(t, hm, hr, "OPERATOR", 3, "Operator Line 2", mppApproved)

	r := hr.do("GET", "/reports/mpp?"+mppRange, nil)
	expect(t, r, 200, "laporan MPP")
	rows := mppRows(t, r)
	checkNums(t, "C", rows["Staf Administrasi"], map[string]float64{"headcount": 2, "applications": 3, "hired": 3, "gap": 0, "filledPercent": 100, "timeToFillDays": 10})
	if rows["Staf Administrasi"]["filledDate"] != "2026-11-20" {
		t.Fatalf("tanggal terpenuhi C: %v", rows["Staf Administrasi"]["filledDate"])
	}
	checkNums(t, "D", rows["=HYPERLINK(\"x\") Forklift"], map[string]float64{"headcount": 1, "hired": 1, "gap": 0, "filledPercent": 100, "timeToFillDays": 10})

	// Ringkasan per track. STAFF = C + Perencanaan: headcount 4, diterima 3, gap 0 + 2 = 2,
	// terpenuhi (min(3,2) + 0) / 4 = 50,00 (kelebihan C tidak menutup kekurangan PTK lain).
	// OPERATOR = D + Line 2: headcount 4, diterima 1, gap 0 + 3 = 3, terpenuhi 1/4 = 25,00.
	tracks := map[string]map[string]any{}
	for _, x := range r.Body["tracks"].([]any) {
		m := x.(map[string]any)
		tracks[m["track"].(string)] = m
	}
	checkNums(t, "STAFF", tracks["STAFF"], map[string]float64{"requisitions": 2, "headcount": 4, "totalQuota": 2, "applications": 3, "hired": 3, "gap": 2, "filledPercent": 50})
	checkNums(t, "OPERATOR", tracks["OPERATOR"], map[string]float64{"requisitions": 2, "headcount": 4, "totalQuota": 1, "applications": 1, "hired": 1, "gap": 3, "filledPercent": 25})

	// 9. Ekspor CSV (filter OPERATOR): header, angka sama dengan JSON, sel berawalan = dinetralkan.
	ex := hr.do("POST", "/reports/exports", map[string]any{"kind": "mpp", "from": "2026-11-01", "to": "2026-11-30", "track": "OPERATOR"})
	expect(t, ex, 202, "minta ekspor MPP")
	e.worker.Drain(context.Background())
	var item map[string]any
	for _, x := range hr.do("GET", "/reports/exports", nil).Body["items"].([]any) {
		if m := x.(map[string]any); m["kind"] == "mpp" {
			item = m
		}
	}
	if item == nil || item["status"] != "ready" || item["rowCount"].(float64) != 2 {
		t.Fatalf("ekspor MPP: %v", item)
	}
	link := hr.do("POST", "/reports/exports/"+item["id"].(string)+"/link", nil)
	expect(t, link, 200, "tautan ekspor")
	req, _ := http.NewRequest("GET", e.srv.URL+link.Body["url"].(string), nil)
	res, err := hr.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("unduh ekspor: %d %s", res.StatusCode, raw)
	}
	cr := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})))
	cr.Comma = ';'
	recs, err := cr.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	wantHead := "ptk;track;unit;lokasi;tanggal_disetujui;headcount;total_kuota;lamaran;kandidat_unik;aktif;diterima;gap;persen_terpenuhi;tanggal_terpenuhi;time_to_fill_hari"
	if strings.Join(recs[0], ";") != wantHead || len(recs) != 3 {
		t.Fatalf("CSV header/baris: %v", recs)
	}
	byTitle := map[string][]string{}
	for _, rec := range recs[1:] {
		byTitle[rec[0]] = rec
	}
	d := byTitle["'=HYPERLINK(\"x\") Forklift"]
	if d == nil {
		t.Fatalf("judul berawalan = tidak dinetralkan: %v", recs)
	}
	// Sama dengan JSON PTK D: disetujui 2026-11-10, headcount 1, kuota 1, lamaran 1, kandidat 1, aktif 0, diterima 1, gap 0, 100,00.
	if got := strings.Join(d[4:], ";"); got != "2026-11-10;1;1;1;1;0;1;0;100,00;2026-11-20;10" {
		t.Fatalf("baris CSV PTK D: %s", got)
	}
	if got := strings.Join(byTitle["Operator Line 2"][4:], ";"); got != "2026-11-10;3;0;0;0;0;0;3;0,00;;" {
		t.Fatalf("baris CSV Line 2: %s", got)
	}
}

func TestMPPReportScopeAndTimezone(t *testing.T) {
	e := newEnv(t)
	hr := e.client().mustLogin("hr.ops@arunika.example")
	hm := e.client().mustLogin("hm.ops@arunika.example")
	// PTK unit TI dibuat langsung (seed tidak punya HM TI), disetujui 15 Nov 2026.
	e.execSQL(`INSERT INTO requisitions (org_id, unit_id, location_id, title, headcount, employment_type, status, requested_by, track, decided_at, decided_by)
		SELECT o.id, u.id, l.id, 'PTK Backend TI', 2, 'full_time', 'approved', us.id, 'STAFF', '2026-11-15T03:00:00Z', us.id
		FROM organizations o JOIN units u ON u.org_id = o.id AND u.code = 'TI' JOIN locations l ON l.org_id = o.id AND l.code = 'JKT'
		JOIN users us ON us.email = 'hr.ti@arunika.example'`)
	// PTK OPS disetujui 31 Okt 2026 17.30 UTC = 1 Nov 2026 00.30 WIB.
	e.ptkPada(t, hm, hr, "OPERATOR", 1, "PTK Tengah Malam", time.Date(2026, 10, 31, 17, 30, 0, 0, time.UTC))

	titles := func(c *client, q string) []string {
		t.Helper()
		r := c.do("GET", "/reports/mpp?"+q, nil)
		expect(t, r, 200, "laporan "+q)
		out := []string{}
		for k := range mppRows(t, r) {
			out = append(out, k)
		}
		return out
	}
	hrTI := e.client().mustLogin("hr.ti@arunika.example")
	admin := e.client().mustLogin("admin@arunika.example")

	// 8. Scope unit: HR OPS tidak melihat PTK TI; HR TI melihatnya; Super Admin melihat keduanya.
	if got := titles(hr, mppRange); len(got) != 1 || got[0] != "PTK Tengah Malam" {
		t.Fatalf("HR OPS: %v", got)
	}
	if got := titles(hrTI, mppRange); len(got) != 1 || got[0] != "PTK Backend TI" {
		t.Fatalf("HR TI: %v", got)
	}
	if got := titles(admin, mppRange); len(got) != 2 {
		t.Fatalf("Super Admin: %v", got)
	}

	// 5. Batas rentang mengikuti WIB: 31 Okt 17.30 UTC adalah 1 Nov di WIB.
	if got := titles(hr, "from=2026-11-01&to=2026-11-01"); len(got) != 1 {
		t.Fatalf("1 Nov WIB harus memuat PTK tengah malam: %v", got)
	}
	if got := titles(hr, "from=2026-10-31&to=2026-10-31"); len(got) != 0 {
		t.Fatalf("31 Okt WIB tidak boleh memuat PTK tengah malam (tanggal UTC-nya 31 Okt): %v", got)
	}
	if rows := mppRows(t, hr.do("GET", "/reports/mpp?from=2026-11-01&to=2026-11-01", nil)); rows["PTK Tengah Malam"]["approvedDate"] != "2026-11-01" {
		t.Fatalf("tanggal disetujui menurut WIB: %v", rows["PTK Tengah Malam"])
	}
}
