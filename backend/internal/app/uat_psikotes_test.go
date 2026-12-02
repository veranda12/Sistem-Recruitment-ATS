package app

import (
	"strings"
	"testing"
)

// UAT pekerjaan 1 (jalur Assessment): skenario positif dan negatif dari sudut pengguna, lewat API sungguhan dengan DB riil.
// Nomor kasus (UAT-xxx) mengikuti docs/handover/uat-assessment.md. Bagian ini: Ketelitian, Kraepelin, Sikap, nilai tinjauan.

type uatAttempt struct {
	c   *client
	inv string
	st  resp
	att string
}

// uatEnv: lingkungan UAT dengan kuota limiter dilonggarkan (sama seperti E2E) karena skenario banyak login dari satu IP.
func uatEnv(t *testing.T) *env {
	t.Helper()
	e := newEnv(t)
	e.cfg.RateLimitScale = 50
	e.rebuildServer()
	return e
}

// uatStart: kandidat diundang dan memulai ujian (201).
func (e *env) uatStart(hr *client, sid, email, nik string) uatAttempt {
	e.t.Helper()
	c, inv := e.invited(hr, sid, email, nik)
	st := c.do("POST", "/exam-invitations/"+inv+"/start", nil)
	expect(e.t, st, 201, "mulai "+email)
	return uatAttempt{c: c, inv: inv, st: st, att: idOf(st, "id")}
}

func (a uatAttempt) submit(t *testing.T, key string) resp {
	t.Helper()
	rev := int(a.c.do("GET", "/exam-attempts/"+a.att, nil).Body["revision"].(float64))
	return a.c.do("POST", "/exam-attempts/"+a.att+"/submit", map[string]any{"expectedRevision": rev}, "Idempotency-Key", key)
}

