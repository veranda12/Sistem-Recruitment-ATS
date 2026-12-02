package app

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"ats/db/sqlc"
	"ats/internal/ai"
	"ats/internal/exam"
)

// Pekerjaan 1-5: interpretasi AI hasil psikotes (Ollama lokal palsu).

// aiFixture: hasil Ketelitian selesai + server Ollama palsu. Mengembalikan HR, id attempt, penghitung panggilan, dan saklar galat model.
func (e *env) aiFixture(t *testing.T) (hr *client, att string, calls *atomic.Int32, fail *atomic.Bool, prompts *[]string) {
	t.Helper()
	calls, fail, prompts = &atomic.Int32{}, &atomic.Bool{}, &[]string{}
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		b, _ := io.ReadAll(r.Body)
		var req struct {
			Prompt string `json:"prompt"`
		}
		_ = json.Unmarshal(b, &req)
		*prompts = append(*prompts, req.Prompt)
		if fail.Load() {
			http.Error(w, "model gagal", http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"response": "Ringkasan: stabil.\nKekuatan: teliti.\nPerhatian: -\nPanduan probing wawancara: 1. Ceritakan."})
	}))
	t.Cleanup(fake.Close)
	e.cfg.AIOllamaURL, e.cfg.AIOllamaModel = fake.URL, "model-uji"
	e.rebuildServer()
	gen, err := ai.NewOllama(fake.URL, "model-uji", 0)
	if err != nil {
		t.Fatal(err)
	}
	// Jalur sungguhan WorkerHandler untuk topik AI (notify tidak dipakai topik ini); topik lain tetap ke handler env.
	orig, withAI := e.worker.Handle, WorkerHandler(e.pool, nil, e.cfg.ObjectDir, testScanner, gen)
	e.worker.Handle = func(ctx context.Context, ev sqlc.Outbox) error {
		if ev.Topic == exam.TopicAIRequested {
			return withAI(ctx, ev)
		}
		return orig(ctx, ev)
	}

	hr, sid := e.ketelitianPackage("tes-ai", 25, 120, 10, 40)
	c1, inv1 := e.invited(hr, sid, "ai1@contoh.test", "3201014507997011")
	st := c1.do("POST", "/exam-invitations/"+inv1+"/start", nil)
	expect(t, st, 201, "mulai")
	att = idOf(st, "id")
	pages := kPages(t, st)
	expect(t, save(c1, att, "ai-save-0001", marksAns(pages[0].item, 0, pages[0].keys)), 200, "simpan")
	rev := int(c1.do("GET", "/exam-attempts/"+att, nil).Body["revision"].(float64))
	expect(t, c1.do("POST", "/exam-attempts/"+att+"/submit", map[string]any{"expectedRevision": rev}, "Idempotency-Key", "ai-submit-1"), 200, "kirim")
	return hr, att, calls, fail, prompts
}

func (e *env) setAISwitch(t *testing.T, on bool, ver int) {
	t.Helper()
	admin := e.client().mustLogin("admin@arunika.example")
	expect(t, admin.do("PUT", "/admin/settings/ai.enabled.psikotes.OPERATOR", map[string]any{"value": on, "expectedVersion": ver, "reason": "Uji interpretasi AI"}), 200, "saklar AI")
}

