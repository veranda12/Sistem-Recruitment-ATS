package exam

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strings"

	"ats/db/sqlc"
	"ats/internal/auth"
	"ats/internal/platform"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Assessment Battery (pekerjaan 1-4, BRD K-08, UAT-40). Battery = beberapa subtes (paket ujian) dengan bobot dan
// cut-off, dikonfigurasi HR per track tanpa coding. Subtes dijadwalkan terpisah. Saat semua hasil subtes sebuah lamaran
// dirilis dan setiap hasil yang wajib ditinjau sudah diberi nilai tinjauan, hasil battery dihitung sekali dan memicu
// workflow (event TopicBattery, kunci assessment = kunci battery). Lulus = skor berbobot >= ambang DAN setiap subtes
// >= cut-off-nya.

const TopicBattery = "exam.battery_completed"

// Nilai tinjauan manusia (keputusan 1-4): kategori tetap agar konsisten antarpenilai.
var reviewCategories = map[string]float64{"kurang": 40, "cukup": 60, "baik": 80, "baik_sekali": 100}

type BatteryComponent struct {
	PackageKey string  `json:"packageKey"`
	Weight     float64 `json:"weight"`
	Cutoff     float64 `json:"cutoff"`
}

func validateComponents(cs []BatteryComponent) string {
	if len(cs) < 1 || len(cs) > 10 {
		return "Battery berisi 1 sampai 10 subtes."
	}
	seen := map[string]bool{}
	for _, c := range cs {
		if c.PackageKey == "" || seen[c.PackageKey] {
			return "Setiap subtes wajib paket berbeda."
		}
		seen[c.PackageKey] = true
		if c.Weight <= 0 || c.Weight > 100 || math.IsNaN(c.Weight) {
			return fmt.Sprintf("Bobot subtes %s lebih dari 0 sampai 100.", c.PackageKey)
		}
		if c.Cutoff < 0 || c.Cutoff > 100 || math.IsNaN(c.Cutoff) {
			return fmt.Sprintf("Cut-off subtes %s 0 sampai 100.", c.PackageKey)
		}
	}
	return ""
}

// ComponentResult: nilai subtes yang dipakai battery beserta asalnya.
type ComponentResult struct {
	PackageKey string     `json:"packageKey"`
	Weight     float64    `json:"weight"`
	Cutoff     float64    `json:"cutoff"`
	Score      float64    `json:"score"`
	Source     string     `json:"source"` // otomatis | tinjauan
	Passed     bool       `json:"passed"`
	AttemptID  *uuid.UUID `json:"attemptId,omitempty"`
}

// componentValue: nilai subtes dari hasil rilis terbaru. Hasil wajib ditinjau memakai nilai tinjauan; tanpa nilai
// (belum ditinjau atau esai belum dinilai) subtes belum lengkap.
func componentValue(r sqlc.ApplicationReleasedResultsRow) (float64, string, bool) {
	if r.ReviewRequired {
		if r.ManualScore == nil {
			return 0, "", false
		}
		return *r.ManualScore, "tinjauan", true
	}
	if r.Score == nil {
		return 0, "", false
	}
	return *r.Score, "otomatis", true
}

// ScoreBattery: fungsi murni. ok=false bila ada subtes yang belum lengkap.
func ScoreBattery(cs []BatteryComponent, passScore float64, latest map[string]sqlc.ApplicationReleasedResultsRow) (score float64, passed bool, out []ComponentResult, ok bool) {
	var sum, wsum float64
	passed = true
	for _, c := range cs {
		r, has := latest[c.PackageKey]
		if !has {
			return 0, false, nil, false
		}
		v, src, done := componentValue(r)
		if !done {
			return 0, false, nil, false
		}
		att := r.AttemptID
		cr := ComponentResult{PackageKey: c.PackageKey, Weight: c.Weight, Cutoff: c.Cutoff, Score: v, Source: src, Passed: v >= c.Cutoff, AttemptID: &att}
		passed = passed && cr.Passed
		sum += v * c.Weight
		wsum += c.Weight
		out = append(out, cr)
	}
	score = math.Round(sum/wsum*100) / 100
	return score, passed && score >= passScore, out, true
}