func TestUATKetelitian(t *testing.T) {
	e := uatEnv(t)
	hr, sid := e.ketelitianPackage("uat-k", 25, 120, 10, 40)
	allRight := func(a uatAttempt) []map[string]any {
		var out []map[string]any
		for _, p := range kPages(t, a.st) {
			out = append(out, marksAns(p.item, 0, p.keys))
		}
		return out
	}

	t.Run("UAT-K01 jawaban benar semua: skor 100, lulus, tanpa tinjauan", func(t *testing.T) {
		a := e.uatStart(hr, sid, "uatk1@contoh.test", "3201014507998001")
		expect(t, save(a.c, a.att, "uat-k01-save-01", allRight(a)...), 200, "simpan")
		expect(t, a.submit(t, "uat-k01-submit"), 200, "kirim")
		r := hr.do("GET", "/exam-attempts/"+a.att+"/psikotes", nil)
		expect(t, r, 200, "hasil")
		if r.Body["score"].(float64) != 100 || r.Body["passed"] != true || r.Body["reviewRequired"] != false {
			t.Fatalf("hasil: %s", r.Raw)
		}
		if strings.Contains(string(r.Raw), "uatk1@") || strings.Contains(string(r.Raw), "3201014507998001") {
			t.Fatal("hasil staf memuat identitas peserta")
		}
	})

	t.Run("UAT-K02 jawaban dibalik semua: skor 0, tidak lulus", func(t *testing.T) {
		a := e.uatStart(hr, sid, "uatk2@contoh.test", "3201014507998002")
		var ans []map[string]any
		for _, p := range kPages(t, a.st) {
			ans = append(ans, marksAns(p.item, 0, flipMarks(p.keys)))
		}
		expect(t, save(a.c, a.att, "uat-k02-save-01", ans...), 200, "simpan")
		expect(t, a.submit(t, "uat-k02-submit"), 200, "kirim")
		r := hr.do("GET", "/exam-attempts/"+a.att+"/psikotes", nil)
		if r.Body["score"].(float64) != 0 || r.Body["passed"] != false {
			t.Fatalf("hasil: %s", r.Raw)
		}
	})

	t.Run("UAT-K03 hanya sebagian dijawab: soal kosong tidak dihitung salah", func(t *testing.T) {
		a := e.uatStart(hr, sid, "uatk3@contoh.test", "3201014507998003")
		p := kPages(t, a.st)
		expect(t, save(a.c, a.att, "uat-k03-save-01", marksAns(p[0].item, 0, p[0].keys)), 200, "simpan satu halaman")
		expect(t, a.submit(t, "uat-k03-submit"), 200, "kirim")
		r := hr.do("GET", "/exam-attempts/"+a.att+"/psikotes", nil)
		m := r.Body["metrics"].(map[string]any)
		if r.Body["score"].(float64) != 40 || m["totalAnswered"].(float64) != 10 || m["totalWrong"].(float64) != 0 {
			t.Fatalf("hasil sebagian: %s", r.Raw)
		}
	})

	t.Run("UAT-K04 tanda tidak dikenal ditolak 422", func(t *testing.T) {
		a := e.uatStart(hr, sid, "uatk4@contoh.test", "3201014507998004")
		p := kPages(t, a.st)
		expect(t, save(a.c, a.att, "uat-k04-save-01", marksAns(p[0].item, 0, "SX")), 422, "tanda X")
		expect(t, save(a.c, a.att, "uat-k04-save-02", marksAns(p[0].item, 0, strings.Repeat("S", 11))), 422, "lebih panjang dari pasangan")
		expect(t, save(a.c, a.att, "uat-k04-save-03", map[string]any{"itemId": p[0].item, "baseRevision": 0, "value": map[string]any{"digits": "123"}}), 422, "bentuk jawaban salah")

		// UAT-K05 kandidat lain tidak dapat membaca atau menyimpan ke percobaan ini.
		other := e.client().mustLogin("sari.kandidat@contoh.test")
		expect(t, save(other, a.att, "uat-k05-save-01", marksAns(p[0].item, 0, p[0].keys)), 404, "simpan ke percobaan orang lain")
		expect(t, other.do("GET", "/exam-attempts/"+a.att, nil), 404, "baca percobaan orang lain")
		expect(t, other.do("POST", "/exam-attempts/"+a.att+"/submit", map[string]any{"expectedRevision": 0}, "Idempotency-Key", "uat-k05-submit"), 404, "kirim percobaan orang lain")

		// UAT-K06 tanpa login semua ditolak 401.
		anon := e.client()
		expect(t, anon.do("GET", "/exam-attempts/"+a.att, nil), 401, "tanpa login baca")
		expect(t, anon.do("POST", "/exam-invitations/"+a.inv+"/start", nil), 401, "tanpa login mulai")
	})

	t.Run("UAT-K07 kirim dua kali: kunci sama = bukti sama, kunci beda = ditolak", func(t *testing.T) {
		a := e.uatStart(hr, sid, "uatk7@contoh.test", "3201014507998007")
		first := a.submit(t, "uat-k07-submit")
		expect(t, first, 200, "kirim pertama")
		expect(t, a.c.do("POST", "/exam-attempts/"+a.att+"/submit", map[string]any{"expectedRevision": 0}, "Idempotency-Key", "uat-k07-submit"), 200, "kirim ulang kunci sama")
		expectCode(t, a.c.do("POST", "/exam-attempts/"+a.att+"/submit", map[string]any{"expectedRevision": 0}, "Idempotency-Key", "uat-k07-submit-lain"), 409, "attempt_finalized", "kunci berbeda")
		p := kPages(t, a.st)
		expect(t, save(a.c, a.att, "uat-k07-save-01", marksAns(p[0].item, 0, p[0].keys)), 409, "simpan setelah selesai")
		if e.count(`SELECT count(*) FROM exam_results WHERE attempt_id = $1`, a.att) != 1 {
			t.Fatal("hasil ganda untuk satu percobaan")
		}
	})

	t.Run("UAT-K08 revisi usang saat kirim ditolak 409", func(t *testing.T) {
		a := e.uatStart(hr, sid, "uatk8@contoh.test", "3201014507998008")
		p := kPages(t, a.st)
		expect(t, save(a.c, a.att, "uat-k08-save-01", marksAns(p[0].item, 0, p[0].keys)), 200, "simpan")
		expectCode(t, a.c.do("POST", "/exam-attempts/"+a.att+"/submit", map[string]any{"expectedRevision": 0}, "Idempotency-Key", "uat-k08-submit"), 409, "stale_revision", "revisi usang")
	})

	t.Run("UAT-K09 kandidat dan recruiter tidak boleh membuka hasil psikotes", func(t *testing.T) {
		a := e.uatStart(hr, sid, "uatk9@contoh.test", "3201014507998009")
		expect(t, a.submit(t, "uat-k09-submit"), 200, "kirim kosong")
		expect(t, a.c.do("GET", "/exam-attempts/"+a.att+"/psikotes", nil), 403, "kandidat membuka hasil staf")
		expect(t, e.client().mustLogin("rekruter.ops@arunika.example").do("GET", "/exam-attempts/"+a.att+"/psikotes", nil), 403, "recruiter")
		expect(t, e.client().do("GET", "/exam-attempts/"+a.att+"/psikotes", nil), 401, "tanpa login")
		expect(t, hr.do("GET", "/exam-attempts/00000000-0000-0000-0000-000000000000/psikotes", nil), 404, "id tidak ada")
		expect(t, hr.do("GET", "/exam-attempts/bukan-uuid/psikotes", nil), 404, "id bukan UUID")
	})

	t.Run("UAT-K10 undangan: tahap salah, dobel, dan jadwal wajib login staf", func(t *testing.T) {
		app := e.scalarText(`SELECT application_id::text FROM exam_participants LIMIT 1`)
		again := hr.do("POST", "/exam-schedules/"+sid+"/invitations", map[string]any{"applicationIds": []string{app}})
		if again.Body["results"].([]any)[0].(map[string]any)["outcome"] != "already_invited" {
			t.Fatalf("undang ulang: %s", again.Raw)
		}
		expect(t, e.client().mustLogin("sari.kandidat@contoh.test").do("POST", "/exam-schedules", map[string]any{"packageKey": "uat-k", "name": "X", "opensAt": "2026-01-01T00:00:00Z", "closesAt": "2026-01-02T00:00:00Z"}), 403, "kandidat membuat jadwal")
		expect(t, hr.do("POST", "/exam-schedules", map[string]any{"packageKey": "uat-k", "name": "Jadwal Terbalik", "opensAt": "2026-02-02T00:00:00Z", "closesAt": "2026-02-01T00:00:00Z"}), 422, "tutup sebelum buka")
		expect(t, hr.do("POST", "/exam-schedules", map[string]any{"packageKey": "tidak-ada", "name": "Paket Hilang", "opensAt": "2026-01-01T00:00:00Z", "closesAt": "2026-01-02T00:00:00Z"}), 422, "paket tidak ada")
	})
}

