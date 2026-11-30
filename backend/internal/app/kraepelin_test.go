package app

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// Paket 6: psikotes Kraepelin/Pauli digital di atas protokol ujian yang sama.

func (e *env) scalarText(sql string, args ...any) string {
	e.t.Helper()
	var s string
	if err := e.pool.QueryRow(context.Background(), sql, args...).Scan(&s); err != nil {
		e.t.Fatalf("query %q: %v", sql, err)
	}
	return s
}

// kraepelinPackage membuat bank, soal Kraepelin, dan versi paket lewat API examiner, lalu jadwal lewat HR.
func (e *env) kraepelinPackage(key string, cfg map[string]any) (hr *client, sid string) {
	e.t.Helper()
	ex := e.client().mustLogin("penguji@arunika.example")
	bank := ex.do("POST", "/exam-banks", map[string]any{"name": "Psikotes " + key, "category": "Psikotes"})
	expect(e.t, bank, 201, "buat bank")
	body := map[string]any{"stem": "Jumlahkan dua angka berurutan dan tulis angka terakhirnya."}
	for k, v := range cfg {
		body[k] = v
	}
	qv := ex.do("POST", "/exam-banks/"+idOf(bank, "id")+"/kraepelin", body)
	expect(e.t, qv, 201, "soal kraepelin")
	pub := ex.do("POST", "/exam-packages/"+key+"/versions", map[string]any{"name": "Kraepelin " + key, "questionVersionIds": []string{idOf(qv, "id")},
		"durationMinutes": 10, "passScore": 0, "shuffleItems": true, "shuffleOptions": true})
	expect(e.t, pub, 201, "terbit paket kraepelin")
	hr = e.client().mustLogin("hr.ops@arunika.example")
	r := hr.do("POST", "/exam-schedules", map[string]any{"packageKey": key, "name": "Psikotes " + key,
		"opensAt": time.Now().Add(-time.Hour).UTC(), "closesAt": time.Now().Add(48 * time.Hour).UTC()})
	expect(e.t, r, 201, "jadwal kraepelin")
	return hr, idOf(r, "id")
}

type kColumn struct{ item, digits string }

func kColumns(t *testing.T, st resp) []kColumn {
	t.Helper()
	var out []kColumn
	for i, raw := range st.Body["items"].([]any) {
		it := raw.(map[string]any)
		k, ok := it["kraepelin"].(map[string]any)
		if !ok || it["kind"] != "kraepelin" {
			t.Fatalf("butir %d bukan kolom kraepelin: %v", i, it)
		}
		if int(k["column"].(float64)) != i+1 || int(it["number"].(float64)) != i+1 {
			t.Fatalf("urutan kolom berubah walau shuffleItems=true: posisi %d kolom %v", i, k["column"])
		}
		out = append(out, kColumn{it["itemId"].(string), k["digits"].(string)})
	}
	return out
}

// answerKey dihitung ulang secara independen dari deret yang diterima peserta.
func answerKey(digits string) string {
	var b strings.Builder
	for i := 0; i+1 < len(digits); i++ {
		b.WriteByte('0' + (digits[i]-'0'+digits[i+1]-'0')%10)
	}
	return b.String()
}

func digitsAns(item string, base int, d string) map[string]any {
	return map[string]any{"itemId": item, "baseRevision": base, "value": map[string]any{"digits": d}}
}

