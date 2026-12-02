package app

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Pekerjaan 1-3a: tes Ketelitian & Kecepatan (pasangan sama/beda, dibangkitkan dari seed attempt).

func (e *env) ketelitianPackage(key string, pairs, seconds, minutes int, pass float64) (hr *client, sid string) {
	e.t.Helper()
	ex := e.client().mustLogin("penguji@arunika.example")
	bank := ex.do("POST", "/exam-banks", map[string]any{"name": "Ketelitian " + key, "category": "Psikotes"})
	expect(e.t, bank, 201, "buat bank")
	qv := ex.do("POST", "/exam-banks/"+idOf(bank, "id")+"/ketelitian", map[string]any{"stem": "Tandai SAMA atau BEDA.", "pairs": pairs, "seconds": seconds})
	expect(e.t, qv, 201, "soal ketelitian")
	expect(e.t, ex.do("POST", "/exam-packages/"+key+"/versions", map[string]any{"name": "Ketelitian " + key, "questionVersionIds": []string{idOf(qv, "id")},
		"durationMinutes": minutes, "passScore": pass, "shuffleItems": true}), 201, "terbit paket ketelitian")
	hr = e.client().mustLogin("hr.ops@arunika.example")
	r := hr.do("POST", "/exam-schedules", map[string]any{"packageKey": key, "name": "Ketelitian " + key,
		"opensAt": time.Now().Add(-time.Hour).UTC(), "closesAt": time.Now().Add(48 * time.Hour).UTC()})
	expect(e.t, r, 201, "jadwal ketelitian")
	return hr, idOf(r, "id")
}

type kPage struct {
	item string
	keys string // S/B per pasangan, dihitung dari teks kiri = kanan
}

func kPages(t *testing.T, st resp) []kPage {
	t.Helper()
	var out []kPage
	for i, raw := range st.Body["items"].([]any) {
		it := raw.(map[string]any)
		k, ok := it["ketelitian"].(map[string]any)
		if !ok || it["kind"] != "ketelitian" || int(k["page"].(float64)) != i+1 {
			t.Fatalf("butir %d bukan halaman ketelitian berurutan: %v", i, it)
		}
		var b strings.Builder
		for _, p := range k["pairs"].([]any) {
			pm := p.(map[string]any)
			if _, leak := pm["same"]; leak {
				t.Fatal("kunci SAMA/BEDA bocor ke peserta")
			}
			if pm["left"] == pm["right"] {
				b.WriteByte('S')
			} else {
				b.WriteByte('B')
			}
		}
		out = append(out, kPage{it["itemId"].(string), b.String()})
	}
	return out
}

func marksAns(item string, base int, m string) map[string]any {
	return map[string]any{"itemId": item, "baseRevision": base, "value": map[string]any{"marks": m}}
}

func TestKetelitianBankAndPackageRules(t *testing.T) {
	e := newEnv(t)
	ex := e.client().mustLogin("penguji@arunika.example")
	bank := idOf(ex.do("POST", "/exam-banks", map[string]any{"name": "Psikotes", "category": "Psikotes"}), "id")
	bad := ex.do("POST", "/exam-banks/"+bank+"/ketelitian", map[string]any{"stem": "", "pairs": 10, "seconds": 5})
	expect(t, bad, 422, "konfigurasi di luar batas")
	for _, f := range []string{"stem", "pairs", "seconds"} {
		if !strings.Contains(string(bad.Raw), `"`+f+`"`) {
			t.Fatalf("galat %s tidak dilaporkan: %s", f, bad.Raw)
		}
	}
	expect(t, e.client().mustLogin("rekruter.ops@arunika.example").do("POST", "/exam-banks/"+bank+"/ketelitian", map[string]any{"stem": "x", "pairs": 20, "seconds": 60}), 403, "recruiter")
	qv := ex.do("POST", "/exam-banks/"+bank+"/ketelitian", map[string]any{"stem": "Instruksi", "pairs": 100, "seconds": 300})
	expect(t, qv, 201, "soal ketelitian")
	if e.count(`SELECT count(*) FROM audit_logs WHERE action = 'exam.question_ketelitian'`) != 1 {
		t.Fatal("pembuatan soal ketelitian tidak diaudit")
	}
	if e.scalarText(`SELECT kind || ':' || (config->>'pairs') || ':' || (config->>'seconds') FROM question_versions WHERE id = $1`, idOf(qv, "id")) != "ketelitian:100:300" {
		t.Fatal("konfigurasi tersimpan salah")
	}
	pub := func(ids []string, minutes int) resp {
		return ex.do("POST", "/exam-packages/ketelitian-k/versions", map[string]any{"name": "Ketelitian", "questionVersionIds": ids, "durationMinutes": minutes, "passScore": 50})
	}
	other := e.scalarText(`SELECT id::text FROM question_versions WHERE kind = 'single' LIMIT 1`)
	expect(t, pub([]string{idOf(qv, "id"), other}, 60), 422, "paket campuran")
	r := pub([]string{idOf(qv, "id")}, 7)
	expect(t, r, 422, "durasi kurang")
	if !strings.Contains(string(r.Raw), "minimal 8 menit") {
		t.Fatalf("pesan durasi: %s", r.Raw)
	}
	expect(t, pub([]string{idOf(qv, "id")}, 8), 201, "durasi pas")
}

