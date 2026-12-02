package exam

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"ats/db/sqlc"
	"ats/internal/ai"
	"ats/internal/auth"
	"ats/internal/platform"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TopicAIRequested: permintaan interpretasi AI diproses worker (LLM lokal bisa puluhan detik, tidak di request HTTP).
const TopicAIRequested = "exam.ai_requested"

// aiEnabled: saklar per track (ai.enabled.psikotes.<TRACK>), bawaan mati.
func (h *Handler) aiEnabled(ctx context.Context, track string) bool {
	var on bool
	_, _ = platform.EffectiveSetting(ctx, h.Q, h.OrgID, "ai.enabled.psikotes."+track, &on)
	return on
}

// aiScope memuat percobaan ujian psikotes dan memeriksa izin ai.interpretation pada scope lamarannya
// (di luar scope atau bukan psikotes 404, tanpa izin 403).
func (h *Handler) aiScope(c *gin.Context, attemptID uuid.UUID) (sqlc.AttemptApplicationScopeRow, string, bool) {
	var zero sqlc.AttemptApplicationScopeRow
	p := auth.Current(c)
	if !p.CanAny(auth.PermAIInterpretation) {
		platform.Fail(c, platform.ErrForbidden())
		return zero, "", false
	}
	ctx := c.Request.Context()
	sc, err := h.Q.AttemptApplicationScope(ctx, attemptID)
	if platform.IsNoRows(err) || (err == nil && sc.OrgID != h.OrgID) {
		platform.Fail(c, platform.ErrNotFound("Ujian tidak ditemukan."))
		return zero, "", false
	}
	if err != nil {
		platform.Fail(c, err)
		return zero, "", false
	}
	jobID := sc.JobID
	if !p.Can(auth.PermAIInterpretation, auth.Resource{Unit: sc.UnitID, Job: &jobID}) {
		platform.Fail(c, platform.ErrNotFound("Ujian tidak ditemukan."))
		return zero, "", false
	}
	items, err := h.Q.ListAttemptItems(ctx, attemptID)
	if err != nil {
		platform.Fail(c, err)
		return zero, "", false
	}
	kind := psikotesKind(items)
	if kind == "" {
		platform.Fail(c, platform.ErrNotFound("Ujian ini bukan psikotes."))
		return zero, "", false
	}
	return sc, kind, true
}

func psikotesKind(items []sqlc.ListAttemptItemsRow) string {
	kind := ""
	for _, it := range items {
		if generatedKinds[it.Kind] != "" || (it.Kind == "sikap" && kind == "") {
			kind = it.Kind
		}
	}
	return kind
}

// aiInput: ringkasan skor dan metrik tanpa identitas kandidat, satu-satunya data yang dikirim ke model lokal.
func (h *Handler) aiInput(ctx context.Context, sc sqlc.AttemptApplicationScopeRow, kind string, res sqlc.ExamResult) (map[string]any, error) {
	in := map[string]any{"jenisTes": kind, "track": sc.Track, "perluDitinjau": res.ReviewRequired}
	if res.Score != nil {
		in["skor"] = *res.Score
	}
	if res.Passed != nil {
		in["lulusAmbang"] = *res.Passed
	}
	if res.ManualCategory != nil {
		in["nilaiTinjauan"] = *res.ManualCategory
	}
	if len(res.Metrics) > 0 {
		var m map[string]any
		if json.Unmarshal(res.Metrics, &m) == nil {
			delete(m, "savedAt")
			in["metrik"] = m
		}
	}
	bs, err := h.Q.ApplicationBatteryResults(ctx, sc.ApplicationID)
	if err != nil {
		return nil, err
	}
	if len(bs) > 0 {
		list := make([]map[string]any, 0, len(bs))
		for _, b := range bs {
			list = append(list, map[string]any{"battery": b.BatteryKey, "versi": b.VersionNo, "skor": b.Score, "lulus": b.Passed, "komponen": json.RawMessage(b.Components)})
		}
		in["battery"] = list
	}
	return in, nil
}

