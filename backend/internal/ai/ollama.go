// Package ai: interpretasi hasil psikotes oleh LLM lokal (Ollama). Data hanya dikirim ke server lokal/jaringan privat
// (BRD K-16); keluaran bahan peninjau manusia, tidak pernah mengubah skor, lulus, atau tahap.
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"ats/internal/platform"
)

const (
	// maxResponseBytes membatasi respons yang dibaca dari server model.
	maxResponseBytes = 1 << 20
	// MaxNarrativeRunes membatasi narasi yang disimpan (CHECK basis data: 20000 karakter).
	MaxNarrativeRunes = 8000
)

// Generator menghasilkan teks dari prompt. Antarmuka kecil agar worker dan test dapat memakai pengganti.
type Generator interface {
	Generate(ctx context.Context, prompt string) (text, model string, err error)
	Model() string
}

// Ollama memanggil POST {URL}/api/generate tanpa streaming.
type Ollama struct {
	url     string
	model   string
	timeout time.Duration
	http    *http.Client
}

// NewOllama menolak alamat non-lokal, sehingga konfigurasi yang salah tidak mengirim data ke layanan publik.
func NewOllama(rawURL, model string, timeout time.Duration) (*Ollama, error) {
	u, err := url.Parse(strings.TrimRight(rawURL, "/"))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, errors.New("alamat Ollama tidak valid")
	}
	if !platform.LocalAIHost(u.Host) {
		return nil, errors.New("alamat Ollama harus server lokal atau jaringan privat")
	}
	if strings.TrimSpace(model) == "" {
		return nil, errors.New("model Ollama wajib diisi")
	}
	if timeout <= 0 {
		timeout = 3 * time.Minute
	}
	return &Ollama{url: u.String(), model: model, timeout: timeout, http: &http.Client{
		// Jangan ikuti pengalihan: server lokal tidak seharusnya mengarahkan data ke tempat lain.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

func (o *Ollama) Model() string { return o.model }

func (o *Ollama) Generate(ctx context.Context, prompt string) (string, string, error) {
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()
	body, _ := json.Marshal(map[string]any{"model": o.model, "prompt": prompt, "stream": false, "options": map[string]any{"temperature": 0.2}})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.url+"/api/generate", bytes.NewReader(body))
	if err != nil {
		return "", o.model, err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := o.http.Do(req)
	if err != nil {
		return "", o.model, fmt.Errorf("server model tidak dapat dihubungi: %w", err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes+1))
	if err != nil {
		return "", o.model, fmt.Errorf("respons model terputus: %w", err)
	}
	if len(raw) > maxResponseBytes {
		return "", o.model, errors.New("respons model terlalu besar")
	}
	if res.StatusCode != http.StatusOK {
		return "", o.model, fmt.Errorf("server model menjawab %d", res.StatusCode)
	}
	var out struct {
		Response string `json:"response"`
		Error    string `json:"error"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", o.model, errors.New("respons model tidak dapat dibaca")
	}
	if out.Error != "" {
		return "", o.model, errors.New("model melaporkan galat")
	}
	text := Clean(out.Response)
	if text == "" {
		return "", o.model, errors.New("model tidak menghasilkan narasi")
	}
	return text, o.model, nil
}

// Clean membuang karakter kontrol (selain baris baru dan tab), merapikan spasi, dan memotong narasi terlalu panjang.
func Clean(s string) string {
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if unicode.IsControl(r) || r == '�' {
			return -1
		}
		return r
	}, s)
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > MaxNarrativeRunes {
		s = strings.TrimSpace(string(r[:MaxNarrativeRunes])) + "\n[dipotong]"
	}
	return s
}
