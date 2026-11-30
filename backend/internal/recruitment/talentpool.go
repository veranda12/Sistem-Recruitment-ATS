package recruitment

import (
	"net/http"
	"time"

	"ats/db/sqlc"
	"ats/internal/auth"
	"ats/internal/platform"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// Talent pool (BRD 7.5): persetujuan terpisah dari registrasi dan lamaran, bawaan tidak setuju. Riwayat append-only
// di talent_pool_consents; status = baris terbaru. Ubah teks persetujuan = naikkan versinya.
const (
	TalentPoolConsentVersion = "2026-11-v1"
	TalentPoolConsentText    = "Saya bersedia profil dan riwayat lamaran saya disimpan di talent pool organisasi ini, sehingga tim rekrutmen dapat menghubungi saya untuk lowongan lain yang sesuai. Persetujuan ini terpisah dari lamaran dan dapat saya cabut kapan saja."
)

type talentPoolDTO struct {
	OptedIn        bool       `json:"optedIn"`
	Since          *time.Time `json:"since"`
	AgreedVersion  *string    `json:"agreedVersion"`
	ConsentVersion string     `json:"consentVersion"`
	ConsentText    string     `json:"consentText"`
}

func talentPoolOf(row *sqlc.TalentPoolConsent) talentPoolDTO {
	d := talentPoolDTO{ConsentVersion: TalentPoolConsentVersion, ConsentText: TalentPoolConsentText}
	if row != nil && row.OptedIn {
		d.OptedIn, d.Since, d.AgreedVersion = true, &row.CreatedAt, &row.ConsentVersion
	}
	return d
}

// GET /me/talent-pool
func (h *Handler) GetTalentPool(c *gin.Context) {
	row, err := h.Q.LatestTalentPoolConsent(c.Request.Context(), auth.Current(c).UserID)
	if platform.IsNoRows(err) {
		c.JSON(http.StatusOK, talentPoolOf(nil))
		return
	}
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, talentPoolOf(&row))
}

// PUT /me/talent-pool {optIn}: idempoten; nilai yang sama dengan status sekarang tidak menambah riwayat.
// Baris user dikunci agar dua tab tidak menulis perubahan ganda.
func (h *Handler) PutTalentPool(c *gin.Context) {
	p := auth.Current(c)
	var req struct {
		OptIn *bool `json:"optIn"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	if req.OptIn == nil {
		platform.Fail(c, platform.ErrValidation(map[string]string{"optIn": "Pilih setuju atau tidak."}))
		return
	}
	ctx := c.Request.Context()
	var out *sqlc.TalentPoolConsent
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		if _, err := q.LockUserForConsent(ctx, p.UserID); err != nil {
			return err
		}
		cur, err := q.LatestTalentPoolConsent(ctx, p.UserID)
		if err != nil && !platform.IsNoRows(err) {
			return err
		}
		current := err == nil && cur.OptedIn
		if err == nil {
			out = &cur
		}
		if current == *req.OptIn {
			return nil
		}
		row, err := q.InsertTalentPoolConsent(ctx, sqlc.InsertTalentPoolConsentParams{UserID: p.UserID, OptedIn: *req.OptIn,
			ConsentVersion: TalentPoolConsentVersion, Source: "candidate"})
		out = &row
		return err
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, talentPoolOf(out))
}

// talentPoolStatus untuk detail lamaran staf: hanya status, tanpa riwayat atau data tambahan.
func (h *Handler) talentPoolStatus(c *gin.Context, candidate sqlc.GetApplicationRow) (gin.H, error) {
	row, err := h.Q.LatestTalentPoolConsent(c.Request.Context(), candidate.CandidateUserID)
	if platform.IsNoRows(err) {
		return gin.H{"optedIn": false}, nil
	}
	if err != nil {
		return nil, err
	}
	return gin.H{"optedIn": row.OptedIn}, nil
}