// POST /exam-attempts/:id/interpretation (ai.interpretation): minta narasi AI. Selalu membuat baris baru (riwayat tetap).
func (h *Handler) RequestInterpretation(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	p := auth.Current(c)
	ctx := c.Request.Context()
	sc, kind, ok := h.aiScope(c, id)
	if !ok {
		return
	}
	if !h.AIConfigured {
		platform.Fail(c, platform.ErrConflict("ai_unavailable", "Interpretasi AI belum dikonfigurasi di server."))
		return
	}
	if !h.aiEnabled(ctx, sc.Track) {
		platform.Fail(c, platform.ErrConflict("ai_disabled", "Interpretasi AI belum dinyalakan untuk track ini."))
		return
	}
	res, err := h.Q.GetResult(ctx, id)
	if platform.IsNoRows(err) {
		platform.Fail(c, platform.ErrConflict("not_finalized", "Ujian belum selesai. Interpretasi tersedia setelah hasil terbentuk."))
		return
	}
	if err != nil {
		platform.Fail(c, err)
		return
	}
	input, err := h.aiInput(ctx, sc, kind, res)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	raw, _ := json.Marshal(input)
	var row sqlc.AiInterpretation
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		// Kunci percobaan agar dua permintaan serentak tidak sama-sama lolos pemeriksaan pending.
		if _, err := q.LockAttempt(ctx, id); err != nil {
			return err
		}
		pending, err := q.HasPendingAIInterpretation(ctx, id)
		if err != nil {
			return err
		}
		if pending {
			return platform.ErrConflict("already_pending", "Interpretasi sebelumnya masih diproses.")
		}
		row, err = q.InsertAIInterpretation(ctx, sqlc.InsertAIInterpretationParams{OrgID: h.OrgID, AttemptID: id, Input: raw, PromptVersion: ai.PromptVersion, CreatedBy: &p.UserID})
		if err != nil {
			return err
		}
		if _, err := platform.Enqueue(ctx, q, h.OrgID, TopicAIRequested, "ai_interpretation", row.ID.String(), map[string]any{"interpretationId": row.ID}); err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "exam.ai_request",
			TargetType: "ai_interpretation", TargetID: row.ID.String(), ScopeUnit: &sc.UnitID, RequestID: platform.RequestID(c),
			Detail: map[string]any{"attempt_id": id, "kind": kind, "prompt_version": ai.PromptVersion}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"id": row.ID, "status": row.Status})
}

// GET /exam-attempts/:id/interpretation (ai.interpretation): status fitur dan riwayat narasi beserta catatan peninjau.
func (h *Handler) ListInterpretations(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	sc, _, ok := h.aiScope(c, id)
	if !ok {
		return
	}
	rows, err := h.Q.ListAIInterpretations(ctx, id)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	revs, err := h.Q.ListAIReviews(ctx, ids)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	type review struct {
		ID           int64     `json:"id"`
		Verdict      string    `json:"verdict"`
		Note         string    `json:"note"`
		CreatedAt    time.Time `json:"createdAt"`
		ReviewerName string    `json:"reviewerName"`
	}
	byInterp := map[uuid.UUID][]review{}
	for _, r := range revs {
		byInterp[r.InterpretationID] = append(byInterp[r.InterpretationID], review{r.ID, r.Verdict, r.Note, r.CreatedAt, r.ReviewerName})
	}
	type item struct {
		ID            uuid.UUID       `json:"id"`
		Status        string          `json:"status"`
		Narrative     *string         `json:"narrative"`
		Model         *string         `json:"model"`
		PromptVersion int32           `json:"promptVersion"`
		Error         *string         `json:"error"`
		Input         json.RawMessage `json:"input"`
		CreatedByName *string         `json:"createdByName"`
		CreatedAt     time.Time       `json:"createdAt"`
		CompletedAt   *time.Time      `json:"completedAt"`
		Reviews       []review        `json:"reviews"`
	}
	items := make([]item, 0, len(rows))
	for _, r := range rows {
		rv := byInterp[r.ID]
		if rv == nil {
			rv = []review{}
		}
		items = append(items, item{r.ID, r.Status, r.Narrative, r.Model, r.PromptVersion, r.Error, json.RawMessage(r.Input), r.CreatedByName, r.CreatedAt, r.CompletedAt, rv})
	}
	noStore(c)
	c.JSON(http.StatusOK, gin.H{"configured": h.AIConfigured, "enabled": h.AIConfigured && h.aiEnabled(ctx, sc.Track), "model": h.AIModel, "items": items})
}

