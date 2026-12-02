package app

import (
	"bytes"
	"context"
	"encoding/csv"
	"io"
	"net/http"
	"strings"
	"testing"
)

// Pekerjaan 1-7: laporan hasil tes (rekap per jadwal dan track, pareto alasan gagal) dan ekspor metrik psikotes.

func flipMarks(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c == 'S' {
			b[i] = 'B'
		} else if c == 'B' {
			b[i] = 'S'
		}
	}
	return string(b)
}

// finishKetelitian: peserta mengisi semua halaman (benar atau dibalik semua) lalu mengirim.
func finishKetelitian(t *testing.T, c *client, inv, tag string, wrong bool) string {
	t.Helper()
	st := c.do("POST", "/exam-invitations/"+inv+"/start", nil)
	expect(t, st, 201, "mulai "+tag)
	att := idOf(st, "id")
	var ans []map[string]any
	for _, p := range kPages(t, st) {
		keys := p.keys
		if wrong {
			keys = flipMarks(keys)
		}
		ans = append(ans, marksAns(p.item, 0, keys))
	}
	expect(t, save(c, att, "lap-save-"+tag+"-0001", ans...), 200, "simpan "+tag)
	rev := int(c.do("GET", "/exam-attempts/"+att, nil).Body["revision"].(float64))
	expect(t, c.do("POST", "/exam-attempts/"+att+"/submit", map[string]any{"expectedRevision": rev}, "Idempotency-Key", "lap-submit-"+tag), 200, "kirim "+tag)
	return att
}

func (e *env) downloadCSV(hr *client, kind, track string) [][]string {
	e.t.Helper()
	body := map[string]any{"kind": kind}
	if track != "" {
		body["track"] = track
	}
	body["from"], body["to"] = "2026-01-01", "2027-12-31"
	created := hr.do("POST", "/reports/exports", body)
	expect(e.t, created, 202, "minta ekspor "+kind)
	id := idOf(created, "id")
	e.worker.Drain(context.Background())
	if st := e.scalarText(`SELECT status FROM exports WHERE id = $1`, id); st != "ready" {
		e.t.Fatalf("ekspor %s status %s", kind, st)
	}
	link := hr.do("POST", "/reports/exports/"+id+"/link", nil)
	expect(e.t, link, 200, "tautan ekspor")
	req, _ := http.NewRequest("GET", e.srv.URL+link.Body["url"].(string), nil)
	res, err := hr.http.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	raw, _ := io.ReadAll(res.Body)
	res.Body.Close()
	cr := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})))
	cr.Comma = ';'
	recs, err := cr.ReadAll()
	if err != nil {
		e.t.Fatal(err)
	}
	return recs
}

func TestTestResultsReport(t *testing.T) {
	e := newEnv(t)
	hr, sid := e.ketelitianPackage("lap-tes", 25, 120, 10, 40)
	c1, inv1 := e.invited(hr, sid, "lap1@contoh.test", "3201014507997031")
	c2, inv2 := e.invited(hr, sid, "lap2@contoh.test", "3201014507997032")
	att1 := finishKetelitian(t, c1, inv1, "a", false)
	att2 := finishKetelitian(t, c2, inv2, "b", true)
	if e.scalarText(`SELECT passed::text FROM exam_results WHERE attempt_id = $1`, att1) != "true" || e.scalarText(`SELECT passed::text FROM exam_results WHERE attempt_id = $1`, att2) != "false" {
		t.Fatal("fixture: peserta a harus lulus dan peserta b tidak lulus")
	}

	rep := hr.do("GET", "/reports/tests", nil)
	expect(t, rep, 200, "laporan hasil tes")
	rows := rep.Body["rows"].([]any)
	if len(rows) != 1 {
		t.Fatalf("baris rekap: %s", rep.Raw)
	}
	row := rows[0].(map[string]any)
	for k, want := range map[string]float64{"participants": 2, "passed": 1, "failed": 1, "noVerdict": 0, "passPercent": 50, "averageScore": 50, "reviewRequired": 0, "reviewPending": 0} {
		if got, _ := row[k].(float64); got != want {
			t.Fatalf("%s = %v, want %v (%v)", k, row[k], want, row)
		}
	}
	if row["track"] != "OPERATOR" || row["scheduleName"] != "Ketelitian lap-tes" {
		t.Fatalf("baris: %v", row)
	}
	if tot := rep.Body["totals"].(map[string]any); tot["participants"].(float64) != 2 || tot["scheduleName"] != "Total" {
		t.Fatalf("total: %v", tot)
	}
	fp := rep.Body["failedPackages"].([]any)
	if len(fp) != 1 || fp[0].(map[string]any)["key"] != "lap-tes" || fp[0].(map[string]any)["count"].(float64) != 1 || fp[0].(map[string]any)["cumulative"].(float64) != 100 {
		t.Fatalf("pareto paket: %v", fp)
	}
	if fb := rep.Body["failedBattery"].([]any); len(fb) != 0 {
		t.Fatalf("pareto battery: %v", fb)
	}

	// Filter: track lain kosong, track tidak dikenal 422, rentang di masa lalu kosong.
	if r := hr.do("GET", "/reports/tests?track=STAFF", nil); len(r.Body["rows"].([]any)) != 0 {
		t.Fatalf("track STAFF: %s", r.Raw)
	}
	expect(t, hr.do("GET", "/reports/tests?track=DIREKSI", nil), 422, "track tidak dikenal")
	if r := hr.do("GET", "/reports/tests?from=2020-01-01&to=2020-01-31", nil); len(r.Body["rows"].([]any)) != 0 {
		t.Fatalf("rentang lama: %s", r.Raw)
	}

	// Ekspor: izin, rekap sama dengan dashboard, metrik psikotes tanpa identitas.
	rec := e.client().mustLogin("rekruter.ops@arunika.example")
	expect(t, rec.do("POST", "/reports/exports", map[string]any{"kind": "psikotes", "from": "2026-01-01", "to": "2027-12-31"}), 403, "recruiter ekspor")
	expect(t, hr.do("POST", "/reports/exports", map[string]any{"kind": "psikotes", "from": "2026-01-01", "to": "2027-12-31", "track": "DIREKSI"}), 422, "ekspor track salah")

	recap := e.downloadCSV(hr, "tests", "")
	if len(recap) != 2 || recap[0][0] != "jadwal" || recap[1][2] != "2" || recap[1][3] != "1" || recap[1][6] != "50,00" || recap[1][7] != "50,00" {
		t.Fatalf("CSV rekap: %v", recap)
	}
	met := e.downloadCSV(hr, "psikotes", "OPERATOR")
	if len(met) != 3 || met[0][0] != "kode_peserta" || met[0][3] != "jenis_tes" {
		t.Fatalf("CSV metrik: %v", met)
	}
	for _, r := range met[1:] {
		if !strings.HasPrefix(r[0], "P-") || r[3] != "ketelitian" || r[17] == "" || r[10] == "" {
			t.Fatalf("baris metrik: %v", r)
		}
		if strings.Contains(strings.Join(r, ";"), "lap1@") || strings.Contains(strings.Join(r, ";"), "3201014507997031") {
			t.Fatalf("ekspor memuat identitas: %v", r)
		}
	}
}
