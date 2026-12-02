package app

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"ats/internal/workflow"
)

// Pekerjaan 1-4: Assessment Battery dan generator soal per kelompok.

// batteryStage menerbitkan versi baru workflow standar dengan tahap Ujian memakai kunci battery.
func (e *env) batteryStage(key string) {
	e.t.Helper()
	admin := e.client().mustLogin("admin@arunika.example")
	wfID := e.scalarText(`SELECT id::text FROM workflows WHERE key = 'standar'`)
	wf := admin.do("GET", "/workflows/"+wfID, nil)
	var def workflow.Definition
	b, _ := json.Marshal(wf.Body["draft"])
	_ = json.Unmarshal(b, &def)
	for i := range def.Stages {
		if def.Stages[i].Type == "assessment" {
			def.Stages[i].AssessmentKey = key
		}
	}
	s := admin.do("PUT", "/workflows/"+wfID+"/draft", map[string]any{"name": "Rekrutmen Standar", "definition": def, "draftRevision": wf.Body["draftRevision"]})
	expect(e.t, s, 200, "simpan draft battery")
	expect(e.t, admin.do("POST", "/workflows/"+wfID+"/publish", map[string]any{"draftRevision": s.Body["draftRevision"]}), 201, "terbit workflow battery")
}

const logikaCSV = "jenis;pertanyaan;opsi;kunci;bobot;rubrik;dimensi;pasangan;kelompok\n" +
	"tunggal;Mudah 1;A|B;A;1;;;;Mudah\n" +
	"tunggal;Mudah 2;A|B;A;1;;;;Mudah\n" +
	"tunggal;Mudah 3;A|B;A;1;;;;Mudah\n" +
	"tunggal;Sulit 1;A|B;B;1;;;;Sulit\n" +
	"tunggal;Sulit 2;A|B;B;1;;;;Sulit\n"

