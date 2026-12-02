package app

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

// Pekerjaan 1-3b: Sikap Kerja / SJT (poin per opsi, dimensi, konsistensi).

// sikapPackage mengimpor CSV lewat pratinjau + impor, menerbitkan semua soal bank sebagai satu paket, dan membuat jadwal.
func (e *env) sikapPackage(key, csv string, pass float64) (hr *client, sid string) {
	e.t.Helper()
	ex := e.client().mustLogin("penguji@arunika.example")
	bank := idOf(ex.do("POST", "/exam-banks", map[string]any{"name": "Sikap " + key, "category": "Psikotes"}), "id")
	pv := ex.do("POST", "/exam-banks/"+bank+"/import/preview", map[string]any{"content": csv})
	expect(e.t, pv, 200, "pratinjau")
	if pv.Body["valid"] != true {
		e.t.Fatalf("CSV tidak valid: %s", pv.Raw)
	}
	expect(e.t, ex.do("POST", "/exam-banks/"+bank+"/import", map[string]any{"content": csv, "digest": pv.Body["digest"]}), 201, "impor")
	var ids []string
	for _, q := range ex.do("GET", "/exam-banks/"+bank+"/questions", nil).Body["questions"].([]any) {
		ids = append(ids, q.(map[string]any)["versionId"].(string))
	}
	expect(e.t, ex.do("POST", "/exam-packages/"+key+"/versions", map[string]any{"name": "Sikap " + key, "questionVersionIds": ids,
		"durationMinutes": 30, "passScore": pass, "shuffleItems": true, "shuffleOptions": true}), 201, "terbit paket sikap")
	hr = e.client().mustLogin("hr.ops@arunika.example")
	r := hr.do("POST", "/exam-schedules", map[string]any{"packageKey": key, "name": "Sikap " + key,
		"opensAt": time.Now().Add(-time.Hour).UTC(), "closesAt": time.Now().Add(48 * time.Hour).UTC()})
	expect(e.t, r, 201, "jadwal sikap")
	return hr, idOf(r, "id")
}

const sikapCSV = "jenis;pertanyaan;opsi;kunci;bobot;rubrik;dimensi;pasangan\n" +
	"sikap;Saya datang tepat waktu;STS|TS|N|S|SS;1|2|3|4|5;1;;Disiplin;D1\n" +
	"sikap;Saya sering terlambat;STS|TS|N|S|SS;5|4|3|2|1;1;;Disiplin;D1\n" +
	"sjt;Rekan tidak memakai APD. Apa yang Anda lakukan?;Diam saja|Tegur baik-baik|Lapor atasan|Ikut tidak memakai;1|4|3|0;2;;K3;\n" +
	"tunggal;2 + 2 = ?;3|4|5;B;1;;;\n"

// sikapAnswer memilih opsi berdasarkan teks (urutan opsi sikap tidak diacak, jadi teks juga cukup untuk soal biasa).
func sikapAnswers(t *testing.T, st resp, pick map[string]string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, raw := range st.Body["items"].([]any) {
		it := raw.(map[string]any)
		want, ok := pick[it["stem"].(string)]
		if !ok {
			continue
		}
		for _, o := range it["options"].([]any) {
			om := o.(map[string]any)
			if om["text"] == want {
				out = append(out, ans(it["itemId"].(string), 0, []string{om["id"].(string)}, nil))
			}
		}
	}
	if len(out) != len(pick) {
		t.Fatalf("jawaban yang ditemukan %d dari %d", len(out), len(pick))
	}
	return out
}

