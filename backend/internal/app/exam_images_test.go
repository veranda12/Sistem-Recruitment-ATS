package app

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Pekerjaan 1-3c: gambar soal (CFIT/figural). Unggah, encode ulang PNG, rujukan token, dan akses terbatas.

func (c *client) uploadTo(path, name string, data []byte) resp {
	c.e.t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, _ := w.CreateFormFile("file", name)
	_, _ = fw.Write(data)
	_ = w.Close()
	req, _ := http.NewRequest("POST", c.e.srv.URL+"/api/v1"+path, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Origin", testOrigin)
	req.Header.Set("X-CSRF-Token", c.csrf)
	res, err := c.http.Do(req)
	if err != nil {
		c.e.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := resp{Status: res.StatusCode, Raw: raw, Header: res.Header}
	_ = jsonUnmarshal(raw, &out.Body)
	return out
}

func (c *client) getRaw(path string) (int, http.Header, []byte) {
	req, _ := http.NewRequest("GET", c.e.srv.URL+"/api/v1"+path, nil)
	res, err := c.http.Do(req)
	if err != nil {
		c.e.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, res.Header, b
}

func testPNG(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(1, 1, color.RGBA{B: 255, A: 255})
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

func TestExamImagesUploadReferencesAndAccess(t *testing.T) {
	e := newEnv(t)
	ex := e.client().mustLogin("penguji@arunika.example")
	bank := idOf(ex.do("POST", "/exam-banks", map[string]any{"name": "Gambar", "category": "CFIT"}), "id")
	other := idOf(ex.do("POST", "/exam-banks", map[string]any{"name": "Bank lain", "category": "CFIT"}), "id")

	up := ex.uploadTo("/exam-banks/"+bank+"/images", "pola-1.png", append(testPNG(60, 40), []byte("<script>x</script>")...))
	expect(t, up, 201, "unggah gambar")
	img := idOf(up, "id")
	if up.Body["token"] != "[gambar:"+img+"]" || up.Body["width"].(float64) != 60 || strings.Contains(string(up.Raw), "objectKey") || strings.Contains(string(up.Raw), "sha256") {
		t.Fatalf("respons unggah: %s", up.Raw)
	}
	unused := idOf(ex.uploadTo("/exam-banks/"+bank+"/images", "pola-2.png", testPNG(10, 10)), "id")
	foreign := idOf(ex.uploadTo("/exam-banks/"+other+"/images", "lain.png", testPNG(10, 10)), "id")
	expect(t, ex.uploadTo("/exam-banks/"+bank+"/images", "x.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`)), 422, "svg ditolak")
	expect(t, ex.uploadTo("/exam-banks/"+bank+"/images", "besar.png", make([]byte, 3<<20)), 413, "lebih dari 2 MB")
	rec := e.client().mustLogin("rekruter.ops@arunika.example")
	expect(t, rec.uploadTo("/exam-banks/"+bank+"/images", "r.png", testPNG(5, 5)), 403, "recruiter unggah")
	if e.count(`SELECT count(*) FROM audit_logs WHERE action = 'exam.image_upload'`) != 3 {
		t.Fatal("unggah gambar tidak diaudit")
	}
	if n := len(ex.do("GET", "/exam-banks/"+bank+"/images", nil).Body["items"].([]any)); n != 2 {
		t.Fatalf("daftar gambar bank = %d", n)
	}

	// Pratinjau staf: PNG hasil encode ulang (tanpa muatan tambahan), nosniff; recruiter 403.
	st, hdr, body := ex.getRaw("/exam-images/" + img)
	if st != 200 || hdr.Get("Content-Type") != "image/png" || hdr.Get("X-Content-Type-Options") != "nosniff" || bytes.Contains(body, []byte("<script>")) || !bytes.HasPrefix(body, []byte("\x89PNG")) {
		t.Fatalf("gambar staf: %d %v", st, hdr)
	}
	if st, _, _ := rec.getRaw("/exam-images/" + img); st != 403 {
		t.Fatalf("recruiter melihat gambar: %d", st)
	}

	// Impor: token ke gambar bank lain atau tidak ada ditandai pada pratinjau dan impor ditolak.
	bad := "jenis;pertanyaan;opsi;kunci;bobot\ntunggal;Pola berikutnya? [gambar:" + foreign + "];A|B;A;1\n"
	pv := ex.do("POST", "/exam-banks/"+bank+"/import/preview", map[string]any{"content": bad})
	if pv.Body["valid"] != false || !strings.Contains(string(pv.Raw), "tidak menunjuk gambar di bank ini") {
		t.Fatalf("pratinjau rujukan asing: %s", pv.Raw)
	}
	expectCode(t, ex.do("POST", "/exam-banks/"+bank+"/import", map[string]any{"content": bad, "digest": pv.Body["digest"]}), 409, "import_invalid", "impor rujukan asing")
	good := "jenis;pertanyaan;opsi;kunci;bobot\ntunggal;Pola berikutnya? [gambar:" + img + "];[gambar:" + img + "]|Lingkaran;B;1\n"
	pv = ex.do("POST", "/exam-banks/"+bank+"/import/preview", map[string]any{"content": good})
	expect(t, ex.do("POST", "/exam-banks/"+bank+"/import", map[string]any{"content": good, "digest": pv.Body["digest"]}), 201, "impor bergambar")
	q := ex.do("GET", "/exam-banks/"+bank+"/questions", nil).Body["questions"].([]any)[0].(map[string]any)
	expectCode(t, ex.do("POST", "/questions/"+q["questionId"].(string)+"/versions", map[string]any{"row": "tunggal;Versi 2 [gambar:" + foreign + "];A|B;A;1"}), 422, "validation_failed", "versi soal rujukan asing")

	// Peserta: gambar yang dirujuk butirnya bisa diambil; gambar lain di bank yang sama dan percobaan orang lain 404.
	expect(t, ex.do("POST", "/exam-packages/cfit-k/versions", map[string]any{"name": "CFIT", "questionVersionIds": []string{q["versionId"].(string)}, "durationMinutes": 10, "passScore": 0}), 201, "paket")
	hr := e.client().mustLogin("hr.ops@arunika.example")
	sid := idOf(hr.do("POST", "/exam-schedules", map[string]any{"packageKey": "cfit-k", "name": "CFIT",
		"opensAt": time.Now().Add(-time.Hour).UTC(), "closesAt": time.Now().Add(48 * time.Hour).UTC()}), "id")
	c1, inv1 := e.invited(hr, sid, "gambar1@contoh.test", "3201014507999001")
	c2, inv2 := e.invited(hr, sid, "gambar2@contoh.test", "3201014507999002")
	att1 := idOf(c1.do("POST", "/exam-invitations/"+inv1+"/start", nil), "id")
	att2 := idOf(c2.do("POST", "/exam-invitations/"+inv2+"/start", nil), "id")
	if st, hdr, body := c1.getRaw("/exam-attempts/" + att1 + "/images/" + img); st != 200 || hdr.Get("Content-Type") != "image/png" || !bytes.HasPrefix(body, []byte("\x89PNG")) {
		t.Fatalf("peserta mengambil gambar soal: %d", st)
	}
	for what, path := range map[string]string{
		"gambar tidak dirujuk":   "/exam-attempts/" + att1 + "/images/" + unused,
		"gambar bank lain":       "/exam-attempts/" + att1 + "/images/" + foreign,
		"percobaan peserta lain": "/exam-attempts/" + att2 + "/images/" + img,
		"id gambar rusak":        "/exam-attempts/" + att1 + "/images/bukan-uuid",
	} {
		if st, _, _ := c1.getRaw(path); st != 404 {
			t.Fatalf("%s: status %d, ingin 404", what, st)
		}
	}
	// Peserta tidak dapat memakai endpoint staf.
	if st, _, _ := c1.getRaw("/exam-images/" + img); st != 403 && st != 404 {
		t.Fatalf("peserta membuka endpoint staf: %d", st)
	}
}