func TestBatteryEndToEnd(t *testing.T) {
	e := newEnv(t)
	hr, sidK := e.kraepelinPackage("kr-op", map[string]any{"columns": 5, "rows": 10, "secondsPerColumn": 10})
	_, sidT := e.ketelitianPackage("teliti-op", 20, 60, 5, 0)

	// Paket Logika dengan generator: ambil 2 dari Mudah dan 1 dari Sulit per peserta.
	ex := e.client().mustLogin("penguji@arunika.example")
	bank := idOf(ex.do("POST", "/exam-banks", map[string]any{"name": "Logika", "category": "Logika"}), "id")
	pv := ex.do("POST", "/exam-banks/"+bank+"/import/preview", map[string]any{"content": logikaCSV})
	expect(t, ex.do("POST", "/exam-banks/"+bank+"/import", map[string]any{"content": logikaCSV, "digest": pv.Body["digest"]}), 201, "impor logika")
	var ids []string
	for _, q := range ex.do("GET", "/exam-banks/"+bank+"/questions", nil).Body["questions"].([]any) {
		ids = append(ids, q.(map[string]any)["versionId"].(string))
	}
	pub := func(rules []map[string]any) resp {
		return ex.do("POST", "/exam-packages/logika-op/versions", map[string]any{"name": "Logika Operator", "questionVersionIds": ids, "durationMinutes": 10,
			"passScore": 0, "shuffleItems": true, "drawRules": rules})
	}
	expectCode(t, pub([]map[string]any{{"group": "Sulit", "count": 3}}), 422, "validation_failed", "kelompok kurang soal")
	expectCode(t, pub([]map[string]any{{"group": "Mudah", "count": 1}, {"group": "Mudah", "count": 1}}), 422, "validation_failed", "kelompok ganda")
	expect(t, pub([]map[string]any{{"group": "Mudah", "count": 2}, {"group": "Sulit", "count": 1}}), 201, "paket logika generator")
	sidL := idOf(hr.do("POST", "/exam-schedules", map[string]any{"packageKey": "logika-op", "name": "Logika",
		"opensAt": time.Now().Add(-time.Hour).UTC(), "closesAt": time.Now().Add(48 * time.Hour).UTC()}), "id")

	// Battery: validasi lalu terbit.
	comps := []map[string]any{{"packageKey": "kr-op", "weight": 1, "cutoff": 60}, {"packageKey": "teliti-op", "weight": 2, "cutoff": 50}, {"packageKey": "logika-op", "weight": 1, "cutoff": 0}}
	batt := func(key string, cs []map[string]any) resp {
		return hr.do("POST", "/batteries/"+key+"/versions", map[string]any{"name": "Battery Operator", "track": "OPERATOR", "components": cs, "passScore": 60})
	}
	expectCode(t, batt("battery-op", []map[string]any{{"packageKey": "tidak-ada", "weight": 1, "cutoff": 0}}), 422, "validation_failed", "paket tidak ada")
	expectCode(t, batt("tes-dasar", comps), 422, "validation_failed", "kunci sama dengan paket")
	expect(t, e.client().mustLogin("rekruter.ops@arunika.example").do("POST", "/batteries/battery-op/versions", map[string]any{"name": "X", "components": comps, "passScore": 60}), 403, "recruiter")
	expect(t, batt("battery-op", comps), 201, "terbit battery")
	if n := len(hr.do("GET", "/batteries", nil).Body["items"].([]any)); n != 1 {
		t.Fatalf("daftar battery = %d", n)
	}
	e.batteryStage("battery-op")

	// Satu lamaran diundang ke tiga subtes.
	app := e.appAtExam("battery1@contoh.test", "3201014507999101")
	for _, sid := range []string{sidK, sidT, sidL} {
		r := hr.do("POST", "/exam-schedules/"+sid+"/invitations", map[string]any{"applicationIds": []string{app.String()}})
		if r.Body["results"].([]any)[0].(map[string]any)["outcome"] != "invited" {
			t.Fatalf("undang: %s", r.Raw)
		}
	}
	c := e.client().mustLogin("battery1@contoh.test")
	start := func(sid string) resp {
		inv := e.scalarText(`SELECT id::text FROM exam_participants WHERE schedule_id = $1 AND application_id = $2`, sid, app)
		st := c.do("POST", "/exam-invitations/"+inv+"/start", nil)
		expect(t, st, 201, "mulai "+sid)
		return st
	}
	submit := func(att, key string) {
		rev := int(c.do("GET", "/exam-attempts/"+att, nil).Body["revision"].(float64))
		expect(t, c.do("POST", "/exam-attempts/"+att+"/submit", map[string]any{"expectedRevision": rev}, "Idempotency-Key", key), 200, "kirim "+key)
	}

	// Logika: 3 soal (2 Mudah + 1 Sulit) dari 5; semua dijawab benar.
	stL := start(sidL)
	attL := idOf(stL, "id")
	if n := len(stL.Body["items"].([]any)); n != 3 {
		t.Fatalf("soal logika diambil %d, ingin 3", n)
	}
	if g := e.scalarText(`SELECT string_agg(qv.config->>'group', ',' ORDER BY qv.config->>'group') FROM attempt_items ai JOIN question_versions qv ON qv.id = ai.question_version_id WHERE ai.attempt_id = $1`, attL); g != "Mudah,Mudah,Sulit" {
		t.Fatalf("komposisi kelompok = %s", g)
	}
	var la []map[string]any
	for id, it := range e.oracle(attL) {
		la = append(la, ans(id, 0, it.Correct, nil))
	}
	expect(t, save(c, attL, "bt-logika-01", la...), 200, "simpan logika")
	submit(attL, "bt-logika-submit")

	// Ketelitian: semua benar (skor 100). Kraepelin: kolom 1 saja.
	stT := start(sidT)
	attT := idOf(stT, "id")
	var ta []map[string]any
	for _, p := range kPages(t, stT) {
		ta = append(ta, marksAns(p.item, 0, p.keys))
	}
	expect(t, save(c, attT, "bt-teliti-01", ta...), 200, "simpan ketelitian")
	submit(attT, "bt-teliti-submit")
	stK := start(sidK)
	attK := idOf(stK, "id")
	cols := kColumns(t, stK)
	expect(t, save(c, attK, "bt-kraep-01", digitsAns(cols[0].item, 0, answerKey(cols[0].digits))), 200, "simpan kraepelin")
	submit(attK, "bt-kraep-submit")

	// Rilis semua subtes: battery belum dihitung karena Kraepelin belum diberi nilai tinjauan.
	for _, sid := range []string{sidT, sidL, sidK} {
		expect(t, hr.do("POST", "/exam-schedules/"+sid+"/release", nil), 200, "rilis")
	}
	e.worker.Drain(context.Background())
	if n := e.count(`SELECT count(*) FROM battery_results`); n != 0 {
		t.Fatalf("battery dihitung sebelum nilai tinjauan: %d", n)
	}
	if st := e.scalar(`SELECT stage_key FROM job_applications WHERE id = $1`, app); st != "ujian" {
		t.Fatalf("lamaran pindah sebelum battery lengkap: %v", st)
	}

	// Nilai tinjauan: akses, validasi, dan hanya untuk hasil wajib ditinjau.
	expect(t, e.client().mustLogin("rekruter.ops@arunika.example").do("POST", "/exam-attempts/"+attK+"/review-score", map[string]any{"category": "baik"}), 403, "recruiter")
	expectCode(t, hr.do("POST", "/exam-attempts/"+attK+"/review-score", map[string]any{"category": "luar-biasa"}), 422, "validation_failed", "kategori tak dikenal")
	expectCode(t, hr.do("POST", "/exam-attempts/"+attT+"/review-score", map[string]any{"category": "baik"}), 409, "not_review_required", "hasil otomatis")
	expect(t, hr.do("POST", "/exam-attempts/"+attK+"/review-score", map[string]any{"category": "baik"}), 200, "nilai tinjauan")

	// Battery: (80 x 1 + 100 x 2 + 100 x 1) / 4 = 95, lulus; workflow memindahkan lamaran ke interview sekali.
	if v := e.scalar(`SELECT score = 95 AND passed FROM battery_results WHERE application_id = $1`, app); v != true {
		t.Fatal("hasil battery tidak 95/lulus")
	}
	e.worker.Drain(context.Background())
	if st := e.scalar(`SELECT stage_key FROM job_applications WHERE id = $1`, app); st != "interview" {
		t.Fatalf("tahap setelah battery = %v", st)
	}
	// Nilai tinjauan diubah: tercatat di audit, hasil battery tidak berubah, tidak ada transisi kedua.
	expect(t, hr.do("POST", "/exam-attempts/"+attK+"/review-score", map[string]any{"category": "kurang"}), 200, "ubah nilai tinjauan")
	e.worker.Drain(context.Background())
	if n := e.count(`SELECT count(*) FROM battery_results`); n != 1 {
		t.Fatalf("hasil battery = %d", n)
	}
	if n := e.count(`SELECT count(*) FROM transition_history WHERE application_id = $1 AND trigger = 'event'`, app); n != 1 {
		t.Fatalf("transisi event = %d", n)
	}
	if v := e.scalar(`SELECT detail->>'previous_category' = 'baik' FROM audit_logs WHERE action = 'exam.review_score' ORDER BY id DESC LIMIT 1`); v != true {
		t.Fatal("audit nilai tinjauan tidak menyimpan nilai lama")
	}
	if _, err := e.pool.Exec(context.Background(), `UPDATE battery_results SET score = 1`); err == nil {
		t.Fatal("hasil battery dapat diubah")
	}
	res := hr.do("GET", "/batteries/battery-op/results", nil)
	expect(t, res, 200, "hasil battery")
	items := res.Body["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["score"].(float64) != 95 || len(items[0].(map[string]any)["components"].([]any)) != 3 {
		t.Fatalf("daftar hasil battery: %s", res.Raw)
	}
	if k := hr.do("GET", "/exam-attempts/"+attK+"/psikotes", nil); k.Body["manualCategory"] != "kurang" || k.Body["manualScore"].(float64) != 40 {
		t.Fatalf("nilai tinjauan di hasil psikotes: %s", k.Raw)
	}
	// HR TI tidak melihat hasil lamaran unit OPS.
	if n := len(e.client().mustLogin("hr.ti@arunika.example").do("GET", "/batteries/battery-op/results", nil).Body["items"].([]any)); n != 0 {
		t.Fatalf("HR TI melihat %d hasil di luar scope", n)
	}
}