func TestAIInterpretation(t *testing.T) {
	e := newEnv(t)
	hr, att, calls, fail, prompts := e.aiFixture(t)
	ctx := context.Background()

	before := e.scalarText(`SELECT score::text || passed::text || status FROM exam_results WHERE attempt_id = $1`, att)
	stageBefore := e.scalarText(`SELECT string_agg(stage_key || status, ',' ORDER BY id) FROM job_applications`)

	// Saklar bawaan mati: tidak ada panggilan model.
	g := hr.do("GET", "/exam-attempts/"+att+"/interpretation", nil)
	expect(t, g, 200, "status")
	if g.Body["configured"] != true || g.Body["enabled"] != false {
		t.Fatalf("status awal: %s", g.Raw)
	}
	expectCode(t, hr.do("POST", "/exam-attempts/"+att+"/interpretation", nil), 409, "ai_disabled", "saklar mati")

	// Hak akses: recruiter 403; ujian bukan psikotes 404.
	rec := e.client().mustLogin("rekruter.ops@arunika.example")
	expect(t, rec.do("POST", "/exam-attempts/"+att+"/interpretation", nil), 403, "recruiter")
	expect(t, rec.do("GET", "/exam-attempts/"+att+"/interpretation", nil), 403, "recruiter baca")

	e.setAISwitch(t, true, 0)
	req := hr.do("POST", "/exam-attempts/"+att+"/interpretation", nil)
	expect(t, req, 202, "minta interpretasi")
	id := idOf(req, "id")
	expectCode(t, hr.do("POST", "/exam-attempts/"+att+"/interpretation", nil), 409, "already_pending", "masih diproses")
	expectCode(t, hr.do("POST", "/ai-interpretations/"+id+"/review", map[string]any{"verdict": "setuju"}), 409, "not_done", "belum selesai")
	if calls.Load() != 0 {
		t.Fatal("model dipanggil di dalam request HTTP")
	}

	e.worker.Drain(ctx)
	if calls.Load() != 1 {
		t.Fatalf("panggilan model = %d", calls.Load())
	}
	list := hr.do("GET", "/exam-attempts/"+att+"/interpretation", nil)
	items := list.Body["items"].([]any)
	it := items[0].(map[string]any)
	if list.Body["enabled"] != true || it["status"] != "done" || it["model"] != "model-uji" || !strings.Contains(it["narrative"].(string), "Ringkasan") {
		t.Fatalf("narasi: %s", list.Raw)
	}

	// Prompt hanya berisi skor dan metrik, tanpa identitas.
	p := (*prompts)[0]
	for _, leak := range []string{"ai1@contoh.test", "3201014507997011", "Ketelitian tes-ai"} {
		if strings.Contains(p, leak) {
			t.Fatalf("prompt memuat %q", leak)
		}
	}
	if !strings.Contains(p, "Ketelitian dan Kecepatan") || !strings.Contains(p, `"track": "OPERATOR"`) {
		t.Fatalf("prompt: %s", p)
	}

	// Narasi immutable.
	if _, err := e.pool.Exec(ctx, `UPDATE ai_interpretations SET narrative = 'diubah' WHERE id = $1`, id); err == nil {
		t.Fatal("narasi dapat diubah")
	}
	if _, err := e.pool.Exec(ctx, `DELETE FROM ai_interpretations WHERE id = $1`, id); err == nil {
		t.Fatal("narasi dapat dihapus")
	}

	// Catatan peninjau.
	expect(t, hr.do("POST", "/ai-interpretations/"+id+"/review", map[string]any{"verdict": "mungkin"}), 422, "verdict salah")
	expect(t, hr.do("POST", "/ai-interpretations/"+id+"/review", map[string]any{"verdict": "setuju", "note": "Sesuai pengamatan."}), 204, "review")
	if rv := hr.do("GET", "/exam-attempts/"+att+"/interpretation", nil).Body["items"].([]any)[0].(map[string]any)["reviews"].([]any); len(rv) != 1 {
		t.Fatalf("review = %v", rv)
	}
	expect(t, rec.do("POST", "/ai-interpretations/"+id+"/review", map[string]any{"verdict": "setuju"}), 403, "recruiter review")

	// Model gagal: baris failed, riwayat lama utuh, request baru diizinkan.
	fail.Store(true)
	expect(t, hr.do("POST", "/exam-attempts/"+att+"/interpretation", nil), 202, "minta ulang")
	e.worker.Drain(ctx)
	if n := e.count(`SELECT count(*) FROM ai_interpretations WHERE attempt_id = $1 AND status = 'failed' AND error IS NOT NULL AND narrative IS NULL`, att); n != 1 {
		t.Fatalf("baris gagal = %d", n)
	}
	if n := e.count(`SELECT count(*) FROM ai_interpretations WHERE attempt_id = $1 AND status = 'done'`, att); n != 1 {
		t.Fatal("narasi lama berubah")
	}

	// Skor, lulus, dan tahap lamaran tidak berubah; semua tindakan diaudit.
	if e.scalarText(`SELECT score::text || passed::text || status FROM exam_results WHERE attempt_id = $1`, att) != before ||
		e.scalarText(`SELECT string_agg(stage_key || status, ',' ORDER BY id) FROM job_applications`) != stageBefore {
		t.Fatal("interpretasi mengubah hasil atau tahap")
	}
	for _, a := range []string{"exam.ai_request", "exam.ai_done", "exam.ai_failed", "exam.ai_review"} {
		if e.count(`SELECT count(*) FROM audit_logs WHERE action = $1`, a) < 1 {
			t.Fatalf("audit %s tidak ada", a)
		}
	}
}

func TestAIUnavailableWithoutServer(t *testing.T) {
	e := newEnv(t)
	hr, sid := e.ketelitianPackage("tes-ai2", 25, 120, 10, 40)
	c1, inv1 := e.invited(hr, sid, "ai2@contoh.test", "3201014507997012")
	st := c1.do("POST", "/exam-invitations/"+inv1+"/start", nil)
	att := idOf(st, "id")
	e.setAISwitch(t, true, 0)
	expectCode(t, hr.do("POST", "/exam-attempts/"+att+"/interpretation", nil), 409, "ai_unavailable", "tanpa server model")
	g := hr.do("GET", "/exam-attempts/"+att+"/interpretation", nil)
	if g.Body["configured"] != false || g.Body["enabled"] != false {
		t.Fatalf("status: %s", g.Raw)
	}
}
