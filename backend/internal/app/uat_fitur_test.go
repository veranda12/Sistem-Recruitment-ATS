package app

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// UAT pekerjaan 1, bagian 2: gambar soal, battery, interpretasi AI, kartu/absensi, dan laporan hasil tes.
// Nomor kasus (UAT-xxx) mengikuti docs/handover/uat-assessment.md.

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func TestUATGambar(t *testing.T) {
	e := uatEnv(t)
	ex := e.client().mustLogin("penguji@arunika.example")
	bank := idOf(ex.do("POST", "/exam-banks", map[string]any{"name": "UAT Gambar", "category": "CFIT"}), "id")
	other := idOf(ex.do("POST", "/exam-banks", map[string]any{"name": "UAT Gambar lain", "category": "CFIT"}), "id")
	var img string

	t.Run("UAT-G01 unggah PNG valid: dapat token tanpa kunci internal", func(t *testing.T) {
		up := ex.uploadTo("/exam-banks/"+bank+"/images", "pola.png", testPNG(60, 40))
		expect(t, up, 201, "unggah")
		img = idOf(up, "id")
		if up.Body["token"] != "[gambar:"+img+"]" || strings.Contains(string(up.Raw), "objectKey") || strings.Contains(string(up.Raw), "sha256") {
			t.Fatalf("respons: %s", up.Raw)
		}
	})
	t.Run("UAT-G02 SVG, teks berekstensi png, dan berkas kosong ditolak", func(t *testing.T) {
		expect(t, ex.uploadTo("/exam-banks/"+bank+"/images", "x.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`)), 422, "svg")
		expect(t, ex.uploadTo("/exam-banks/"+bank+"/images", "palsu.png", []byte("ini bukan gambar sama sekali")), 422, "teks bukan gambar")
		if r := ex.uploadTo("/exam-banks/"+bank+"/images", "kosong.png", nil); r.Status < 400 || r.Status >= 500 {
			t.Fatalf("berkas kosong: %d", r.Status)
		}
	})
	t.Run("UAT-G03 berkas lebih dari 2 MB ditolak 413", func(t *testing.T) {
		expect(t, ex.uploadTo("/exam-banks/"+bank+"/images", "besar.png", make([]byte, 3<<20)), 413, "terlalu besar")
	})
	t.Run("UAT-G04 kandidat, recruiter, dan tanpa login tidak boleh unggah", func(t *testing.T) {
		expect(t, e.client().mustLogin("sari.kandidat@contoh.test").uploadTo("/exam-banks/"+bank+"/images", "k.png", testPNG(5, 5)), 403, "kandidat")
		expect(t, e.client().mustLogin("rekruter.ops@arunika.example").uploadTo("/exam-banks/"+bank+"/images", "r.png", testPNG(5, 5)), 403, "recruiter")
		expect(t, e.client().uploadTo("/exam-banks/"+bank+"/images", "a.png", testPNG(5, 5)), 401, "tanpa login")
		expect(t, ex.uploadTo("/exam-banks/00000000-0000-0000-0000-000000000000/images", "b.png", testPNG(5, 5)), 404, "bank tidak ada")
	})
	t.Run("UAT-G05 PNG diencode ulang: muatan tersembunyi hilang, header aman", func(t *testing.T) {
		up := ex.uploadTo("/exam-banks/"+bank+"/images", "tanam.png", append(testPNG(20, 20), []byte("<script>alert(1)</script>")...))
		expect(t, up, 201, "unggah dengan muatan tambahan")
		st, hdr, body := ex.getRaw("/exam-images/" + idOf(up, "id"))
		if st != 200 || hdr.Get("Content-Type") != "image/png" || hdr.Get("X-Content-Type-Options") != "nosniff" || bytes.Contains(body, []byte("<script>")) {
			t.Fatalf("gambar: %d %v", st, hdr)
		}
	})
	t.Run("UAT-G06 gambar hanya dapat dilihat staf berizin", func(t *testing.T) {
		if st, _, _ := e.client().mustLogin("rekruter.ops@arunika.example").getRaw("/exam-images/" + img); st != 403 {
			t.Fatalf("recruiter: %d", st)
		}
		if st, _, _ := e.client().mustLogin("sari.kandidat@contoh.test").getRaw("/exam-images/" + img); st != 403 && st != 404 {
			t.Fatalf("kandidat di luar percobaan: %d", st)
		}
		if st, _, _ := e.client().getRaw("/exam-images/" + img); st != 401 {
			t.Fatalf("tanpa login: %d", st)
		}
		if st, _, _ := ex.getRaw("/exam-images/bukan-uuid"); st != 404 {
			t.Fatalf("id bukan UUID: %d", st)
		}
	})
	t.Run("UAT-G07 impor soal bergambar: token bank lain atau tidak ada ditolak, token bank sendiri diterima", func(t *testing.T) {
		foreign := idOf(ex.uploadTo("/exam-banks/"+other+"/images", "asing.png", testPNG(10, 10)), "id")
		for name, tok := range map[string]string{"bank lain": foreign, "tidak ada": "00000000-0000-0000-0000-000000000000"} {
			bad := "jenis;pertanyaan;opsi;kunci;bobot\ntunggal;Pola? [gambar:" + tok + "];A|B;A;1\n"
			pv := ex.do("POST", "/exam-banks/"+bank+"/import/preview", map[string]any{"content": bad})
			if pv.Body["valid"] != false {
				t.Fatalf("%s dianggap valid: %s", name, pv.Raw)
			}
			expectCode(t, ex.do("POST", "/exam-banks/"+bank+"/import", map[string]any{"content": bad, "digest": pv.Body["digest"]}), 409, "import_invalid", name)
		}
		good := "jenis;pertanyaan;opsi;kunci;bobot\ntunggal;Pola berikutnya? [gambar:" + img + "];[gambar:" + img + "]|Lingkaran;B;1\n"
		pv := ex.do("POST", "/exam-banks/"+bank+"/import/preview", map[string]any{"content": good})
		if pv.Body["valid"] != true {
			t.Fatalf("token bank sendiri ditolak: %s", pv.Raw)
		}
		expect(t, ex.do("POST", "/exam-banks/"+bank+"/import", map[string]any{"content": good, "digest": pv.Body["digest"]}), 201, "impor")
	})
}

func TestUATBattery(t *testing.T) {
	e := uatEnv(t)
	hr, _ := e.ketelitianPackage("uat-bk1", 20, 60, 5, 0)
	e.ketelitianPackage("uat-bk2", 20, 60, 5, 0)
	good := []map[string]any{{"packageKey": "uat-bk1", "weight": 2, "cutoff": 50}, {"packageKey": "uat-bk2", "weight": 1, "cutoff": 0}}
	pub := func(key string, cs []map[string]any, pass float64, track string) resp {
		return hr.do("POST", "/batteries/"+key+"/versions", map[string]any{"name": "Battery UAT", "track": track, "components": cs, "passScore": pass})
	}

	t.Run("UAT-B01 terbitkan battery valid lalu versi kedua bertambah", func(t *testing.T) {
		expect(t, pub("uat-battery", good, 60, "OPERATOR"), 201, "versi 1")
		v2 := pub("uat-battery", good, 70, "OPERATOR")
		expect(t, v2, 201, "versi 2")
		if v2.Body["versionNo"].(float64) != 2 {
			t.Fatalf("versi: %s", v2.Raw)
		}
		if n := len(hr.do("GET", "/batteries", nil).Body["items"].([]any)); n != 1 {
			t.Fatalf("daftar battery = %d", n)
		}
	})
	t.Run("UAT-B02 komponen tidak valid ditolak 422", func(t *testing.T) {
		cases := map[string][]map[string]any{
			"kosong":         {},
			"paket hilang":   {{"packageKey": "tidak-ada", "weight": 1, "cutoff": 0}},
			"bobot nol":      {{"packageKey": "uat-bk1", "weight": 0, "cutoff": 0}},
			"bobot negatif":  {{"packageKey": "uat-bk1", "weight": -1, "cutoff": 0}},
			"cutoff negatif": {{"packageKey": "uat-bk1", "weight": 1, "cutoff": -5}},
			"cutoff > 100":   {{"packageKey": "uat-bk1", "weight": 1, "cutoff": 101}},
			"paket ganda":    {{"packageKey": "uat-bk1", "weight": 1, "cutoff": 0}, {"packageKey": "uat-bk1", "weight": 1, "cutoff": 0}},
		}
		for name, cs := range cases {
			if r := pub("uat-neg", cs, 60, "OPERATOR"); r.Status != 422 {
				t.Fatalf("%s: status %d %s", name, r.Status, r.Raw)
			}
		}
		many := make([]map[string]any, 11)
		for i := range many {
			many[i] = map[string]any{"packageKey": "uat-bk1", "weight": 1, "cutoff": 0}
		}
		if r := pub("uat-neg", many, 60, "OPERATOR"); r.Status != 422 {
			t.Fatalf("11 subtes: %d", r.Status)
		}
	})
	t.Run("UAT-B03 ambang, track, dan kunci tidak valid ditolak", func(t *testing.T) {
		for name, r := range map[string]resp{
			"ambang 101":      pub("uat-neg", good, 101, "OPERATOR"),
			"ambang negatif":  pub("uat-neg", good, -1, "OPERATOR"),
			"track salah":     pub("uat-neg", good, 60, "DIREKSI"),
			"kunci = paket":   pub("uat-bk1", good, 60, "OPERATOR"),
			"kunci tak valid": pub("Kunci Salah!", good, 60, "OPERATOR"),
		} {
			if r.Status != 422 {
				t.Fatalf("%s: status %d %s", name, r.Status, r.Raw)
			}
		}
		if n := e.count(`SELECT count(*) FROM assessment_batteries`); n != 1 {
			t.Fatalf("battery gagal tetap tersimpan: %d", n)
		}
	})
	t.Run("UAT-B04 hak akses terbit dan hasil battery", func(t *testing.T) {
		body := map[string]any{"name": "X", "track": "OPERATOR", "components": good, "passScore": 60}
		expect(t, e.client().mustLogin("rekruter.ops@arunika.example").do("POST", "/batteries/uat-x/versions", body), 403, "recruiter")
		expect(t, e.client().mustLogin("sari.kandidat@contoh.test").do("POST", "/batteries/uat-x/versions", body), 403, "kandidat")
		expect(t, e.client().do("POST", "/batteries/uat-x/versions", body), 401, "tanpa login")
		expect(t, e.client().mustLogin("rekruter.ops@arunika.example").do("GET", "/batteries/uat-battery/results", nil), 403, "recruiter hasil")
		expect(t, hr.do("GET", "/batteries/tidak-ada/results", nil), 404, "battery tidak ada")
		expect(t, hr.do("GET", "/batteries/uat-battery/results", nil), 200, "hasil kosong")
	})
	t.Run("UAT-B05 versi battery tidak dapat diubah atau dihapus", func(t *testing.T) {
		if _, err := e.pool.Exec(context.Background(), `UPDATE battery_versions SET pass_score = 1`); err == nil {
			t.Fatal("versi battery dapat diubah")
		}
		if _, err := e.pool.Exec(context.Background(), `DELETE FROM battery_versions`); err == nil {
			t.Fatal("versi battery dapat dihapus")
		}
	})
}

func TestUATAI(t *testing.T) {
	e := uatEnv(t)
	hr, att, calls, fail, _ := e.aiFixture(t)
	path := "/exam-attempts/" + att + "/interpretation"

	t.Run("UAT-A01 fitur mati secara bawaan", func(t *testing.T) {
		g := hr.do("GET", path, nil)
		if g.Body["configured"] != true || g.Body["enabled"] != false {
			t.Fatalf("status awal: %s", g.Raw)
		}
		expectCode(t, hr.do("POST", path, nil), 409, "ai_disabled", "saklar mati")
		if calls.Load() != 0 {
			t.Fatal("model dipanggil saat saklar mati")
		}
	})
	t.Run("UAT-A02 saklar track lain tidak menyalakan track ini; nilai bukan boolean ditolak", func(t *testing.T) {
		admin := e.client().mustLogin("admin@arunika.example")
		expect(t, admin.do("PUT", "/admin/settings/ai.enabled.psikotes.STAFF", map[string]any{"value": true, "expectedVersion": 0, "reason": "Uji UAT track lain"}), 200, "STAFF on")
		expectCode(t, hr.do("POST", path, nil), 409, "ai_disabled", "track OPERATOR masih mati")
		expect(t, admin.do("PUT", "/admin/settings/ai.enabled.psikotes.OPERATOR", map[string]any{"value": "ya", "expectedVersion": 0, "reason": "Uji nilai salah"}), 422, "bukan boolean")
		expect(t, admin.do("PUT", "/admin/settings/ai.enabled.psikotes.OPERATOR", map[string]any{"value": 1, "expectedVersion": 0, "reason": "Uji angka"}), 422, "angka")
		expect(t, e.client().mustLogin("hr.ops@arunika.example").do("PUT", "/admin/settings/ai.enabled.psikotes.OPERATOR", map[string]any{"value": true, "expectedVersion": 0, "reason": "HR bukan admin"}), 403, "HR tidak boleh ubah saklar")
	})
	t.Run("UAT-A03 akses: kandidat, recruiter, tanpa login, dan unit lain", func(t *testing.T) {
		cand := e.client().mustLogin("sari.kandidat@contoh.test")
		expect(t, cand.do("GET", path, nil), 403, "kandidat baca")
		expect(t, cand.do("POST", path, nil), 403, "kandidat minta")
		expect(t, e.client().mustLogin("rekruter.ops@arunika.example").do("POST", path, nil), 403, "recruiter")
		expect(t, e.client().do("GET", path, nil), 401, "tanpa login")
		expect(t, e.client().mustLogin("hr.ti@arunika.example").do("GET", path, nil), 404, "HR unit lain di luar scope")
		expect(t, hr.do("GET", "/exam-attempts/00000000-0000-0000-0000-000000000000/interpretation", nil), 404, "id tidak ada")
		expect(t, hr.do("GET", "/exam-attempts/bukan-uuid/interpretation", nil), 404, "id bukan UUID")
	})
	t.Run("UAT-A04 saklar menyala: narasi dibuat, ada petunjuk wawancara, tanpa identitas ke model", func(t *testing.T) {
		e.setAISwitch(t, true, 0)
		expect(t, hr.do("POST", path, nil), 202, "minta")
		e.worker.Drain(context.Background())
		it := hr.do("GET", path, nil).Body["items"].([]any)[0].(map[string]any)
		if it["status"] != "done" || !strings.Contains(it["narrative"].(string), "Panduan probing wawancara") {
			t.Fatalf("narasi: %v", it)
		}
		raw := string(mustJSON(it["input"]))
		for _, leak := range []string{"contoh.test", "3201", "@"} {
			if strings.Contains(raw, leak) {
				t.Fatalf("input ke model memuat %q: %s", leak, raw)
			}
		}
	})
	t.Run("UAT-A05 catatan peninjau: valid, verdict salah, catatan terlalu panjang, id tidak ada", func(t *testing.T) {
		id := hr.do("GET", path, nil).Body["items"].([]any)[0].(map[string]any)["id"].(string)
		expect(t, hr.do("POST", "/ai-interpretations/"+id+"/review", map[string]any{"verdict": "tidak_setuju", "note": "Perlu dikonfirmasi saat wawancara."}), 204, "review")
		expect(t, hr.do("POST", "/ai-interpretations/"+id+"/review", map[string]any{"verdict": ""}), 422, "verdict kosong")
		expect(t, hr.do("POST", "/ai-interpretations/"+id+"/review", map[string]any{"verdict": "setuju", "note": strings.Repeat("x", 2001)}), 422, "catatan 2001 karakter")
		expect(t, hr.do("POST", "/ai-interpretations/00000000-0000-0000-0000-000000000000/review", map[string]any{"verdict": "setuju"}), 404, "interpretasi tidak ada")
		expect(t, e.client().mustLogin("hr.ti@arunika.example").do("POST", "/ai-interpretations/"+id+"/review", map[string]any{"verdict": "setuju"}), 404, "HR unit lain")
		if n := e.count(`SELECT count(*) FROM ai_interpretation_reviews WHERE interpretation_id = $1`, id); n != 1 {
			t.Fatalf("catatan tersimpan = %d", n)
		}
	})
	t.Run("UAT-A06 model gagal: status failed, bisa diminta ulang, riwayat utuh", func(t *testing.T) {
		fail.Store(true)
		expect(t, hr.do("POST", path, nil), 202, "minta saat model rusak")
		e.worker.Drain(context.Background())
		if e.count(`SELECT count(*) FROM ai_interpretations WHERE attempt_id = $1 AND status = 'failed' AND error IS NOT NULL`, att) != 1 {
			t.Fatal("kegagalan model tidak tercatat")
		}
		fail.Store(false)
		expect(t, hr.do("POST", path, nil), 202, "minta ulang")
		e.worker.Drain(context.Background())
		if e.count(`SELECT count(*) FROM ai_interpretations WHERE attempt_id = $1 AND status = 'done'`, att) != 2 {
			t.Fatal("riwayat narasi tidak utuh setelah minta ulang")
		}
	})
	t.Run("UAT-A07 saklar dimatikan lagi: permintaan baru ditolak, riwayat tetap terbaca", func(t *testing.T) {
		admin := e.client().mustLogin("admin@arunika.example")
		cur := e.count(`SELECT max(version) FROM system_settings WHERE key = 'ai.enabled.psikotes.OPERATOR'`)
		expect(t, admin.do("PUT", "/admin/settings/ai.enabled.psikotes.OPERATOR", map[string]any{"value": false, "expectedVersion": cur, "reason": "Matikan lagi setelah uji"}), 200, "matikan")
		expectCode(t, hr.do("POST", path, nil), 409, "ai_disabled", "setelah dimatikan")
		if n := len(hr.do("GET", path, nil).Body["items"].([]any)); n < 3 {
			t.Fatalf("riwayat hilang: %d", n)
		}
	})
}