// EvaluateBatteries menghitung hasil battery untuk satu lamaran bila subtes sudah lengkap. Dipanggil di transaksi
// rilis nilai, pemberian nilai tinjauan, dan penilaian esai setelah rilis. Hasil per (lamaran, versi battery) dibuat
// sekali; event workflow hanya ditulis saat baris baru dibuat, sehingga pemanggilan ulang aman.
func EvaluateBatteries(ctx context.Context, q *sqlc.Queries, orgID, applicationID uuid.UUID) (int, error) {
	versions, err := q.LatestBatteryVersions(ctx, orgID)
	if err != nil || len(versions) == 0 {
		return 0, err
	}
	rows, err := q.ApplicationReleasedResults(ctx, applicationID)
	if err != nil {
		return 0, err
	}
	latest := map[string]sqlc.ApplicationReleasedResultsRow{}
	for _, r := range rows {
		if _, ok := latest[r.PackageKey]; !ok {
			latest[r.PackageKey] = r // terurut terbaru dulu
		}
	}
	n := 0
	for _, v := range versions {
		var cs []BatteryComponent
		if err := json.Unmarshal(v.Components, &cs); err != nil {
			return n, err
		}
		if !slices.ContainsFunc(cs, func(c BatteryComponent) bool { _, ok := latest[c.PackageKey]; return ok }) {
			continue
		}
		score, passed, detail, ok := ScoreBattery(cs, v.PassScore, latest)
		if !ok {
			continue
		}
		db, _ := json.Marshal(detail)
		created, err := q.InsertBatteryResult(ctx, sqlc.InsertBatteryResultParams{OrgID: orgID, ApplicationID: applicationID, BatteryVersionID: v.ID,
			Score: score, Passed: passed, Components: db})
		if err != nil {
			return n, err
		}
		if created == 0 {
			continue
		}
		payload := map[string]any{"applicationId": applicationID, "assessmentKey": v.BatteryKey, "score": score, "passed": passed,
			"pendingManual": false, "batteryVersionId": v.ID}
		if _, err := platform.Enqueue(ctx, q, orgID, TopicBattery, "application", applicationID.String(), payload); err != nil {
			return n, err
		}
		if err := platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: orgID, ActorKind: "system", Action: "exam.battery_result",
			TargetType: "application", TargetID: applicationID.String(), Detail: map[string]any{"battery": v.BatteryKey, "version": v.VersionNo, "score": score, "passed": passed}}); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// ---- HTTP ----

type batteryReq struct {
	Name       string             `json:"name"`
	Track      *string            `json:"track"`
	Components []BatteryComponent `json:"components"`
	PassScore  float64            `json:"passScore"`
}