// Peserta lain mendapat sampel soal berbeda dari kumpulan yang sama.
func TestDrawDiffersBetweenParticipants(t *testing.T) {
	e := newEnv(t)
	ex := e.client().mustLogin("penguji@arunika.example")
	bank := idOf(ex.do("POST", "/exam-banks", map[string]any{"name": "Logika", "category": "Logika"}), "id")
	csv := "jenis;pertanyaan;opsi;kunci;bobot;rubrik;dimensi;pasangan;kelompok\n"
	for i := 1; i <= 12; i++ {
		csv += "tunggal;Soal " + string(rune('A'+i)) + ";A|B;A;1;;;;Umum\n"
	}
	pv := ex.do("POST", "/exam-banks/"+bank+"/import/preview", map[string]any{"content": csv})
	expect(t, ex.do("POST", "/exam-banks/"+bank+"/import", map[string]any{"content": csv, "digest": pv.Body["digest"]}), 201, "impor")
	var ids []string
	for _, q := range ex.do("GET", "/exam-banks/"+bank+"/questions", nil).Body["questions"].([]any) {
		ids = append(ids, q.(map[string]any)["versionId"].(string))
	}
	expect(t, ex.do("POST", "/exam-packages/acak/versions", map[string]any{"name": "Acak", "questionVersionIds": ids, "durationMinutes": 10, "passScore": 0,
		"drawRules": []map[string]any{{"group": "Umum", "count": 4}}}), 201, "paket")
	hr := e.client().mustLogin("hr.ops@arunika.example")
	sid := idOf(hr.do("POST", "/exam-schedules", map[string]any{"packageKey": "acak", "name": "Acak",
		"opensAt": time.Now().Add(-time.Hour).UTC(), "closesAt": time.Now().Add(48 * time.Hour).UTC()}), "id")
	sets := map[string]bool{}
	for i, nik := range []string{"3201014507999201", "3201014507999202", "3201014507999203"} {
		c, inv := e.invited(hr, sid, "acak"+string(rune('1'+i))+"@contoh.test", nik)
		att := idOf(c.do("POST", "/exam-invitations/"+inv+"/start", nil), "id")
		sets[e.scalarText(`SELECT string_agg(question_version_id::text, ',' ORDER BY question_version_id) FROM attempt_items WHERE attempt_id = $1`, att)] = true
		if n := e.count(`SELECT count(*) FROM attempt_items WHERE attempt_id = $1`, att); n != 4 {
			t.Fatalf("soal peserta %d = %d", i, n)
		}
	}
	if len(sets) < 2 {
		t.Fatal("tiga peserta mendapat kumpulan soal yang sama persis")
	}
}