func TestUATKraepelin(t *testing.T) {
	e := uatEnv(t)
	hr, sid := e.kraepelinPackage("uat-kr", map[string]any{"columns": 5, "rows": 10, "secondsPerColumn": 10})

	t.Run("UAT-R01 jawaban benar semua: akurasi 100, tidak lulus otomatis, wajib ditinjau", func(t *testing.T) {
		a := e.uatStart(hr, sid, "uatr1@contoh.test", "3201014507998011")
		var ans []map[string]any
		for _, col := range kColumns(t, a.st) {
			ans = append(ans, digitsAns(col.item, 0, answerKey(col.digits)))
		}
		expect(t, save(a.c, a.att, "uat-r01-save-01", ans...), 200, "simpan")
		expect(t, a.submit(t, "uat-r01-submit"), 200, "kirim")
		r := hr.do("GET", "/exam-attempts/"+a.att+"/psikotes", nil)
		m := r.Body["metrics"].(map[string]any)
		if r.Body["kind"] != "kraepelin" || r.Body["passed"] != nil || r.Body["reviewRequired"] != true || m["accuracy"].(float64) != 100 || m["totalWrong"].(float64) != 0 {
			t.Fatalf("hasil: %s", r.Raw)
		}
	})

	t.Run("UAT-R02 jawaban salah semua: akurasi 0 dan tetap tanpa vonis otomatis", func(t *testing.T) {
		a := e.uatStart(hr, sid, "uatr2@contoh.test", "3201014507998012")
		var ans []map[string]any
		for _, col := range kColumns(t, a.st) {
			k := []byte(answerKey(col.digits))
			for i := range k {
				k[i] = '0' + (k[i]-'0'+1)%10
			}
			ans = append(ans, digitsAns(col.item, 0, string(k)))
		}
		expect(t, save(a.c, a.att, "uat-r02-save-01", ans...), 200, "simpan")
		expect(t, a.submit(t, "uat-r02-submit"), 200, "kirim")
		r := hr.do("GET", "/exam-attempts/"+a.att+"/psikotes", nil)
		m := r.Body["metrics"].(map[string]any)
		if m["accuracy"].(float64) != 0 || r.Body["passed"] != nil {
			t.Fatalf("hasil: %s", r.Raw)
		}
	})

	t.Run("UAT-R03 tidak mengerjakan apa pun: kecepatan 0 dan dapat dikirim", func(t *testing.T) {
		a := e.uatStart(hr, sid, "uatr3@contoh.test", "3201014507998013")
		expect(t, a.submit(t, "uat-r03-submit"), 200, "kirim kosong")
		m := hr.do("GET", "/exam-attempts/"+a.att+"/psikotes", nil).Body["metrics"].(map[string]any)
		if m["speed"].(float64) != 0 || m["totalAnswered"].(float64) != 0 {
			t.Fatalf("metrik kosong: %v", m)
		}
	})

	t.Run("UAT-R04 jawaban bukan angka atau terlalu panjang ditolak", func(t *testing.T) {
		a := e.uatStart(hr, sid, "uatr4@contoh.test", "3201014507998014")
		col := kColumns(t, a.st)[0]
		expect(t, save(a.c, a.att, "uat-r04-save-01", digitsAns(col.item, 0, "12ab")), 422, "huruf")
		expect(t, save(a.c, a.att, "uat-r04-save-02", digitsAns(col.item, 0, strings.Repeat("1", 50))), 422, "terlalu panjang")
		expect(t, save(a.c, a.att, "uat-r04-save-03", digitsAns(col.item, 0, "1 2")), 422, "spasi")
	})

	t.Run("UAT-R05 dua peserta mendapat deret angka berbeda, urutan kolom tetap", func(t *testing.T) {
		a := e.uatStart(hr, sid, "uatr5a@contoh.test", "3201014507998015")
		b := e.uatStart(hr, sid, "uatr5b@contoh.test", "3201014507998016")
		ca, cb := kColumns(t, a.st), kColumns(t, b.st)
		same := 0
		for i := range ca {
			if ca[i].digits == cb[i].digits {
				same++
			}
		}
		if same == len(ca) {
			t.Fatal("deret angka dua peserta identik")
		}
		for _, leak := range []string{"seed", "answerKey"} {
			if strings.Contains(string(a.st.Raw), leak) {
				t.Fatalf("DTO membocorkan %q", leak)
			}
		}
	})

	t.Run("UAT-R06 aturan soal dan paket Kraepelin", func(t *testing.T) {
		ex := e.client().mustLogin("penguji@arunika.example")
		bank := idOf(ex.do("POST", "/exam-banks", map[string]any{"name": "Aturan R", "category": "Psikotes"}), "id")
		expect(t, ex.do("POST", "/exam-banks/"+bank+"/kraepelin", map[string]any{"stem": "x", "columns": 1, "rows": 10, "secondsPerColumn": 10}), 422, "kolom terlalu sedikit")
		expect(t, ex.do("POST", "/exam-banks/"+bank+"/kraepelin", map[string]any{"stem": "x", "columns": 5, "rows": 1, "secondsPerColumn": 10}), 422, "baris terlalu sedikit")
		expect(t, ex.do("POST", "/exam-banks/"+bank+"/kraepelin", map[string]any{"stem": "x", "columns": 5, "rows": 10, "secondsPerColumn": 0}), 422, "detik nol")
		expect(t, e.client().mustLogin("rekruter.ops@arunika.example").do("POST", "/exam-banks/"+bank+"/kraepelin", map[string]any{"stem": "x", "columns": 5, "rows": 10, "secondsPerColumn": 10}), 403, "recruiter")
		qv := ex.do("POST", "/exam-banks/"+bank+"/kraepelin", map[string]any{"stem": "Uji", "columns": 5, "rows": 10, "secondsPerColumn": 10})
		expect(t, qv, 201, "soal valid")
		other := e.scalarText(`SELECT id::text FROM question_versions WHERE kind = 'single' LIMIT 1`)
		expect(t, ex.do("POST", "/exam-packages/uat-campur/versions", map[string]any{"name": "Campur", "questionVersionIds": []string{idOf(qv, "id"), other}, "durationMinutes": 30, "passScore": 0}), 422, "paket campuran")
		expect(t, ex.do("POST", "/exam-packages/uat-singkat/versions", map[string]any{"name": "Singkat", "questionVersionIds": []string{idOf(qv, "id")}, "durationMinutes": 1, "passScore": 0}), 422, "durasi paket terlalu pendek")
	})

	t.Run("UAT-R07 nilai tinjauan: kategori valid, tidak dikenal, tanpa izin, dan hasil tak wajib ditinjau", func(t *testing.T) {
		a := e.uatStart(hr, sid, "uatr7@contoh.test", "3201014507998017")
		expect(t, a.submit(t, "uat-r07-submit"), 200, "kirim")
		expect(t, hr.do("POST", "/exam-attempts/"+a.att+"/review-score", map[string]any{"category": "sempurna"}), 422, "kategori tidak dikenal")
		expect(t, hr.do("POST", "/exam-attempts/"+a.att+"/review-score", map[string]any{}), 422, "kategori kosong")
		expect(t, e.client().mustLogin("rekruter.ops@arunika.example").do("POST", "/exam-attempts/"+a.att+"/review-score", map[string]any{"category": "baik"}), 403, "recruiter")
		expect(t, a.c.do("POST", "/exam-attempts/"+a.att+"/review-score", map[string]any{"category": "baik"}), 403, "kandidat")
		for cat, want := range map[string]float64{"kurang": 40, "cukup": 60, "baik": 80, "baik_sekali": 100} {
			expect(t, hr.do("POST", "/exam-attempts/"+a.att+"/review-score", map[string]any{"category": cat}), 200, "kategori "+cat)
			if got := hr.do("GET", "/exam-attempts/"+a.att+"/psikotes", nil).Body["manualScore"].(float64); got != want {
				t.Fatalf("%s -> %v, want %v", cat, got, want)
			}
		}
		if e.count(`SELECT count(*) FROM audit_logs WHERE action = 'exam.review_score' AND target_id = $1`, a.att) != 4 {
			t.Fatal("perubahan nilai tinjauan tidak diaudit satu per satu")
		}
		// Hasil Ketelitian yang tidak wajib ditinjau tidak menerima nilai tinjauan.
		khr, ksid := e.ketelitianPackage("uat-k-tj", 20, 60, 5, 0)
		ka := e.uatStart(khr, ksid, "uatr7k@contoh.test", "3201014507998018")
		expect(t, ka.submit(t, "uat-r07k-submit"), 200, "kirim ketelitian")
		expectCode(t, khr.do("POST", "/exam-attempts/"+ka.att+"/review-score", map[string]any{"category": "baik"}), 409, "not_review_required", "hasil tak wajib ditinjau")
	})
}