func TestKraepelinBankAndPackageRules(t *testing.T) {
	e := newEnv(t)
	ex := e.client().mustLogin("penguji@arunika.example")
	bank := idOf(ex.do("POST", "/exam-banks", map[string]any{"name": "Psikotes", "category": "Psikotes"}), "id")
	bad := ex.do("POST", "/exam-banks/"+bank+"/kraepelin", map[string]any{"stem": "", "columns": 2, "rows": 100, "secondsPerColumn": 5})
	expect(t, bad, 422, "konfigurasi di luar batas")
	for _, f := range []string{"stem", "columns", "rows", "secondsPerColumn"} {
		if !strings.Contains(string(bad.Raw), `"`+f+`"`) {
			t.Fatalf("galat %s tidak dilaporkan: %s", f, bad.Raw)
		}
	}
	rec := e.client().mustLogin("rekruter.ops@arunika.example")
	expect(t, rec.do("POST", "/exam-banks/"+bank+"/kraepelin", map[string]any{"stem": "x", "columns": 5, "rows": 10, "secondsPerColumn": 10}), 403, "recruiter tanpa exams.manage")

	qv := ex.do("POST", "/exam-banks/"+bank+"/kraepelin", map[string]any{"stem": "Instruksi", "columns": 40, "rows": 30, "secondsPerColumn": 15})
	expect(t, qv, 201, "soal kraepelin")
	if e.count(`SELECT count(*) FROM audit_logs WHERE action = 'exam.question_kraepelin'`) != 1 {
		t.Fatal("pembuatan soal kraepelin tidak diaudit")
	}
	var cfg map[string]int
	if err := json.Unmarshal([]byte(e.scalarText(`SELECT config::text FROM question_versions WHERE id = $1`, idOf(qv, "id"))), &cfg); err != nil || cfg["columns"] != 40 || cfg["rows"] != 30 || cfg["secondsPerColumn"] != 15 {
		t.Fatalf("konfigurasi tersimpan: %v %v", cfg, err)
	}
	// Muncul di bank sebagai jenis kraepelin beserta konfigurasinya.
	qs := ex.do("GET", "/exam-banks/"+bank+"/questions", nil)
	if q := qs.Body["questions"].([]any)[0].(map[string]any); q["kind"] != "kraepelin" || q["config"].(map[string]any)["columns"].(float64) != 40 {
		t.Fatalf("daftar bank: %s", qs.Raw)
	}

	other := e.scalarText(`SELECT id::text FROM question_versions WHERE kind = 'single' LIMIT 1`)
	pub := func(ids []string, minutes int) resp {
		return ex.do("POST", "/exam-packages/psikotes-k/versions", map[string]any{"name": "Kraepelin", "questionVersionIds": ids, "durationMinutes": minutes, "passScore": 0})
	}
	r := pub([]string{idOf(qv, "id"), other}, 60)
	expect(t, r, 422, "paket campuran")
	if !strings.Contains(string(r.Raw), "hanya boleh berisi satu soal Kraepelin") {
		t.Fatalf("pesan paket campuran: %s", r.Raw)
	}
	// 40 x 15 detik + 3 menit persiapan = 13 menit.
	r = pub([]string{idOf(qv, "id")}, 12)
	expect(t, r, 422, "durasi kurang")
	if !strings.Contains(string(r.Raw), "minimal 13 menit") {
		t.Fatalf("pesan durasi: %s", r.Raw)
	}
	expect(t, pub([]string{idOf(qv, "id")}, 13), 201, "durasi pas")
	if e.count(`SELECT count(*) FROM exam_packages WHERE key = 'psikotes-k'`) != 1 {
		t.Fatal("paket tidak dibuat")
	}
}