// GET /batteries (exams.manage)
func (h *Handler) ListBatteries(c *gin.Context) {
	rows, err := h.Q.ListBatteries(c.Request.Context(), h.OrgID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	type item struct {
		sqlc.ListBatteriesRow
		Components json.RawMessage `json:"components"`
	}
	out := []item{}
	for _, r := range rows {
		cs := json.RawMessage(r.Components)
		if len(cs) == 0 {
			cs = json.RawMessage("null")
		}
		out = append(out, item{r, cs})
	}
	c.JSON(http.StatusOK, gin.H{"items": out})
}

// POST /batteries/:key/versions: versi battery immutable (membuat battery bila belum ada). Subtes harus paket terbit.
func (h *Handler) PublishBatteryVersion(c *gin.Context) {
	p := auth.Current(c)
	key := c.Param("key")
	var req batteryReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	f := map[string]string{}
	if msg := validateComponents(req.Components); msg != "" {
		f["components"] = msg
	}
	if req.PassScore < 0 || req.PassScore > 100 {
		f["passScore"] = "Ambang battery 0 sampai 100."
	}
	if req.Track != nil && *req.Track != "" && !slices.Contains([]string{"OPERATOR", "STAFF", "MT_S1_D4"}, *req.Track) {
		f["track"] = "Track tidak dikenal."
	}
	if len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	if req.Track != nil && *req.Track == "" {
		req.Track = nil
	}
	ctx := c.Request.Context()
	var v sqlc.BatteryVersion
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		for _, cmp := range req.Components {
			pkg, err := q.GetExamPackageByKey(ctx, sqlc.GetExamPackageByKeyParams{OrgID: h.OrgID, Key: cmp.PackageKey})
			if platform.IsNoRows(err) {
				return platform.ErrValidation(map[string]string{"components": fmt.Sprintf("Paket %s tidak ditemukan.", cmp.PackageKey)})
			}
			if err != nil {
				return err
			}
			if _, err := q.LatestPackageVersion(ctx, pkg.ID); err != nil {
				return platform.ErrValidation(map[string]string{"components": fmt.Sprintf("Paket %s belum memiliki versi terbit.", cmp.PackageKey)})
			}
		}
		b, err := q.GetBatteryByKey(ctx, sqlc.GetBatteryByKeyParams{OrgID: h.OrgID, Key: key})
		if platform.IsNoRows(err) {
			if l := len(strings.TrimSpace(req.Name)); l < 2 || l > 200 {
				return platform.ErrValidation(map[string]string{"name": "Nama battery wajib untuk battery baru (2 sampai 200 karakter)."})
			}
			b, err = q.CreateBattery(ctx, sqlc.CreateBatteryParams{OrgID: h.OrgID, Key: key, Name: strings.TrimSpace(req.Name), Track: req.Track})
			if err != nil {
				return platform.ErrValidation(map[string]string{"key": "Kunci battery hanya huruf kecil, angka, dan tanda hubung."})
			}
		} else if err != nil {
			return err
		}
		if _, err := q.GetExamPackageByKey(ctx, sqlc.GetExamPackageByKeyParams{OrgID: h.OrgID, Key: key}); err == nil {
			return platform.ErrValidation(map[string]string{"key": "Kunci battery tidak boleh sama dengan kunci paket ujian."})
		}
		if _, err := q.LockBattery(ctx, b.ID); err != nil {
			return err
		}
		no, err := q.NextBatteryVersionNo(ctx, b.ID)
		if err != nil {
			return err
		}
		cs, _ := json.Marshal(req.Components)
		v, err = q.InsertBatteryVersion(ctx, sqlc.InsertBatteryVersionParams{OrgID: h.OrgID, BatteryID: b.ID, VersionNo: no, Components: cs, PassScore: req.PassScore, PublishedBy: &p.UserID})
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "exam.battery_publish",
			TargetType: "assessment_battery", TargetID: b.ID.String(), RequestID: platform.RequestID(c),
			Detail: map[string]any{"version": no, "components": req.Components, "pass_score": req.PassScore}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": v.ID, "versionNo": v.VersionNo})
}

// GET /batteries/:key/results (exams.manage): hasil battery dalam scope applications.read pemanggil.
func (h *Handler) BatteryResults(c *gin.Context) {
	p := auth.Current(c)
	ctx := c.Request.Context()
	b, err := h.Q.GetBatteryByKey(ctx, sqlc.GetBatteryByKeyParams{OrgID: h.OrgID, Key: c.Param("key")})
	if platform.IsNoRows(err) {
		platform.Fail(c, platform.ErrNotFound("Battery tidak ditemukan."))
		return
	}
	if err != nil {
		platform.Fail(c, err)
		return
	}
	rows, err := h.Q.ListBatteryResults(ctx, b.ID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	type item struct {
		ID            uuid.UUID       `json:"id"`
		ApplicationID uuid.UUID       `json:"applicationId"`
		CandidateName string          `json:"candidateName"`
		JobTitle      string          `json:"jobTitle"`
		VersionNo     int32           `json:"versionNo"`
		Score         float64         `json:"score"`
		Passed        bool            `json:"passed"`
		Components    json.RawMessage `json:"components"`
		ComputedAt    any             `json:"computedAt"`
	}
	out := []item{}
	for _, r := range rows {
		jobID := r.JobID
		if !p.Can(auth.PermApplicationsRead, auth.Resource{Unit: r.UnitID, Job: &jobID}) {
			continue
		}
		out = append(out, item{r.ID, r.ApplicationID, r.CandidateName, r.JobTitle, r.VersionNo, r.Score, r.Passed, json.RawMessage(r.Components), r.ComputedAt})
	}
	c.JSON(http.StatusOK, gin.H{"battery": b, "items": out})
}

// POST /exam-attempts/:id/review-score {category}: nilai tinjauan untuk hasil wajib ditinjau (exams.manage/exams.grade).
// Kategori tetap (kurang 40, cukup 60, baik 80, baik sekali 100). Perubahan dicatat di audit dengan nilai lama.
// Bila hasil sudah dirilis, battery lamaran itu dievaluasi ulang.
func (h *Handler) ReviewScore(c *gin.Context) {
	p := auth.Current(c)
	if !p.CanAny(auth.PermExamsManage) && !p.CanAny(auth.PermExamsGrade) {
		platform.Fail(c, platform.ErrForbidden())
		return
	}
	id, ok := paramID(c)
	if !ok {
		return
	}
	var req struct {
		Category string `json:"category"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	val, known := reviewCategories[req.Category]
	if !known {
		platform.Fail(c, platform.ErrValidation(map[string]string{"category": "Pilih kategori: kurang, cukup, baik, atau baik_sekali."}))
		return
	}
	ctx := c.Request.Context()
	var res sqlc.ExamResult
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		cur, err := q.LockResult(ctx, id)
		if platform.IsNoRows(err) || (err == nil && cur.OrgID != h.OrgID) {
			return platform.ErrNotFound("Hasil ujian tidak ditemukan.")
		}
		if err != nil {
			return err
		}
		if !cur.ReviewRequired {
			return platform.ErrConflict("not_review_required", "Hasil ini tidak memerlukan nilai tinjauan.")
		}
		res, err = q.SetManualScore(ctx, sqlc.SetManualScoreParams{AttemptID: id, ManualScore: &val, ManualCategory: &req.Category, ManualBy: &p.UserID})
		if err != nil {
			return err
		}
		if err := platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "exam.review_score",
			TargetType: "exam_attempt", TargetID: id.String(), RequestID: platform.RequestID(c),
			Detail: map[string]any{"category": req.Category, "score": val, "previous_category": cur.ManualCategory, "previous_score": cur.ManualScore}}); err != nil {
			return err
		}
		if res.Status == "released" {
			_, err = EvaluateBatteries(ctx, q, h.OrgID, res.ApplicationID)
		}
		return err
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}
