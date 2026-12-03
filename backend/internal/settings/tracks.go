package settings

import (
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"ats/db/sqlc"
	"ats/internal/auth"
	"ats/internal/platform"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// Master track (Pekerjaan 2-9, migrasi 0040). Kode tidak dapat diubah dan track tidak dapat dihapus (FK dari data
// rekrutmen); track nonaktif tidak dapat dipilih untuk data baru, data lama tetap sah.

var trackEducations = []string{"SMA_SMK", "D3", "S1_D4", "S2"}

type publicTrack struct {
	Code                  string  `json:"code"`
	Name                  string  `json:"name"`
	Description           string  `json:"description"`
	MinEducation          *string `json:"minEducation"`
	RequiresTrackWorkflow bool    `json:"requiresTrackWorkflow"`
	Active                bool    `json:"active"`
}

// GET /tracks (publik): semua track organisasi urut sort_order, termasuk nonaktif (label data lama). Tanpa data pribadi.
func (h *Handler) PublicTracks(c *gin.Context) {
	rows, err := h.Q.ListTracks(c.Request.Context(), h.OrgID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	out := make([]publicTrack, 0, len(rows))
	for _, t := range rows {
		out = append(out, publicTrack{t.Code, t.Name, t.Description, t.MinEducation, t.RequiresTrackWorkflow, t.Active})
	}
	c.JSON(http.StatusOK, gin.H{"items": out})
}

// GET /admin/tracks (settings.manage): master lengkap + jumlah pemakaian per track.
func (h *Handler) ListTracks(c *gin.Context) {
	ctx := c.Request.Context()
	rows, err := h.Q.ListTracks(ctx, h.OrgID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	type item struct {
		sqlc.Track
		Usage sqlc.TrackUsageRow `json:"usage"`
	}
	out := make([]item, 0, len(rows))
	for _, t := range rows {
		u, err := h.Q.TrackUsage(ctx, sqlc.TrackUsageParams{OrgID: h.OrgID, Code: t.Code})
		if err != nil {
			platform.Fail(c, err)
			return
		}
		out = append(out, item{t, u})
	}
	c.JSON(http.StatusOK, gin.H{"items": out})
}

type trackReq struct {
	Code                  string  `json:"code"`
	Name                  string  `json:"name"`
	ProgramLabel          string  `json:"programLabel"`
	Description           string  `json:"description"`
	MinEducation          *string `json:"minEducation"`
	RequiresTrackWorkflow bool    `json:"requiresTrackWorkflow"`
	SortOrder             int32   `json:"sortOrder"`
	Active                bool    `json:"active"`
	ExpectedVersion       int32   `json:"expectedVersion"`
}

// validateTrack: aturan murni (kode hanya diperiksa saat dibuat).
func validateTrack(r *trackReq, create bool) map[string]string {
	f := map[string]string{}
	r.Code = strings.TrimSpace(r.Code)
	r.Name, r.ProgramLabel, r.Description = strings.TrimSpace(r.Name), strings.TrimSpace(r.ProgramLabel), strings.TrimSpace(r.Description)
	if create && !platform.TrackCodePattern.MatchString(r.Code) {
		f["code"] = "Kode 2 sampai 32 karakter: huruf besar, angka, atau garis bawah, diawali huruf (contoh SUPERVISOR)."
	}
	if n := utf8.RuneCountInString(r.Name); n < 2 || n > 80 {
		f["name"] = "Nama 2 sampai 80 karakter."
	}
	if n := utf8.RuneCountInString(r.ProgramLabel); n < 2 || n > 120 {
		f["programLabel"] = "Label program 2 sampai 120 karakter."
	}
	if utf8.RuneCountInString(r.Description) > 500 {
		f["description"] = "Keterangan maksimal 500 karakter."
	}
	if r.MinEducation != nil && *r.MinEducation == "" {
		r.MinEducation = nil
	}
	if r.MinEducation != nil && !slices.Contains(trackEducations, *r.MinEducation) {
		f["minEducation"] = "Jenjang tidak dikenal: SMA_SMK, D3, S1_D4, atau S2."
	}
	if r.SortOrder < 0 || r.SortOrder > 9999 {
		f["sortOrder"] = "Urutan 0 sampai 9999."
	}
	return f
}

// requiresWorkflowOK: track yang mewajibkan workflow ber-track harus sudah punya workflow itu; kalau tidak, lowongan
// track tersebut tidak akan pernah dapat dibuat.
func requiresWorkflowOK(r trackReq, u sqlc.TrackUsageRow, f map[string]string) {
	if r.RequiresTrackWorkflow && u.Workflows == 0 {
		f["requiresTrackWorkflow"] = "Belum ada workflow khusus track ini. Matikan pilihan ini atau minta workflow ber-track dibuat dulu."
	}
}

// POST /admin/tracks (settings.manage)
func (h *Handler) CreateTrack(c *gin.Context) {
	var req trackReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	f := validateTrack(&req, true)
	ctx := c.Request.Context()
	if len(f) == 0 {
		u, err := h.Q.TrackUsage(ctx, sqlc.TrackUsageParams{OrgID: h.OrgID, Code: req.Code})
		if err != nil {
			platform.Fail(c, err)
			return
		}
		requiresWorkflowOK(req, u, f)
	}
	if len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	actor := &auth.Current(c).UserID
	var out sqlc.Track
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		var err error
		out, err = q.InsertTrack(ctx, sqlc.InsertTrackParams{OrgID: h.OrgID, Code: req.Code, Name: req.Name, ProgramLabel: req.ProgramLabel,
			Description: req.Description, MinEducation: req.MinEducation, RequiresTrackWorkflow: req.RequiresTrackWorkflow,
			SortOrder: req.SortOrder, Actor: actor})
		if platform.IsNoRows(err) {
			return platform.ErrConflict("track_exists", "Kode track sudah dipakai.")
		}
		if err != nil {
			return err
		}
		return h.audit(ctx, q, c, "admin.track_create", "track", out.Code, "", trackAuditDetail(out))
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	if h.InvalidatePublic != nil {
		h.InvalidatePublic(ctx)
	}
	c.JSON(http.StatusCreated, out)
}

// PUT /admin/tracks/:code (settings.manage): ubah atribut dan status aktif dengan expectedVersion (409 bila basi).
// Atribut aturan (pendidikan minimal, workflow ber-track) berlaku untuk lowongan yang dibuat sesudahnya.
func (h *Handler) UpdateTrack(c *gin.Context) {
	var req trackReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	req.Code = c.Param("code")
	f := validateTrack(&req, false)
	if len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	ctx := c.Request.Context()
	actor := &auth.Current(c).UserID
	var out sqlc.Track
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		cur, err := q.LockTrack(ctx, sqlc.LockTrackParams{OrgID: h.OrgID, Code: req.Code})
		if platform.IsNoRows(err) {
			return platform.ErrNotFound("Track tidak ditemukan.")
		}
		if err != nil {
			return err
		}
		if cur.Version != req.ExpectedVersion {
			return platform.ErrConflict("stale_version", "Track sudah diubah orang lain. Muat ulang untuk melihat versi terbaru.")
		}
		u, err := q.TrackUsage(ctx, sqlc.TrackUsageParams{OrgID: h.OrgID, Code: req.Code})
		if err != nil {
			return err
		}
		if f := map[string]string{}; req.RequiresTrackWorkflow && !cur.RequiresTrackWorkflow {
			if requiresWorkflowOK(req, u, f); len(f) > 0 {
				return platform.ErrValidation(f)
			}
		}
		out, err = q.UpdateTrack(ctx, sqlc.UpdateTrackParams{OrgID: h.OrgID, Code: req.Code, Name: req.Name, ProgramLabel: req.ProgramLabel,
			Description: req.Description, MinEducation: req.MinEducation, RequiresTrackWorkflow: req.RequiresTrackWorkflow,
			SortOrder: req.SortOrder, Active: req.Active, Actor: actor, ExpectedVersion: req.ExpectedVersion})
		if err != nil {
			return err
		}
		d := trackAuditDetail(out)
		d["before"] = trackAuditDetail(cur)
		d["publishedJobs"] = u.PublishedJobs
		return h.audit(ctx, q, c, "admin.track_update", "track", out.Code, "", d)
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	if h.InvalidatePublic != nil {
		h.InvalidatePublic(ctx)
	}
	c.JSON(http.StatusOK, out)
}

func trackAuditDetail(t sqlc.Track) map[string]any {
	return map[string]any{"name": t.Name, "programLabel": t.ProgramLabel, "minEducation": t.MinEducation,
		"requiresTrackWorkflow": t.RequiresTrackWorkflow, "sortOrder": t.SortOrder, "active": t.Active, "version": t.Version}
}
