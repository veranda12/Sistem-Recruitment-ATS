package exam

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/google/uuid"
)

func pngOf(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		img.Set(x, h/2, color.RGBA{R: 200, A: 255})
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

func TestImageRefs(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	refs := imageRefs("Pola berikutnya? [gambar:"+a.String()+"]", `[{"id":"a","text":"[gambar:`+b.String()+`]"}]`, "[gambar:"+a.String()+"] lagi", "[gambar:bukan-uuid-sama-sekali-xxxxxxxxxxxx]")
	if len(refs) != 2 || refs[0] != a || refs[1] != b {
		t.Fatalf("rujukan = %v", refs)
	}
	if len(imageRefs("tanpa gambar", "[gambar:]")) != 0 {
		t.Fatal("teks tanpa token menghasilkan rujukan")
	}
}

func TestReencodePNG(t *testing.T) {
	out, w, h, err := reencodePNG(pngOf(40, 30))
	if err != nil || w != 40 || h != 30 || !bytes.HasPrefix(out, []byte("\x89PNG")) {
		t.Fatalf("png: %v %dx%d", err, w, h)
	}
	// JPEG juga diterima dan disimpan sebagai PNG.
	var jb bytes.Buffer
	_ = jpeg.Encode(&jb, image.NewGray(image.Rect(0, 0, 10, 12)), nil)
	if out, w, h, err := reencodePNG(jb.Bytes()); err != nil || w != 10 || h != 12 || !bytes.HasPrefix(out, []byte("\x89PNG")) {
		t.Fatalf("jpeg: %v", err)
	}
	// Muatan tambahan setelah gambar (polyglot) terbuang karena gambar disimpan ulang.
	poly := append(pngOf(8, 8), []byte("<script>alert(1)</script>")...)
	if out, _, _, err := reencodePNG(poly); err != nil || bytes.Contains(out, []byte("<script>")) {
		t.Fatalf("muatan tersembunyi tidak terbuang: %v", err)
	}
	// Bukan gambar, SVG, dan GIF ditolak sebagai format.
	for name, data := range map[string][]byte{"teks": []byte("halo"), "svg": []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`), "gif": []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;")} {
		if _, _, _, err := reencodePNG(data); err != errImageFormat {
			t.Fatalf("%s: galat = %v, ingin errImageFormat", name, err)
		}
	}
	// Dimensi dari header diperiksa sebelum dekode penuh.
	if _, _, _, err := reencodePNG(pngOf(2001, 1)); err == nil || err == errImageFormat {
		t.Fatalf("gambar 2001 px harus ditolak karena dimensi: %v", err)
	}
}

func TestSafeImageName(t *testing.T) {
	for in, want := range map[string]string{`C:\x\pola 1.png`: "pola 1.png", "../../etc/passwd": "passwd", "a<b>.png": "a_b_.png", "": "gambar", ".": "gambar"} {
		if got := safeImageName(in); got != want {
			t.Fatalf("safeImageName(%q) = %q, ingin %q", in, got, want)
		}
	}
}
