package exam

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base32"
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

// Kartu peserta dan absensi sesi (BRD 5.1, UAT-26). Kode kartu = HMAC berkunci server atas id peserta (56 bit,
// 12 karakter base32), diturunkan ulang saat dicek: tidak ada rahasia yang disimpan di database. Kode hanya
// membuktikan kehadiran fisik di sesi; tidak membuka akun dan tidak menggantikan PIN sesi.
const (
	// Percobaan kode per pengawas per jendela; membatasi tebakan kode peserta lain.
	attendanceAttemptsPerWindow = 120
	attendanceWindow            = 10 * time.Minute
)

var cardEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// cardCode mengembalikan 12 karakter huruf besar/angka tanpa pemisah.
func cardCode(key []byte, participantID uuid.UUID) string {
	m := hmac.New(sha256.New, key)
	m.Write([]byte("exam-card:" + participantID.String()))
	return cardEncoding.EncodeToString(m.Sum(nil)[:7])
}

// FormatCard menyajikan kode berkelompok (ABCD-EFGH-IJKL) agar mudah dibaca dan diketik.
func FormatCard(code string) string {
	if len(code) != 12 {
		return code
	}
	return code[0:4] + "-" + code[4:8] + "-" + code[8:12]
}

// normalizeCard membuang pemisah dan spasi serta menaikkan huruf (hasil pemindai atau ketikan pengawas).
func normalizeCard(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(s) {
		if (r >= 'A' && r <= 'Z') || (r >= '2' && r <= '7') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// GET /exam-invitations/:id/card (kandidat pemilik undangan): kode kartu untuk dibuat QR di perangkat.
func (h *Handler) MyCard(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	row, err := h.Q.CandidateCard(c.Request.Context(), sqlc.CandidateCardParams{ID: id, CandidateUserID: auth.Current(c).UserID})
	if platform.IsNoRows(err) {
		platform.Fail(c, platform.ErrNotFound("Undangan ujian tidak ditemukan."))
		return
	}
	if err != nil {
		platform.Fail(c, err)
		return
	}
	noStore(c)
	c.JSON(http.StatusOK, gin.H{"participantId": row.ID, "code": FormatCard(cardCode(h.PinKey, row.ID)), "scheduleName": row.ScheduleName,
		"jobTitle": row.JobTitle, "opensAt": row.OpensAt, "closesAt": row.ClosesAt, "attendanceRequired": row.AttendanceRequired, "attendedAt": row.AttendedAt})
}

// POST /exam-schedules/:id/attendance (exams.proctor): check-in lewat {code} (pindai/ketik) atau {participantId, note}
// untuk peserta tanpa kartu (catatan wajib). Check-in ulang tidak menggandakan baris dan dijawab 200 alreadyCheckedIn.
func (h *Handler) CheckIn(c *gin.Context) {
	sid, ok := paramID(c)
	if !ok {
		return
	}
	var req struct {
		Code          string     `json:"code"`
		ParticipantID *uuid.UUID `json:"participantId"`
		Note          string     `json:"note"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	p := auth.Current(c)
	ctx := c.Request.Context()
	if h.Limiter != nil {
		if ok, retry := h.Limiter.Allow(ctx, "exam_card:"+p.UserID.String(), attendanceAttemptsPerWindow*h.limitScale(), attendanceWindow); !ok {
			platform.Fail(c, platform.ErrRateLimited(retry))
			return
		}
	}
	req.Note = strings.TrimSpace(req.Note)
	method := "qr"
	if req.ParticipantID != nil {
		method = "manual"
		if n := len([]rune(req.Note)); n < 5 || n > 500 {
			platform.Fail(c, platform.ErrValidation(map[string]string{"note": "Alasan check-in manual 5 sampai 500 karakter."}))
			return
		}
	} else if normalizeCard(req.Code) == "" {
		platform.Fail(c, platform.ErrValidation(map[string]string{"code": "Kode kartu wajib diisi."}))
		return
	}
	s, err := h.Q.GetSchedule(ctx, sid)
	if platform.IsNoRows(err) || (err == nil && s.OrgID != h.OrgID) {
		platform.Fail(c, platform.ErrNotFound("Jadwal tidak ditemukan."))
		return
	}
	if err != nil {
		platform.Fail(c, err)
		return
	}
	people, err := h.Q.ListScheduleParticipantIDs(ctx, sid)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	var who *sqlc.ListScheduleParticipantIDsRow
	want := []byte(normalizeCard(req.Code))
	for i := range people {
		if method == "manual" && people[i].ID == *req.ParticipantID {
			who = &people[i]
		}
		if method == "qr" && hmac.Equal([]byte(cardCode(h.PinKey, people[i].ID)), want) {
			who = &people[i]
		}
	}
	if who == nil {
		platform.Fail(c, platform.ErrNotFound("Kode kartu tidak dikenal di jadwal ini."))
		return
	}
	var already bool
	var at time.Time
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		n, err := q.InsertAttendance(ctx, sqlc.InsertAttendanceParams{OrgID: h.OrgID, ScheduleID: sid, ParticipantID: who.ID, Method: method, Note: req.Note, CheckedInBy: p.UserID})
		if err != nil {
			return err
		}
		row, err := q.GetAttendance(ctx, who.ID)
		if err != nil {
			return err
		}
		at, already = row.CheckedInAt, n == 0
		if already {
			return nil
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "exam.attendance",
			TargetType: "exam_participant", TargetID: who.ID.String(), Reason: req.Note, RequestID: platform.RequestID(c),
			Detail: map[string]any{"schedule_id": sid, "method": method}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"participantId": who.ID, "candidateName": who.CandidateName, "checkedInAt": at, "alreadyCheckedIn": already})
}