func TestSikapImportScoringAndProfile(t *testing.T) {
	e := newEnv(t)
	hr, sid := e.sikapPackage("sikap-kerja", sikapCSV, 70)
	c, inv := e.invited(hr, sid, "sikap1@contoh.test", "3201014507998001")
	st := c.do("POST", "/exam-invitations/"+inv+"/start", nil)
	expect(t, st, 201, "mulai")
	att := idOf(st, "id")
	// Opsi sikap tidak diacak walau shuffleOptions = true; poin tidak dikirim ke peserta.
	for _, raw := range st.Body["items"].([]any) {
		it := raw.(map[string]any)
		if it["kind"] == "sikap" && strings.HasPrefix(it["stem"].(string), "Saya") {
			var texts []string
			for _, o := range it["options"].([]any) {
				texts = append(texts, o.(map[string]any)["text"].(string))
			}
			if strings.Join(texts, "|") != "STS|TS|N|S|SS" {
				t.Fatalf("urutan opsi sikap berubah: %v", texts)
			}
		}
	}
	for _, leak := range []string{"points", "dimension", "\"pair\""} {
		if strings.Contains(string(st.Raw), leak) {
			t.Fatalf("DTO membocorkan %q", leak)
		}
	}
	// Pilih dua opsi pada soal sikap ditolak.
	first := st.Body["items"].([]any)[0].(map[string]any)
	if first["kind"] == "sikap" {
		o := first["options"].([]any)
		expect(t, save(c, att, "sk-bad-0001", ans(first["itemId"].(string), 0, []string{o[0].(map[string]any)["id"].(string), o[1].(map[string]any)["id"].(string)}, nil)), 422, "dua pilihan")
	}

	// D1: S (4/5) dan TS pada butir terbalik (4/5) = konsisten. SJT: Lapor atasan (3/4) x bobot 2. Soal biasa benar.
	// Skor = (0,8 + 0,8 + 1,5 + 1) / 5 = 82.
	answers := sikapAnswers(t, st, map[string]string{"Saya datang tepat waktu": "S", "Saya sering terlambat": "TS",
		"Rekan tidak memakai APD. Apa yang Anda lakukan?": "Lapor atasan", "2 + 2 = ?": "4"})
	expect(t, c.do("PUT", "/exam-attempts/"+att+"/answers", map[string]any{"opId": "sk-save-0001", "answers": answers}), 200, "simpan")
	rev := int(c.do("GET", "/exam-attempts/"+att, nil).Body["revision"].(float64))
	expect(t, c.do("POST", "/exam-attempts/"+att+"/submit", map[string]any{"expectedRevision": rev}, "Idempotency-Key", "sikap-submit-1"), 200, "kirim")
	if v := e.scalar(`SELECT score = 82 AND passed AND NOT review_required AND metrics->>'kind' = 'sikap' FROM exam_results WHERE attempt_id = $1`, att); v != true {
		t.Fatalf("hasil sikap salah: %v", e.scalarText(`SELECT coalesce(score::text,'-') || ' ' || coalesce(metrics::text,'-') FROM exam_results WHERE attempt_id = $1`, att))
	}

	res := hr.do("GET", "/exam-attempts/"+att+"/psikotes", nil)
	expect(t, res, 200, "hasil psikotes sikap")
	m := res.Body["metrics"].(map[string]any)
	if res.Body["kind"] != "sikap" || m["consistency"].(float64) != 100 || m["pairs"].(float64) != 1 {
		t.Fatalf("hasil: %s", res.Raw)
	}
	dims := m["dimensions"].([]any)
	got := []string{}
	for _, d := range dims {
		dm := d.(map[string]any)
		got = append(got, fmt.Sprintf("%v=%v", dm["name"], dm["score"]))
	}
	if strings.Join(got, ",") != "Disiplin=80,K3=75" {
		t.Fatalf("dimensi: %v", got)
	}
	if k := hr.do("GET", "/exam-schedules/"+sid+"/monitor", nil).Body["testKind"]; k != "sikap" {
		t.Fatalf("testKind = %v", k)
	}
	// Ujian seed (tanpa sikap) tetap 404 di endpoint psikotes.
	plain := e.startExam("biasa2@contoh.test", "3201014507998002")
	prev := int(plain.c.do("GET", "/exam-attempts/"+plain.attempt, nil).Body["revision"].(float64))
	expect(t, plain.c.do("POST", "/exam-attempts/"+plain.attempt+"/submit", map[string]any{"expectedRevision": prev}, "Idempotency-Key", "biasa2-submit"), 200, "kirim biasa")
	expect(t, hr.do("GET", "/exam-attempts/"+plain.attempt+"/psikotes", nil), 404, "bukan psikotes")
	if v := e.scalar(`SELECT metrics IS NULL AND NOT review_required FROM exam_results WHERE attempt_id = $1`, plain.attempt); v != true {
		t.Fatal("ujian biasa mendapat metrik sikap")
	}
}

// Pola seragam pada 10 butir: skor tetap dihitung, tetapi hasil wajib ditinjau dan rilis tidak memindahkan lamaran.
func TestSikapUniformPatternRequiresReview(t *testing.T) {
	e := newEnv(t)
	var b strings.Builder
	b.WriteString("jenis;pertanyaan;opsi;kunci;bobot;rubrik;dimensi;pasangan\n")
	pick := map[string]string{}
	for i := 1; i <= 10; i++ {
		stem := fmt.Sprintf("Pernyataan %d", i)
		fmt.Fprintf(&b, "sikap;%s;STS|TS|N|S|SS;1|2|3|4|5;1;;Kerja sama;\n", stem)
		pick[stem] = "SS"
	}
	hr, sid := e.sikapPackage("tes-dasar", b.String(), 50)
	c, inv := e.invited(hr, sid, "sikap3@contoh.test", "3201014507998003")
	app := e.scalarText(`SELECT application_id::text FROM exam_participants WHERE id = $1`, inv)
	st := c.do("POST", "/exam-invitations/"+inv+"/start", nil)
	att := idOf(st, "id")
	expect(t, c.do("PUT", "/exam-attempts/"+att+"/answers", map[string]any{"opId": "sk-uni-0001", "answers": sikapAnswers(t, st, pick)}), 200, "simpan")
	rev := int(c.do("GET", "/exam-attempts/"+att, nil).Body["revision"].(float64))
	expect(t, c.do("POST", "/exam-attempts/"+att+"/submit", map[string]any{"expectedRevision": rev}, "Idempotency-Key", "sikap-submit-3"), 200, "kirim")
	if v := e.scalar(`SELECT score = 100 AND review_required AND metrics->'flags'->0->>'code' = 'uniform_pattern' FROM exam_results WHERE attempt_id = $1`, att); v != true {
		t.Fatal("pola seragam tidak membuat hasil wajib ditinjau")
	}
	expect(t, hr.do("POST", "/exam-schedules/"+sid+"/release", nil), 200, "rilis")
	e.worker.Drain(context.Background())
	if st := e.scalar(`SELECT stage_key FROM job_applications WHERE id = $1`, app); st != "ujian" {
		t.Fatalf("hasil bertanda dipindahkan otomatis ke %v", st)
	}
}
