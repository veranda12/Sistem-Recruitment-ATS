package recruitment

// Pekerjaan 2-10 bagian c (BRD 2.5, K-02, UAT-11): status penyedia email lewat webhook bertoken (atse_) dan riwayat
// email + kirim ulang per kandidat dari detail lamaran.

import (
	"net/http"
	"strconv"
	"time"

	"ats/db/sqlc"
	"ats/internal/auth"
	"ats/internal/notify"
	"ats/internal/platform"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type emailEventIn struct {
	EventID    string `json:"eventId"`
	MessageID  string `json:"messageId"`
	Type       string `json:"type"`
	Code       string `json:"code"`
	OccurredAt string `json:"occurredAt"`
}

// POST /integrations/email-events: format umum {events: [{eventId, messageId, type, code, occurredAt}]}, maksimal 100
// per kiriman. Semua divalidasi dulu (satu salah = 422 tanpa efek). messageId yang tidak dikenal dihitung, bukan galat:
// penyedia juga melaporkan email di luar ATS. eventId yang sama dicatat sekali, jadi kiriman ulang webhook aman.
func (h *Handler) ReceiveEmailEvents(c *gin.Context) {
	var req struct {
		Events []emailEventIn `json:"events"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	if len(req.Events) == 0 || len(req.Events) > 100 {
		platform.Fail(c, platform.ErrValidation(map[string]string{"events": "Kirim 1 sampai 100 event."}))
		return
	}
	now := time.Now()
	type parsed struct {
		key  string
		ev   notify.ProviderEvent
		item int
	}
	cl := currentClient(c)
	items := make([]parsed, 0, len(req.Events))
	for i, e := range req.Events {
		f := "events[" + strconv.Itoa(i) + "]"
		key := notify.ProviderMessageKey(e.MessageID)
		if key == "" || len(key) > 200 {
			platform.Fail(c, platform.ErrValidation(map[string]string{f + ".messageId": "messageId wajib (maksimal 200 karakter)."}))
			return
		}
		if l := len(e.EventID); l == 0 || l > 200 {
			platform.Fail(c, platform.ErrValidation(map[string]string{f + ".eventId": "eventId wajib (maksimal 200 karakter), dipakai untuk deduplikasi."}))
			return
		}
		at := now
		if e.OccurredAt != "" {
			t, err := time.Parse(time.RFC3339, e.OccurredAt)
			if err != nil || t.After(now.Add(5*time.Minute)) {
				platform.Fail(c, platform.ErrValidation(map[string]string{f + ".occurredAt": "occurredAt harus RFC 3339 dan tidak di masa depan."}))
				return
			}
			at = t
		}
		ok := false
		for _, k := range notify.ProviderKinds {
			ok = ok || k == e.Type
		}
		if !ok {
			platform.Fail(c, platform.ErrValidation(map[string]string{f + ".type": "type harus delivered, deferred, bounced, atau complaint."}))
			return
		}
		ext := e.EventID
		items = append(items, parsed{key: key, item: i, ev: notify.ProviderEvent{Kind: e.Type, Code: notify.NormalizeCode(e.Code),
			ExternalID: &ext, ClientID: &cl.ID, OccurredAt: at}})
	}
	ctx := c.Request.Context()
	var accepted, duplicate, unknown int
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		accepted, duplicate, unknown = 0, 0, 0
		for _, it := range items {
			d, err := q.DeliveryByProviderID(ctx, sqlc.DeliveryByProviderIDParams{OrgID: h.OrgID, ProviderID: &it.key})
			if platform.IsNoRows(err) {
				unknown++
				continue
			}
			if err != nil {
				return err
			}
			if d, err = q.LockDelivery(ctx, sqlc.LockDeliveryParams{ID: d.ID, OrgID: h.OrgID}); err != nil {
				return err
			}
			added, err := notify.RecordProviderEvent(ctx, q, d, it.ev)
			if err != nil {
				return err
			}
			if added {
				accepted++
			} else {
				duplicate++
			}
		}
		return nil
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"accepted": accepted, "duplicate": duplicate, "unknown": unknown})
}

// GET /applications/:id/deliveries: riwayat email dan WhatsApp ke kandidat lamaran ini (tanpa isi pesan dan alamat).
func (h *Handler) ListApplicationDeliveries(c *gin.Context) {
	app, p, ok := h.loadScopedApplication(c, auth.PermApplicationsRead)
	if !ok {
		return
	}
	rows, err := h.Q.ListDeliveriesByUser(c.Request.Context(), sqlc.ListDeliveriesByUserParams{OrgID: h.OrgID, UserID: &app.CandidateUserID})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	keys := make([]string, 0, len(rows))
	for _, r := range rows {
		keys = append(keys, r.TemplateKey)
	}
	c.JSON(http.StatusOK, gin.H{"items": rows, "templateNames": notify.TemplateNames(keys...), "canResend": p.Can(auth.PermDeliveriesResend, auth.Resource{Unit: app.UnitID, Job: &app.JobID})})
}

// POST /applications/:id/deliveries/:deliveryId/resend: kirim ulang email ke alamat email kandidat saat ini.
func (h *Handler) ResendApplicationDelivery(c *gin.Context) {
	app, p, ok := h.loadScopedApplication(c, auth.PermDeliveriesResend)
	if !ok {
		return
	}
	did, err := uuid.Parse(c.Param("deliveryId"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound("Pengiriman tidak ditemukan."))
		return
	}
	ctx := c.Request.Context()
	var evID uuid.UUID
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		d, err := q.LockDelivery(ctx, sqlc.LockDeliveryParams{ID: did, OrgID: h.OrgID})
		if platform.IsNoRows(err) || (err == nil && (d.ToUserID == nil || *d.ToUserID != app.CandidateUserID)) {
			return platform.ErrNotFound("Pengiriman tidak ditemukan.")
		}
		if err != nil {
			return err
		}
		if evID, err = notify.RequestResend(ctx, q, d, p.UserID); err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "notify.resend_requested",
			TargetType: "email_delivery", TargetID: d.ID.String(), ScopeUnit: &app.UnitID, RequestID: platform.RequestID(c),
			Detail: map[string]any{"template": d.TemplateKey, "applicationId": app.ID.String()}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"eventId": evID})
}