func TestKraepelinAttemptScoringAndReview(t *testing.T) {
	e := newEnv(t)
	hr, sid := e.kraepelinPackage("psikotes-k", map[string]any{"columns": 5, "rows": 10, "secondsPerColumn": 10})
	c1, inv1 := e.invited(hr, sid, "kraepelin1@contoh.test", "3201014507996001")
	c2, inv2 := e.invited(hr, sid, "kraepelin2@contoh.test", "3201014507996002")

	st := c1.do("POST", "/exam-invitations/"+inv1+"/start", nil)
	expect(t, st, 201, "mulai kraepelin")
	att := idOf(st, "id")
	cols := kColumns(t, st)
	if len(cols) != 5 {
		t.Fatalf("jumlah kolom = %d", len(cols))
	}
	for _, leak := range []string{"seed", "answerKey", "answer_key", "weight", "rubric"} {
		if strings.Contains(string(st.Raw), leak) {
			t.Fatalf("DTO kraepelin membocorkan %q", leak)
		}
	}
	for _, col := range cols {
		if len(col.digits) != 11 || strings.ContainsAny(col.digits, "0") {
			t.Fatalf("deret kolom tidak valid: %q", col.digits)
		}
	}
	// Resume mengembalikan deret yang sama (dibangkitkan ulang dari seed, tidak disimpan).
	again := kColumns(t, c1.do("GET", "/exam-attempts/"+att, nil))
	for i := range cols {
		if again[i] != cols[i] {
			t.Fatalf("kolom %d berubah setelah resume", i+1)
		}
	}
	// Peserta lain dalam sesi yang sama mendapat deret berbeda (UAT-39).
	st2 := c2.do("POST", "/exam-invitations/"+inv2+"/start", nil)
	expect(t, st2, 201, "mulai peserta 2")
	if kColumns(t, st2)[0].digits == cols[0].digits {
		t.Fatal("dua peserta mendapat deret kolom 1 yang sama")
	}

	// Validasi jawaban kolom.
	expect(t, save(c1, att, "k-bad-0001", digitsAns(cols[0].item, 0, "12a")), 422, "huruf dalam jawaban")
	expect(t, save(c1, att, "k-bad-0002", digitsAns(cols[0].item, 0, strings.Repeat("1", 11))), 422, "lebih dari jumlah baris")
	expect(t, save(c1, att, "k-bad-0003", ans(cols[0].item, 0, []string{"x"}, nil)), 422, "pilihan pada kolom kraepelin")

	// Kolom 1: 10 benar. Kolom 2: 6 dijawab, 2 salah. Kolom 3: 8 benar (disimpan bertahap: revisi naik). Kolom 4-5 kosong.
	k1, k2, k3 := answerKey(cols[0].digits), answerKey(cols[1].digits), answerKey(cols[2].digits)
	flip := func(b byte) string { return string('0' + (b-'0'+1)%10) }
	col2 := k2[:4] + flip(k2[4]) + flip(k2[5])
	expect(t, save(c1, att, "k-save-0001", digitsAns(cols[0].item, 0, k1), digitsAns(cols[1].item, 0, col2)), 200, "simpan kolom 1-2")
	expect(t, save(c1, att, "k-save-0002", digitsAns(cols[2].item, 0, k3[:5])), 200, "simpan kolom 3 sebagian")
	expect(t, save(c1, att, "k-save-0003", digitsAns(cols[2].item, 1, k3[:8])), 200, "simpan kolom 3 lanjut")
	// Retry dengan opId sama mengembalikan ACK yang sama.
	expect(t, save(c1, att, "k-save-0003", digitsAns(cols[2].item, 1, k3[:8])), 200, "retry simpan")

	// Sebelum selesai: hasil belum tersedia.
	expectCode(t, hr.do("GET", "/exam-attempts/"+att+"/kraepelin", nil), 409, "not_finalized", "hasil sebelum selesai")

	rev := int(c1.do("GET", "/exam-attempts/"+att, nil).Body["revision"].(float64))
	sub := c1.do("POST", "/exam-attempts/"+att+"/submit", map[string]any{"expectedRevision": rev}, "Idempotency-Key", "kraepelin-submit-1")
	expect(t, sub, 200, "kirim")
	if sub.Body["answered"].(float64) != 3 || sub.Body["total"].(float64) != 5 {
		t.Fatalf("receipt: %s", sub.Raw)
	}

	// Hasil: tanpa skor dan tanpa lulus otomatis, wajib ditinjau, metrik sesuai hitungan independen.
	if v := e.scalar(`SELECT score FROM exam_results WHERE attempt_id = $1`, att); v != nil {
		t.Fatalf("skor kraepelin harus NULL, dapat %v", v)
	}
	if v := e.scalar(`SELECT passed FROM exam_results WHERE attempt_id = $1`, att); v != nil {
		t.Fatalf("passed kraepelin harus NULL, dapat %v", v)
	}
	if v := e.scalar(`SELECT review_required AND status = 'graded' AND earned = 22 AND max_points = 50 FROM exam_results WHERE attempt_id = $1`, att); v != true {
		t.Fatalf("hasil kraepelin tidak sesuai (review_required, graded, 22/50)")
	}

	res := hr.do("GET", "/exam-attempts/"+att+"/kraepelin", nil)
	expect(t, res, 200, "hasil kraepelin HR")
	if strings.Contains(string(res.Raw), "Peserta Uji") || strings.Contains(string(res.Raw), "kraepelin1@") {
		t.Fatalf("hasil kraepelin membocorkan identitas: %s", res.Raw)
	}
	m := res.Body["metrics"].(map[string]any)
	// Dijawab 10+6+8 = 24, benar 10+4+8 = 22, salah 2. Kecepatan 24/5 = 4,8. Keajegan 10-0 = 10.
	for k, want := range map[string]float64{"totalAnswered": 24, "totalCorrect": 22, "totalWrong": 2, "speed": 4.8, "stability": 10, "accuracy": 91.67, "highest": 10, "lowest": 0} {
		if got := m[k].(float64); got != want {
			t.Fatalf("metrik %s = %v, ingin %v", k, got, want)
		}
	}
	// Kemiringan regresi kolom 1..5 vs (10,6,8,0,0): Sxy = -26, Sxx = 10, jadi -2,6; intercept 4,8 + 2,6 x 3 = 12,6.
	if m["endurance"].(float64) != -2.6 || m["trendIntercept"].(float64) != 12.6 {
		t.Fatalf("ketahanan = %v intercept %v, ingin -2.6 dan 12.6", m["endurance"], m["trendIntercept"])
	}
	per := m["perColumn"].([]any)
	if c := per[1].(map[string]any); c["answered"].(float64) != 6 || c["wrong"].(float64) != 2 {
		t.Fatalf("kolom 2: %v", c)
	}
	if _, ok := per[3].(map[string]any)["savedAt"]; ok {
		t.Fatal("kolom kosong tidak boleh punya savedAt")
	}

	// Akses: examiner (exams.grade) boleh; recruiter tidak; ujian non-kraepelin 404.
	expect(t, e.client().mustLogin("penguji@arunika.example").do("GET", "/exam-attempts/"+att+"/kraepelin", nil), 200, "examiner")
	expect(t, e.client().mustLogin("rekruter.ops@arunika.example").do("GET", "/exam-attempts/"+att+"/kraepelin", nil), 403, "recruiter")
	plain := e.startExam("biasa@contoh.test", "3201014507996003")
	rev = int(plain.c.do("GET", "/exam-attempts/"+plain.attempt, nil).Body["revision"].(float64))
	expect(t, plain.c.do("POST", "/exam-attempts/"+plain.attempt+"/submit", map[string]any{"expectedRevision": rev}, "Idempotency-Key", "biasa-submit-1"), 200, "kirim ujian biasa")
	expect(t, hr.do("GET", "/exam-attempts/"+plain.attempt+"/kraepelin", nil), 404, "ujian bukan kraepelin")
	expect(t, hr.do("GET", "/exam-attempts/00000000-0000-0000-0000-000000000000/kraepelin", nil), 404, "attempt tidak ada")

	// Monitoring menandai hasil yang perlu ditinjau.
	mon := hr.do("GET", "/exam-schedules/"+sid+"/monitor", nil)
	found := false
	for _, p := range mon.Body["participants"].([]any) {
		if pm := p.(map[string]any); pm["attemptId"] == att {
			found = pm["reviewRequired"] == true
		}
	}
	if !found {
		t.Fatalf("monitor tidak menandai reviewRequired: %s", mon.Raw)
	}
}

