package exam

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"

	"ats/db/sqlc"
	"ats/internal/auth"
	"ats/internal/platform"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// PIN sesi (BRD 5.1, 5.8): gerbang untuk MULAI ujian, diterbitkan pengawas dan berlaku terbatas.
// Percobaan yang sudah berjalan tidak terpengaruh kedaluwarsa PIN.
const (
	pinDefaultMinutes = 10
	pinMaxMinutes     = 120
	// Percobaan PIN per peserta per jendela. Tanpa Redis limiter lokal membagi kuota dua (lihat platform.Limiter).
	pinAttemptsPerWindow = 10
	pinWindow            = 10 * time.Minute
)

// newPIN menghasilkan 6 digit acak seragam dari crypto/rand.
func newPIN() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// pinDigest = HMAC-SHA256 berkunci server. sha256 biasa tidak cukup: 6 digit hanya sejuta kemungkinan,
// sehingga digest tanpa kunci langsung terbaca bila isi database bocor.
func pinDigest(key []byte, scheduleID uuid.UUID, pin string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte("exam-pin:" + scheduleID.String() + ":" + pin))
	return m.Sum(nil)
}

func normalizePIN(s string) string { return strings.TrimSpace(s) }

// checkPIN memeriksa PIN untuk jadwal yang mewajibkan PIN. Dipanggil hanya saat membuat percobaan baru.
func (h *Handler) checkPIN(c *gin.Context, s sqlc.GetScheduleRow, participantID uuid.UUID, pin string) error {
	if !s.PinRequired {
		return nil
	}
	pin = normalizePIN(pin)
	if pin == "" {
		return platform.ErrConflict("pin_required", "Ujian ini memerlukan PIN sesi. Minta PIN kepada pengawas ujian.")
	}
	if h.Limiter != nil {
		ok, retry := h.Limiter.Allow(c.Request.Context(), "exam_pin:"+participantID.String(), pinAttemptsPerWindow*h.limitScale(), pinWindow)
		if !ok {
			return platform.ErrRateLimited(retry)
		}
	}
	if s.PinDigest == nil || !hmac.Equal(s.PinDigest, pinDigest(h.PinKey, s.ID, pin)) {
		return platform.ErrConflict("pin_invalid", "PIN sesi salah atau belum diterbitkan. Periksa kembali PIN dari pengawas ujian.")
	}
	if s.PinExpiresAt == nil || !time.Now().Before(*s.PinExpiresAt) {
		return platform.ErrConflict("pin_expired", "PIN sesi sudah kedaluwarsa. Minta pengawas memperpanjang atau menerbitkan PIN baru.")
	}
	return nil
}

func (h *Handler) limitScale() int { return max(h.RateLimitScale, 1) }

type pinReq struct {
	Minutes int32  `json:"minutes"`
	Reason  string `json:"reason"`
}

func (r *pinReq) validate(reasonRequired bool) map[string]string {
	f := map[string]string{}
	if r.Minutes == 0 {
		r.Minutes = pinDefaultMinutes
	}
	if r.Minutes < 1 || r.Minutes > pinMaxMinutes {
		f["minutes"] = fmt.Sprintf("Masa berlaku 1 sampai %d menit.", pinMaxMinutes)
	}
	r.Reason = strings.TrimSpace(r.Reason)
	if reasonRequired && len(r.Reason) < 5 {
		f["reason"] = "Alasan wajib diisi (minimal 5 karakter)."
	}
	return f
}

// POST /exam-schedules/:id/pin (exams.proctor): menerbitkan PIN baru dan membatalkan PIN sebelumnya.
// PIN mentah hanya ada di respons ini. Mengganti PIN yang sudah ada wajib beralasan.
func (h *Handler) IssuePin(c *gin.Context) {
	sid, ok := paramID(c)
	if !ok {
		return
	}
	var req pinReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	p := auth.Current(c)
	ctx := c.Request.Context()
	pin, err := newPIN()
	if err != nil {
		platform.Fail(c, err)
		return
	}
	var out sqlc.IssueSchedulePinRow
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		s, err := q.LockSchedule(ctx, sqlc.LockScheduleParams{ID: sid, OrgID: h.OrgID})
		if platform.IsNoRows(err) {
			return platform.ErrNotFound("Jadwal tidak ditemukan.")
		}
		if err != nil {
			return err
		}
		if !s.PinRequired {
			return platform.ErrConflict("pin_not_required", "Jadwal ini tidak memakai PIN sesi.")
		}
		replacing := s.PinDigest != nil
		if f := req.validate(replacing); len(f) > 0 {
			return platform.ErrValidation(f)
		}
		out, err = q.IssueSchedulePin(ctx, sqlc.IssueSchedulePinParams{ID: sid, OrgID: h.OrgID, PinDigest: pinDigest(h.PinKey, sid, pin),
			PinIssuedBy: &p.UserID, Minutes: req.Minutes})
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "exam.pin_issue",
			TargetType: "exam_schedule", TargetID: sid.String(), Reason: req.Reason, RequestID: platform.RequestID(c),
			Detail: map[string]any{"minutes": req.Minutes, "expires_at": out.PinExpiresAt, "replaced": replacing}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	noStore(c)
	c.JSON(http.StatusCreated, gin.H{"pin": pin, "expiresAt": out.PinExpiresAt, "issuedAt": out.PinIssuedAt})
}

// POST /exam-schedules/:id/pin/extend (exams.proctor): masa berlaku = sekarang + menit; wajib beralasan (BRD 5.8).
func (h *Handler) ExtendPin(c *gin.Context) {
	sid, ok := paramID(c)
	if !ok {
		return
	}
	var req pinReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	if f := req.validate(true); len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	p := auth.Current(c)
	ctx := c.Request.Context()
	var expires *time.Time
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		s, err := q.LockSchedule(ctx, sqlc.LockScheduleParams{ID: sid, OrgID: h.OrgID})
		if platform.IsNoRows(err) {
			return platform.ErrNotFound("Jadwal tidak ditemukan.")
		}
		if err != nil {
			return err
		}
		if s.PinDigest == nil {
			return platform.ErrConflict("pin_not_issued", "Belum ada PIN untuk jadwal ini. Terbitkan PIN terlebih dahulu.")
		}
		expires, err = q.ExtendSchedulePin(ctx, sqlc.ExtendSchedulePinParams{ID: sid, OrgID: h.OrgID, Minutes: req.Minutes})
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "exam.pin_extend",
			TargetType: "exam_schedule", TargetID: sid.String(), Reason: req.Reason, RequestID: platform.RequestID(c),
			Detail: map[string]any{"minutes": req.Minutes, "previous_expires_at": s.PinExpiresAt, "expires_at": expires}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"expiresAt": expires})
}
