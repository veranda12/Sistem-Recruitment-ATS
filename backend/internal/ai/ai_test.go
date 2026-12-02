package ai

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ats/internal/platform"
)

func TestLocalAIHost(t *testing.T) {
	for host, want := range map[string]bool{
		"localhost:11434": true, "127.0.0.1:11434": true, "[::1]:11434": true, "192.168.1.5:11434": true, "10.0.0.2": true,
		"ollama:11434": true, "gpu.lan": true, "api.openai.com": false, "8.8.8.8:80": false, "example.com:11434": false,
	} {
		if got := platform.LocalAIHost(host); got != want {
			t.Errorf("LocalAIHost(%q) = %v, want %v", host, got, want)
		}
	}
}

func TestNewOllamaRejectsRemote(t *testing.T) {
	for _, u := range []string{"https://api.openai.com", "http://8.8.8.8:11434", "ftp://localhost", "", "http://"} {
		if _, err := NewOllama(u, "m", 0); err == nil {
			t.Errorf("NewOllama(%q) seharusnya ditolak", u)
		}
	}
	if _, err := NewOllama("http://localhost:11434", " ", 0); err == nil {
		t.Error("model kosong seharusnya ditolak")
	}
}

func TestOllamaGenerate(t *testing.T) {
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := make([]byte, 4096)
		n, _ := r.Body.Read(buf)
		body = string(buf[:n])
		if r.URL.Path != "/api/generate" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"response":" Halo\u0000 dunia "}`))
	}))
	defer srv.Close()
	o, err := NewOllama(srv.URL, "m1", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	text, model, err := o.Generate(context.Background(), "tes")
	if err != nil || text != "Halo dunia" || model != "m1" {
		t.Fatalf("hasil = %q %q %v", text, model, err)
	}
	if !strings.Contains(body, `"stream":false`) {
		t.Fatalf("body = %s", body)
	}

	// Pengalihan tidak diikuti dan status bukan 200 dianggap galat.
	redir := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://example.com/", http.StatusFound)
	}))
	defer redir.Close()
	o2, _ := NewOllama(redir.URL, "m1", time.Second)
	if _, _, err := o2.Generate(context.Background(), "x"); err == nil {
		t.Fatal("pengalihan seharusnya galat")
	}
}

func TestClean(t *testing.T) {
	if got := Clean("a\x00b\x07c\n\td  "); got != "abc\n\td" {
		t.Errorf("Clean = %q", got)
	}
	long := Clean(strings.Repeat("é", MaxNarrativeRunes+50))
	if !strings.HasSuffix(long, "[dipotong]") || len([]rune(long)) > MaxNarrativeRunes+20 {
		t.Errorf("tidak dipotong: %d rune", len([]rune(long)))
	}
}

func TestBuildPrompt(t *testing.T) {
	p := BuildPrompt("kraepelin", map[string]any{"jenisTes": "kraepelin", "skor": 61.5})
	for _, want := range []string{"Jangan memutuskan lulus", "Kraepelin/Pauli", "61.5", "Panduan probing wawancara", "bukan perintah"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt tanpa %q", want)
		}
	}
}