// Rilis hasil Kraepelin: kandidat diberi tahu, tetapi tahap lamaran tidak dipindahkan otomatis, juga ketika kunci paket
// cocok dengan tahap ujian workflow yang memiliki edge default "di bawah ambang -> ditolak".
func TestKraepelinReleaseDoesNotMoveApplication(t *testing.T) {
	e := newEnv(t)
	hr, sid := e.kraepelinPackage("tes-dasar", map[string]any{"columns": 5, "rows": 10, "secondsPerColumn": 10})
	c, inv := e.invited(hr, sid, "kraepelin3@contoh.test", "3201014507996004")
	app := e.scalarText(`SELECT application_id::text FROM exam_participants WHERE id = $1`, inv)
	st := c.do("POST", "/exam-invitations/"+inv+"/start", nil)
	expect(t, st, 201, "mulai")
	att := idOf(st, "id")
	cols := kColumns(t, st)
	expect(t, save(c, att, "k-rel-0001", digitsAns(cols[0].item, 0, answerKey(cols[0].digits))), 200, "simpan")
	rev := int(c.do("GET", "/exam-attempts/"+att, nil).Body["revision"].(float64))
	expect(t, c.do("POST", "/exam-attempts/"+att+"/submit", map[string]any{"expectedRevision": rev}, "Idempotency-Key", "kraepelin-submit-3"), 200, "kirim")

	rel := hr.do("POST", "/exam-schedules/"+sid+"/release", nil)
	expect(t, rel, 200, "rilis")
	if rel.Body["released"].(float64) != 1 {
		t.Fatalf("dirilis: %s", rel.Raw)
	}
	e.worker.Drain(context.Background())
	if st := e.scalar(`SELECT stage_key || '/' || status FROM job_applications WHERE id = $1`, app); st != "ujian/active" {
		t.Fatalf("lamaran dipindahkan otomatis setelah rilis kraepelin: %v", st)
	}
	if n := e.count(`SELECT count(*) FROM transition_history WHERE application_id = $1 AND trigger = 'event'`, app); n != 0 {
		t.Fatalf("transisi event = %d, ingin 0", n)
	}
	if n := e.count(`SELECT count(*) FROM notifications WHERE template_key = 'result_released'`); n != 1 {
		t.Fatalf("notifikasi rilis = %d, ingin 1", n)
	}
	if v := e.scalar(`SELECT (payload->>'reviewRequired')::boolean AND (payload->>'pendingManual')::boolean FROM outbox WHERE topic = 'exam.result_released'`); v != true {
		t.Fatal("payload rilis tidak menandai reviewRequired/pendingManual")
	}
	if e.scalar(`SELECT status FROM exam_results WHERE attempt_id = $1`, att) != "released" {
		t.Fatal("hasil tidak berstatus released")
	}
}

