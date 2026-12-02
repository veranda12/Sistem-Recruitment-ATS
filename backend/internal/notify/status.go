package notify

// Pekerjaan 2-10 bagian c (BRD 2.5, K-02, K-09, UAT-11): status dari penyedia email dan kirim ulang per kandidat.
// Dipakai handler webhook dan admin (recruitment, settings) serta worker (Handle).

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"ats/db/sqlc"
	"ats/internal/platform"

	"github.com/google/uuid"
)

const TopicResend = "notify.resend"

// TemplateNames: nama tampilan untuk kunci template yang muncul di daftar pengiriman.
func TemplateNames(keys ...string) map[string]string {
	out := map[string]string{}
	for _, k := range keys {
		if m, ok := TemplateCatalog[k]; ok {
			out[k] = m.Label
		} else {
			out[k] = k
		}
	}
	return out
}

// ProviderKinds: status penyedia yang diterima, urut peringkat (status hanya naik).
var ProviderKinds = []string{"deferred", "delivered", "bounced", "complaint"}

var (
	codePattern     = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,40}$`)
	enhancedPattern = regexp.MustCompile(`\b[245]\.[0-9]{1,3}\.[0-9]{1,3}\b`)
)

// NormalizeCode menyimpan kode bounce tanpa data pribadi: kode pendek apa adanya bila cocok pola (tanpa spasi dan @),
// selain itu hanya kode status SMTP diperluas (mis. 5.1.1) yang diambil dari teks diagnostik. Teks diagnostik penyedia
// sering memuat alamat email penerima, jadi tidak pernah disimpan utuh.
func NormalizeCode(raw string) *string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	if codePattern.MatchString(raw) {
		return &raw
	}
	if m := enhancedPattern.FindString(raw); m != "" {
		return &m
	}
	return nil
}

// ProviderMessageKey mencocokkan Message-ID yang dilaporkan penyedia dengan provider_id: tanda kurung sudut dan domain
// @ats.local dibuang (lihat render di mailer.go).
func ProviderMessageKey(messageID string) string {
	s := strings.Trim(strings.TrimSpace(messageID), "<>")
	if i := strings.LastIndex(s, "@"); i > 0 {
		s = s[:i]
	}
	return s
}

func validKind(k string) bool {
	for _, v := range ProviderKinds {
		if v == k {
			return true
		}
	}
	return false
}

type ProviderEvent struct {
	Kind       string
	Code       *string
	ExternalID *string
	ClientID   *uuid.UUID
	RecordedBy *uuid.UUID
	OccurredAt time.Time
}

// RecordProviderEvent mencatat satu event untuk baris pengiriman yang sudah di-lock pemanggil, lalu menaikkan status.
// Mengembalikan false bila event yang sama (external_id) sudah pernah dicatat.
func RecordProviderEvent(ctx context.Context, q *sqlc.Queries, d sqlc.EmailDelivery, ev ProviderEvent) (bool, error) {
	if !validKind(ev.Kind) {
		return false, platform.ErrValidation(map[string]string{"type": "Jenis status tidak dikenal."})
	}
	source := "webhook"
	if ev.RecordedBy != nil {
		source = "manual"
	}
	n, err := q.InsertDeliveryEvent(ctx, sqlc.InsertDeliveryEventParams{OrgID: d.OrgID, DeliveryID: d.ID, Kind: ev.Kind, Code: ev.Code,
		Source: source, ExternalID: ev.ExternalID, ClientID: ev.ClientID, RecordedBy: ev.RecordedBy, OccurredAt: ev.OccurredAt})
	if err != nil || n == 0 {
		return false, err
	}
	return true, q.RaiseProviderStatus(ctx, sqlc.RaiseProviderStatusParams{ID: d.ID, Kind: ev.Kind, OccurredAt: ev.OccurredAt, Code: ev.Code})
}

// TokenTemplates tidak dikirim ulang dari back office: tautannya sekali pakai dan berumur pendek. Kandidat memakai
// "Kirim ulang verifikasi" atau "Lupa sandi".
var TokenTemplates = map[string]bool{"verify_email": true, "password_reset": true}

type resendPayload struct {
	DeliveryID    uuid.UUID `json:"deliveryId"`
	SourceEventID uuid.UUID `json:"sourceEventId"`
	RequestedBy   uuid.UUID `json:"requestedBy"`
}

// RequestResend memvalidasi baris pengiriman (sudah di-lock pemanggil) dan mengantre event kirim ulang. Email dirender
// ulang dari event asal ke alamat email akun saat ini.
func RequestResend(ctx context.Context, q *sqlc.Queries, d sqlc.EmailDelivery, by uuid.UUID) (uuid.UUID, error) {
	switch {
	case d.Channel != "email":
		return uuid.Nil, platform.ErrConflict("resend_not_allowed", "Hanya email yang dapat dikirim ulang dari sini.")
	case TokenTemplates[d.TemplateKey]:
		return uuid.Nil, platform.ErrConflict("resend_not_allowed", "Email berisi tautan sekali pakai. Minta kandidat memakai Kirim ulang verifikasi atau Lupa sandi.")
	case d.ToUserID == nil:
		return uuid.Nil, platform.ErrConflict("resend_not_allowed", "Penerima tidak terkait akun.")
	case d.Status == "pending":
		return uuid.Nil, platform.ErrConflict("delivery_in_progress", "Pengiriman ini masih diproses.")
	case d.ProviderStatus != nil && *d.ProviderStatus == "complaint":
		return uuid.Nil, platform.ErrConflict("complaint_recorded", "Penerima menandai email sebagai spam. Hubungi kandidat lewat kanal lain.")
	}
	u, err := q.GetUser(ctx, *d.ToUserID)
	if err != nil {
		return uuid.Nil, err
	}
	if u.AnonymizedAt != nil {
		return uuid.Nil, platform.ErrConflict("already_anonymized", "Data penerima sudah dianonimkan.")
	}
	if busy, err := q.PendingResendExists(ctx, d.ID); err != nil {
		return uuid.Nil, err
	} else if busy {
		return uuid.Nil, platform.ErrConflict("resend_pending", "Kirim ulang untuk email ini sudah diantre.")
	}
	src, err := q.OutboxEventByID(ctx, d.EventID)
	if err != nil {
		return uuid.Nil, err
	}
	srcID := src.ID
	if src.Topic == TopicResend {
		var p resendPayload
		if err := json.Unmarshal(src.Payload, &p); err != nil {
			return uuid.Nil, err
		}
		srcID = p.SourceEventID
	}
	return platform.Enqueue(ctx, q, d.OrgID, TopicResend, "email_delivery", d.ID.String(), resendPayload{DeliveryID: d.ID, SourceEventID: srcID, RequestedBy: by})
}

type resendCtxKey struct{}

type resendInfo struct {
	template string
	of       uuid.UUID
	by       uuid.UUID
}

func resendFrom(ctx context.Context) (resendInfo, bool) {
	r, ok := ctx.Value(resendCtxKey{}).(resendInfo)
	return r, ok
}

// handleResend menjalankan ulang handler event asal dengan ID event kirim ulang, hanya untuk template email yang
// diminta: inbox dan WhatsApp tidak digandakan.
func (h *Handlers) handleResend(ctx context.Context, ev sqlc.Outbox) error {
	var p resendPayload
	if err := json.Unmarshal(ev.Payload, &p); err != nil {
		return err
	}
	d, err := h.Q.GetDelivery(ctx, p.DeliveryID)
	if err != nil {
		return err
	}
	src, err := h.Q.OutboxEventByID(ctx, p.SourceEventID)
	if err != nil {
		return err
	}
	src.ID = ev.ID
	return h.Handle(context.WithValue(ctx, resendCtxKey{}, resendInfo{template: d.TemplateKey, of: d.ID, by: p.RequestedBy}), src)
}