// POST /ai-interpretations/:id/review {verdict, note} (ai.interpretation): catatan peninjau atas narasi selesai; append-only.
func (h *Handler) ReviewInterpretation(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var req struct {
		Verdict string `json:"verdict"`
		Note    string `json:"note"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	req.Note = strings.TrimSpace(req.Note)
	if req.Verdict != "setuju" && req.Verdict != "tidak_setuju" {
		platform.Fail(c, platform.ErrValidation(map[string]string{"verdict": "Pilih setuju atau tidak setuju."}))
		return
	}
	if utf8.RuneCountInString(req.Note) > 2000 {
		platform.Fail(c, platform.ErrValidation(map[string]string{"note": "Catatan maksimal 2000 karakter."}))
		return
	}
	ctx := c.Request.Context()
	in, err := h.Q.GetAIInterpretation(ctx, id)
	if platform.IsNoRows(err) || (err == nil && in.OrgID != h.OrgID) {
		platform.Fail(c, platform.ErrNotFound("Interpretasi tidak ditemukan."))
		return
	}
	if err != nil {
		platform.Fail(c, err)
		return
	}
	sc, _, ok := h.aiScope(c, in.AttemptID)
	if !ok {
		return
	}
	if in.Status != "done" {
		platform.Fail(c, platform.ErrConflict("not_done", "Hanya narasi yang sudah selesai yang dapat ditinjau."))
		return
	}
	p := auth.Current(c)
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		if err := q.InsertAIReview(ctx, sqlc.InsertAIReviewParams{OrgID: h.OrgID, InterpretationID: id, Verdict: req.Verdict, Note: req.Note, ReviewerID: p.UserID}); err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "exam.ai_review",
			TargetType: "ai_interpretation", TargetID: id.String(), ScopeUnit: &sc.UnitID, RequestID: platform.RequestID(c),
			Detail: map[string]any{"verdict": req.Verdict}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// RunInterpretation memproses event exam.ai_requested. Model dipanggil di luar transaksi; kegagalan model dicatat sebagai
// status failed (tanpa retry otomatis, peninjau dapat meminta ulang). Hanya galat basis data yang dikembalikan agar outbox mengulang.
func RunInterpretation(ctx context.Context, pool *pgxpool.Pool, gen ai.Generator, payload []byte) error {
	var p struct {
		InterpretationID uuid.UUID `json:"interpretationId"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	q := sqlc.New(pool)
	row, err := q.GetAIInterpretation(ctx, p.InterpretationID)
	if err != nil {
		return err
	}
	if row.Status != "pending" {
		return nil
	}
	var input map[string]any
	_ = json.Unmarshal(row.Input, &input)
	kind, _ := input["jenisTes"].(string)

	var narrative, model string
	var genErr error
	if gen == nil {
		genErr = errors.New("generator AI belum dikonfigurasi di worker")
	} else {
		narrative, model, genErr = gen.Generate(ctx, ai.BuildPrompt(kind, input))
		if model == "" {
			model = gen.Model()
		}
	}
	if genErr != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	return platform.WithTx(ctx, pool, func(tx pgx.Tx) error {
		q := sqlc.New(tx)
		cur, err := q.LockAIInterpretation(ctx, p.InterpretationID)
		if err != nil {
			return err
		}
		if cur.Status != "pending" {
			return nil
		}
		action, detail := "exam.ai_done", map[string]any{"attempt_id": cur.AttemptID, "model": model}
		if genErr != nil {
			slog.Warn("interpretasi AI gagal", "interpretation_id", cur.ID.String(), "err", genErr.Error())
			msg := ai.ErrorText(genErr)
			if err := q.FailAIInterpretation(ctx, sqlc.FailAIInterpretationParams{ID: cur.ID, Error: &msg, Model: &model}); err != nil {
				return err
			}
			action, detail["error"] = "exam.ai_failed", msg
		} else if err := q.CompleteAIInterpretation(ctx, sqlc.CompleteAIInterpretationParams{ID: cur.ID, Narrative: &narrative, Model: &model}); err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: cur.OrgID, ActorKind: "system", Action: action,
			TargetType: "ai_interpretation", TargetID: cur.ID.String(), Detail: detail})
	})
}