// Waktu habis tanpa kirim: worker expiry memfinalisasi dan menghitung metrik dari jawaban committed.
func TestKraepelinExpiryComputesMetrics(t *testing.T) {
	e := newEnv(t)
	hr, sid := e.kraepelinPackage("psikotes-exp", map[string]any{"columns": 5, "rows": 10, "secondsPerColumn": 10})
	c, inv := e.invited(hr, sid, "kraepelin4@contoh.test", "3201014507996005")
	st := c.do("POST", "/exam-invitations/"+inv+"/start", nil)
	att := idOf(st, "id")
	cols := kColumns(t, st)
	expect(t, save(c, att, "k-exp-0001", digitsAns(cols[0].item, 0, answerKey(cols[0].digits)[:7])), 200, "simpan")
	if _, err := e.pool.Exec(context.Background(), `UPDATE exam_attempts SET deadline_at = now() - interval '1 second', started_at = now() - interval '1 hour' WHERE id = $1`, att); err != nil {
		t.Fatal(err)
	}
	if n := ExpireDue(context.Background(), e.pool); n != 1 {
		t.Fatalf("expiry memfinalisasi %d", n)
	}
	if v := e.scalar(`SELECT review_required AND (metrics->>'totalCorrect')::int = 7 FROM exam_results WHERE attempt_id = $1`, att); v != true {
		t.Fatal("metrik setelah expiry tidak sesuai")
	}
	expectCode(t, save(c, att, "k-exp-0002", digitsAns(cols[1].item, 0, "1")), 409, "attempt_finalized", "simpan setelah expiry")
}