func TestKetelitianAttemptScoringAndWorkflow(t *testing.T) {
	e := newEnv(t)
	// Kunci paket tes-dasar = tahap Ujian workflow standar (ambang skor 75): skor objektif boleh memindahkan lamaran.
	hr, sid := e.ketelitianPackage("tes-dasar", 25, 120, 10, 40)
	c1, inv1 := e.invited(hr, sid, "teliti1@contoh.test", "3201014507997001")
	c2, inv2 := e.invited(hr, sid, "teliti2@contoh.test", "3201014507997002")
	app1 := e.scalarText(`SELECT application_id::text FROM exam_participants WHERE id = $1`, inv1)

	st := c1.do("POST", "/exam-invitations/"+inv1+"/start", nil)
	expect(t, st, 201, "mulai")
	att := idOf(st, "id")
	pages := kPages(t, st)
	if len(pages) != 3 || len(pages[2].keys) != 5 {
		t.Fatalf("halaman %d, terakhir %d pasangan", len(pages), len(pages[len(pages)-1].keys))
	}
	for _, leak := range []string{"seed", "answerKey", "\"same\""} {
		if strings.Contains(string(st.Raw), leak) {
			t.Fatalf("DTO membocorkan %q", leak)
		}
	}
	again := kPages(t, c1.do("GET", "/exam-attempts/"+att, nil))
	for i := range pages {
		if again[i] != pages[i] {
			t.Fatal("halaman berubah setelah resume")
		}
	}
	st2 := c2.do("POST", "/exam-invitations/"+inv2+"/start", nil)
	expect(t, st2, 201, "mulai peserta 2")
	if string(st2.Raw) == string(st.Raw) || kPages(t, st2)[0] == pages[0] {
		t.Fatal("dua peserta mendapat halaman sama")
	}

	expect(t, save(c1, att, "kt-bad-0001", marksAns(pages[0].item, 0, "SX")), 422, "tanda tidak dikenal")
	expect(t, save(c1, att, "kt-bad-0002", marksAns(pages[2].item, 0, "SSSSSS")), 422, "lebih dari pasangan di halaman")
	expect(t, save(c1, att, "kt-bad-0003", digitsAns(pages[0].item, 0, "1")), 422, "deret angka pada ketelitian")

	// Halaman 1: 10 benar. Halaman 2: 9 benar (satu dilewati). Halaman 3: 5 benar. Total 24 benar, 0 salah: skor 96.
	p2 := []byte(pages[1].keys)
	p2[4] = '-'
	expect(t, save(c1, att, "kt-save-0001", marksAns(pages[0].item, 0, pages[0].keys), marksAns(pages[1].item, 0, string(p2)), marksAns(pages[2].item, 0, pages[2].keys)), 200, "simpan")
	rev := int(c1.do("GET", "/exam-attempts/"+att, nil).Body["revision"].(float64))
	expect(t, c1.do("POST", "/exam-attempts/"+att+"/submit", map[string]any{"expectedRevision": rev}, "Idempotency-Key", "teliti-submit-1"), 200, "kirim")
	if v := e.scalar(`SELECT score = 96 AND passed AND status = 'graded' AND NOT review_required AND earned = 24 AND max_points = 25 FROM exam_results WHERE attempt_id = $1`, att); v != true {
		t.Fatal("hasil ketelitian tidak sesuai (96, lulus, graded, tanpa tinjauan, 24/25)")
	}

	res := hr.do("GET", "/exam-attempts/"+att+"/psikotes", nil)
	expect(t, res, 200, "hasil psikotes")
	if res.Body["kind"] != "ketelitian" || res.Body["score"].(float64) != 96 || res.Body["passed"] != true || strings.Contains(string(res.Raw), "teliti1@") {
		t.Fatalf("hasil psikotes: %s", res.Raw)
	}
	m := res.Body["metrics"].(map[string]any)
	if m["totalAnswered"].(float64) != 24 || m["accuracy"].(float64) != 100 || m["perMinute"].(float64) != 12 {
		t.Fatalf("metrik: %v", m)
	}
	expect(t, e.client().mustLogin("rekruter.ops@arunika.example").do("GET", "/exam-attempts/"+att+"/psikotes", nil), 403, "recruiter")
	expectCode(t, hr.do("GET", "/exam-attempts/"+idOf(st2, "id")+"/psikotes", nil), 409, "not_finalized", "belum selesai")

	if k := hr.do("GET", "/exam-schedules/"+sid+"/monitor", nil).Body["testKind"]; k != "ketelitian" {
		t.Fatalf("monitor testKind = %v", k)
	}
	if k := hr.do("GET", "/exam-schedules/"+e.scheduleID()+"/monitor", nil).Body["testKind"]; k != "" {
		t.Fatalf("paket biasa testKind = %v", k)
	}
	// Rilis: skor 96 >= 75 memindahkan lamaran ke interview seperti ujian biasa.
	expect(t, hr.do("POST", "/exam-schedules/"+sid+"/release", nil), 200, "rilis")
	e.worker.Drain(context.Background())
	if st := e.scalar(`SELECT stage_key FROM job_applications WHERE id = $1`, app1); st != "interview" {
		t.Fatalf("tahap setelah rilis = %v", st)
	}
}