func TestUATSikap(t *testing.T) {
	e := uatEnv(t)
	ex := e.client().mustLogin("penguji@arunika.example")

	t.Run("UAT-S01 impor CSV tidak valid ditolak di pratinjau dan impor", func(t *testing.T) {
		bank := idOf(ex.do("POST", "/exam-banks", map[string]any{"name": "Sikap invalid", "category": "Psikotes"}), "id")
		bad := "jenis;pertanyaan;opsi;kunci;bobot;rubrik;dimensi;pasangan\n" +
			"sikap;Pernyataan tanpa dimensi;STS|TS|N|S|SS;1|2|3|4|5;1;;;\n" +
			"sikap;Poin tidak sebanyak opsi;STS|TS|N;1|2;1;;Disiplin;\n"
		pv := ex.do("POST", "/exam-banks/"+bank+"/import/preview", map[string]any{"content": bad})
		expect(t, pv, 200, "pratinjau")
		if pv.Body["valid"] != false {
			t.Fatalf("CSV bermasalah dianggap valid: %s", pv.Raw)
		}
		expectCode(t, ex.do("POST", "/exam-banks/"+bank+"/import", map[string]any{"content": bad, "digest": pv.Body["digest"]}), 409, "import_invalid", "impor CSV invalid")
		if n := len(ex.do("GET", "/exam-banks/"+bank+"/questions", nil).Body["questions"].([]any)); n != 0 {
			t.Fatalf("soal tersimpan dari CSV invalid: %d", n)
		}
	})

	t.Run("UAT-S02 digest tidak cocok dengan isi CSV ditolak", func(t *testing.T) {
		bank := idOf(ex.do("POST", "/exam-banks", map[string]any{"name": "Sikap digest", "category": "Psikotes"}), "id")
		pv := ex.do("POST", "/exam-banks/"+bank+"/import/preview", map[string]any{"content": sikapCSV})
		changed := sikapCSV + "tunggal;Soal tambahan;A|B;A;1;;;\n"
		r := ex.do("POST", "/exam-banks/"+bank+"/import", map[string]any{"content": changed, "digest": pv.Body["digest"]})
		if r.Status == 201 {
			t.Fatalf("impor dengan digest lama diterima: %s", r.Raw)
		}
		expect(t, e.client().mustLogin("rekruter.ops@arunika.example").do("POST", "/exam-banks/"+bank+"/import/preview", map[string]any{"content": sikapCSV}), 403, "recruiter")
	})

	hr, sid := e.sikapPackage("uat-sikap", sikapCSV, 60)

	t.Run("UAT-S03 skor dimensi, konsistensi, dan lulus untuk jawaban terbaik", func(t *testing.T) {
		a := e.uatStart(hr, sid, "uats3@contoh.test", "3201014507998021")
		ans := sikapAnswers(t, a.st, map[string]string{"Saya datang tepat waktu": "SS", "Saya sering terlambat": "STS",
			"Rekan tidak memakai APD. Apa yang Anda lakukan?": "Tegur baik-baik", "2 + 2 = ?": "4"})
		expect(t, save(a.c, a.att, "uat-s03-save-01", ans...), 200, "simpan")
		expect(t, a.submit(t, "uat-s03-submit"), 200, "kirim")
		r := hr.do("GET", "/exam-attempts/"+a.att+"/psikotes", nil)
		m := r.Body["metrics"].(map[string]any)
		if r.Body["kind"] != "sikap" || m["consistency"] == nil || r.Body["passed"] != true {
			t.Fatalf("hasil sikap: %s", r.Raw)
		}
	})

	t.Run("UAT-S04 jawaban tidak konsisten menurunkan konsistensi", func(t *testing.T) {
		a := e.uatStart(hr, sid, "uats4@contoh.test", "3201014507998022")
		ans := sikapAnswers(t, a.st, map[string]string{"Saya datang tepat waktu": "SS", "Saya sering terlambat": "SS"})
		expect(t, save(a.c, a.att, "uat-s04-save-01", ans...), 200, "simpan")
		expect(t, a.submit(t, "uat-s04-submit"), 200, "kirim")
		m := hr.do("GET", "/exam-attempts/"+a.att+"/psikotes", nil).Body["metrics"].(map[string]any)
		if c, ok := m["consistency"].(float64); !ok || c >= 100 {
			t.Fatalf("konsistensi seharusnya turun: %v", m)
		}
	})

	t.Run("UAT-S05 opsi di luar daftar ditolak 422", func(t *testing.T) {
		a := e.uatStart(hr, sid, "uats5@contoh.test", "3201014507998023")
		it := a.st.Body["items"].([]any)[0].(map[string]any)
		expect(t, save(a.c, a.att, "uat-s05-save-01", ans(it["itemId"].(string), 0, []string{"00000000-0000-0000-0000-000000000000"}, nil)), 422, "opsi tidak ada")
		expect(t, save(a.c, a.att, "uat-s05-save-02", ans("00000000-0000-0000-0000-000000000000", 0, []string{"x"}, nil)), 422, "butir tidak ada")
	})
}
