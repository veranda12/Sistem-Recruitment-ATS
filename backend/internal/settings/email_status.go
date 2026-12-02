package settings

// Pekerjaan 2-10 bagian c (BRD 2.5, K-09, UAT-11): ringkasan pengiriman per template, rincian event penyedia,
// pencatatan status manual (instalasi SMTP biasa: bounce datang sebagai email DSN), dan kirim ulang dari Komunikasi.

import (
	"net/http"
	"strconv"
	"time"

	"ats/db/sqlc"
	"ats/internal/auth"
	"ats/internal/notify"
	"ats/internal/platform"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// GET /admin/deliveries/summary?days=30 (1..365): per template dan kanal.
func (h *Handler) DeliverySummary(c *gin.Context) {
	days := 30
	if v := c.Query("days"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 365 {
			platform.Fail(c, platform.ErrValidation(map[string]string{"days": "Rentang 1 sampai 365 hari."}))
			return
		}
		days = n
	}
	since := time.Now().AddDate(0, 0, -days)
	rows, err := h.Q.DeliverySummary(c.Request.Context(), sqlc.DeliverySummaryParams{OrgID: h.OrgID, Since: since})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	keys := make([]string, 0, len(rows))
	for _, r := range rows {
		keys = append(keys, r.TemplateKey)
	}
	c.JSON(http.StatusOK, gin.H{"days": days, "since": since, "items": rows, "templateNames": notify.TemplateNames(keys...)})
}

// GET /admin/deliveries/:id/events
func (h *Handler) DeliveryEvents(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	d, err := h.Q.GetDelivery(ctx, id)
	if platform.IsNoRows(err) || (err == nil && d.OrgID != h.OrgID) {
		platform.Fail(c, platform.ErrNotFound("Pengiriman tidak ditemukan."))
		return
	}
	if err != nil {
		platform.Fail(c, err)
		return
	}
	rows, err := h.Q.ListDeliveryEvents(ctx, id)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": rows})
}

// POST /admin/deliveries/:id/events: catat status manual {type, code}. Kode dibatasi pola tanpa spasi dan tanpa @.
func (h *Handler) RecordDeliveryEvent(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req struct {
		Type string `json:"type"`
		Code string `json:"code"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	var code *string
	if req.Code != "" {
		if code = notify.NormalizeCode(req.Code); code == nil || *code != req.Code {
			platform.Fail(c, platform.ErrValidation(map[string]string{"code": "Kode maksimal 40 karakter huruf, angka, titik, titik dua, garis bawah, atau tanda hubung (mis. 5.1.1)."}))
			return
		}
	}
	p := auth.Current(c)
	ctx := c.Request.Context()
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		d, err := q.LockDelivery(ctx, sqlc.LockDeliveryParams{ID: id, OrgID: h.OrgID})
		if platform.IsNoRows(err) {
			return platform.ErrNotFound("Pengiriman tidak ditemukan.")
		}
		if err != nil {
			return err
		}
		if d.Channel != "email" {
			return platform.ErrConflict("not_email", "Status penyedia hanya untuk email.")
		}
		if _, err := notify.RecordProviderEvent(ctx, q, d, notify.ProviderEvent{Kind: req.Type, Code: code, RecordedBy: &p.UserID, OccurredAt: time.Now()}); err != nil {
			return err
		}
		return h.audit(ctx, q, c, "notify.provider_status_recorded", "email_delivery", d.ID.String(), "", map[string]any{"type": req.Type, "code": code})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// POST /admin/deliveries/:id/resend: kirim ulang email apa pun (kandidat atau staf) ke alamat akun saat ini.
func (h *Handler) ResendDelivery(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	p := auth.Current(c)
	ctx := c.Request.Context()
	var evID any
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		d, err := q.LockDelivery(ctx, sqlc.LockDeliveryParams{ID: id, OrgID: h.OrgID})
		if platform.IsNoRows(err) {
			return platform.ErrNotFound("Pengiriman tidak ditemukan.")
		}
		if err != nil {
			return err
		}
		ev, err := notify.RequestResend(ctx, q, d, p.UserID)
		if err != nil {
			return err
		}
		evID = ev
		return h.audit(ctx, q, c, "notify.resend_requested", "email_delivery", d.ID.String(), "", map[string]any{"template": d.TemplateKey})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"eventId": evID})
}