// Jejak waktu simpan yang tidak wajar membuat hasil wajib ditinjau: skor tetap dihitung, tetapi rilis tidak memindahkan lamaran.
func TestKetelitianFlagsRequireReview(t *testing.T) {
	e := newEnv(t)
	hr, sid := e.ketelitianPackage("tes-dasar", 20, 60, 5, 0)
	c, inv := e.invited(hr, sid, "teliti3@contoh.test", "3201014507997003")
	app := e.scalarText(`SELECT application_id::text FROM exam_participants WHERE id = $1`, inv)
	st := c.do("POST", "/exam-invitations/"+inv+"/start", nil)
	att := idOf(st, "id")
	pages := kPages(t, st)
	expect(t, save(c, att, "kt-flag-0001", marksAns(pages[0].item, 0, pages[0].keys), marksAns(pages[1].item, 0, pages[1].keys)), 200, "simpan")
	// Halaman 1 seolah diterima 5 menit sebelumnya: rentang 300 detik > 60 + 30.
	if _, err := e.pool.Exec(context.Background(), `UPDATE exam_answers SET updated_at = updated_at - interval '5 minutes' WHERE item_id = $1`, pages[0].item); err != nil {
		t.Fatal(err)
	}
	rev := int(c.do("GET", "/exam-attempts/"+att, nil).Body["revision"].(float64))
	expect(t, c.do("POST", "/exam-attempts/"+att+"/submit", map[string]any{"expectedRevision": rev}, "Idempotency-Key", "teliti-submit-3"), 200, "kirim")
	if v := e.scalar(`SELECT review_required AND score = 100 AND metrics->'flags'->0->>'code' = 'duration_exceeded' FROM exam_results WHERE attempt_id = $1`, att); v != true {
		t.Fatal("tanda durasi tidak membuat hasil wajib ditinjau")
	}
	expect(t, hr.do("POST", "/exam-schedules/"+sid+"/release", nil), 200, "rilis")
	e.worker.Drain(context.Background())
	if st := e.scalar(`SELECT stage_key FROM job_applications WHERE id = $1`, app); st != "ujian" {
		t.Fatalf("hasil bertanda dipindahkan otomatis ke %v", st)
	}
	// Kraepelin juga dilayani endpoint generik.
	khr, ksid := e.kraepelinPackage("psikotes-k", map[string]any{"columns": 5, "rows": 10, "secondsPerColumn": 10})
	kc, kinv := e.invited(khr, ksid, "teliti4@contoh.test", "3201014507997004")
	kst := kc.do("POST", "/exam-invitations/"+kinv+"/start", nil)
	krev := int(kst.Body["revision"].(float64))
	expect(t, kc.do("POST", "/exam-attempts/"+idOf(kst, "id")+"/submit", map[string]any{"expectedRevision": krev}, "Idempotency-Key", "teliti-submit-4"), 200, "kirim kraepelin")
	if r := khr.do("GET", "/exam-attempts/"+idOf(kst, "id")+"/psikotes", nil); r.Status != 200 || r.Body["kind"] != "kraepelin" || r.Body["reviewRequired"] != true {
		t.Fatalf("endpoint generik untuk kraepelin: %s", r.Raw)
	}
}
