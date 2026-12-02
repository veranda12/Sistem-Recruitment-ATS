package privacy

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"ats/db/sqlc"
	"ats/internal/auth"
	"ats/internal/notify"
	"ats/internal/platform"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Permintaan hak subjek data (pekerjaan 2-10, BRD 7.5, UAT-21). Kandidat mengajukan dari portal (akun berverifikasi
// email = verifikasi pemohon) atau petugas mencatat permintaan dari kanal resmi lain dengan catatan verifikasi.
// Petugas (privacy.manage, scope organisasi) memproses lalu menutup dengan hasil dan tanggapan:
//   - akses: kandidat dapat mengunduh salinan datanya sendiri selama ExportWindow;
//   - penghapusan: dipenuhi = anonimisasi di transaksi yang sama (legal hold/lamaran aktif = 409, tolak dengan alasan);
//   - koreksi dan pembatasan: tindakan dilakukan di fitur terkait, hasilnya dicatat di tanggapan.
const (
	SettingDueHours     = "privacy.dsar_due_hours"
	DefaultDueHours     = 72
	ExportWindow        = 7 * 24 * time.Hour
	maxDetail           = 2000
	maxResponse         = 4000
	staleVersionMessage = "Permintaan sudah diubah petugas lain. Muat ulang."
)

var kindLabels = map[string]string{
	"access":      "akses dan salinan data",
	"correction":  "koreksi atau pembaruan data",
	"erasure":     "penghapusan data",
	"restriction": "penghentian atau pembatasan pemrosesan",
}

// KindLabel: nama jenis permintaan untuk email dan tampilan.
func KindLabel(kind string) string { return kindLabels[kind] }

func runeLen(s string) int { return utf8.RuneCountInString(strings.TrimSpace(s)) }

type requestDTO struct {
	ID                 uuid.UUID  `json:"id"`
	Kind               string     `json:"kind"`
	Detail             string     `json:"detail"`
	Channel            string     `json:"channel"`
	VerificationMethod string     `json:"verificationMethod"`
	VerificationNote   string     `json:"verificationNote,omitempty"`
	Status             string     `json:"status"`
	Outcome            *string    `json:"outcome"`
	Response           string     `json:"response"`
	DueAt              time.Time  `json:"dueAt"`
	Overdue            bool       `json:"overdue"`
	ClosedAt           *time.Time `json:"closedAt"`
	ExportAvailable    bool       `json:"exportAvailable"`
	ExportUntil        *time.Time `json:"exportUntil"`
	Version            int32      `json:"version"`
	CreatedAt          time.Time  `json:"createdAt"`
}

func toRequest(r sqlc.DataSubjectRequest, staff bool) requestDTO {
	now := time.Now()
	d := requestDTO{ID: r.ID, Kind: r.Kind, Detail: r.Detail, Channel: r.Channel, VerificationMethod: r.VerificationMethod,
		Status: r.Status, Outcome: r.Outcome, Response: r.Response, DueAt: r.DueAt, ClosedAt: r.ClosedAt, ExportUntil: r.ExportUntil,
		Version: r.Version, CreatedAt: r.CreatedAt,
		Overdue:         (r.Status == "submitted" || r.Status == "in_progress") && now.After(r.DueAt),
		ExportAvailable: r.ExportUntil != nil && now.Before(*r.ExportUntil)}
	if staff {
		d.VerificationNote = r.VerificationNote
	}
	return d
}

func toRequests(rows []sqlc.DataSubjectRequest, staff bool) []requestDTO {
	out := make([]requestDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, toRequest(r, staff))
	}
	return out
}

type consentDTO struct {
	Purpose   string    `json:"purpose"`
	Granted   bool      `json:"granted"`
	Version   string    `json:"version"`
	Source    string    `json:"source"`
	CreatedAt time.Time `json:"createdAt"`
}

func consentLog(c *gin.Context, q *sqlc.Queries, userID uuid.UUID) ([]consentDTO, bool) {
	rows, err := q.ListConsentLog(c.Request.Context(), userID)
	if err != nil {
		platform.Fail(c, err)
		return nil, false
	}
	out := make([]consentDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, consentDTO{Purpose: r.Purpose, Granted: r.Granted, Version: r.Version, Source: r.Source, CreatedAt: r.CreatedAt})
	}
	return out, true
}

func (h *Handler) dueAt(c *gin.Context, q *sqlc.Queries) time.Time {
	hours := DefaultDueHours
	if _, err := platform.EffectiveSetting(c.Request.Context(), q, h.OrgID, SettingDueHours, &hours); err != nil || hours <= 0 {
		hours = DefaultDueHours
	}
	return time.Now().Add(time.Duration(hours) * time.Hour)
}

type newRequest struct {
	Kind             string `json:"kind"`
	Detail           string `json:"detail"`
	VerificationNote string `json:"verificationNote"`
}

func (r *newRequest) validate(manual bool) map[string]string {
	f := map[string]string{}
	if _, ok := kindLabels[r.Kind]; !ok {
		f["kind"] = "Pilih jenis permintaan."
	}
	r.Detail = strings.TrimSpace(r.Detail)
	if n := runeLen(r.Detail); n < 10 || n > maxDetail {
		f["detail"] = fmt.Sprintf("Uraikan permintaan Anda, 10 sampai %d karakter.", maxDetail)
	}
	r.VerificationNote = strings.TrimSpace(r.VerificationNote)
	if manual {
		if n := runeLen(r.VerificationNote); n < 10 || n > 500 {
			f["verificationNote"] = "Catat cara identitas pemohon diverifikasi (kanal, dokumen), 10 sampai 500 karakter."
		}
	}
	return f
}

func openConflict() error {
	return platform.ErrConflict("request_open", "Masih ada permintaan dengan jenis yang sama yang sedang diproses.")
}

// ---- Kandidat (/me) ----

// GET /me/privacy : consent log dan permintaan hak subjek data milik kandidat.
func (h *Handler) MyPrivacy(c *gin.Context) {
	p := auth.Current(c)
	rows, err := h.Q.ListDataSubjectRequestsByUser(c.Request.Context(), p.UserID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	consents, ok := consentLog(c, h.Q, p.UserID)
	if !ok {
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusOK, gin.H{"requests": toRequests(rows, false), "consents": consents})
}

// POST /me/data-requests {kind, detail}
func (h *Handler) SubmitMyRequest(c *gin.Context) {
	p := auth.Current(c)
	var req newRequest
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	if f := req.validate(false); len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	ctx := c.Request.Context()
	u, err := h.Q.GetUser(ctx, p.UserID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	if u.EmailVerifiedAt == nil {
		platform.Fail(c, platform.ErrConflict("email_unverified", "Verifikasi email Anda terlebih dahulu agar permintaan dapat dipastikan berasal dari pemilik data."))
		return
	}
	var out sqlc.DataSubjectRequest
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		out, err = q.InsertDataSubjectRequest(ctx, sqlc.InsertDataSubjectRequestParams{OrgID: h.OrgID, UserID: p.UserID, Kind: req.Kind,
			Detail: req.Detail, Channel: "portal", VerificationMethod: "account_session", CreatedBy: p.UserID, DueAt: h.dueAt(c, q)})
		if platform.IsNoRows(err) {
			return openConflict()
		}
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "candidate", Action: "privacy.request_submitted",
			TargetType: "data_subject_request", TargetID: out.ID.String(), RequestID: platform.RequestID(c), Detail: map[string]any{"kind": req.Kind, "channel": "portal"}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, toRequest(out, false))
}

// POST /me/data-requests/:id/cancel : hanya selama belum diproses petugas.
func (h *Handler) CancelMyRequest(c *gin.Context) {
	p := auth.Current(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound("Permintaan tidak ditemukan."))
		return
	}
	ctx := c.Request.Context()
	var out sqlc.DataSubjectRequest
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		r, err := q.LockDataSubjectRequest(ctx, sqlc.LockDataSubjectRequestParams{ID: id, OrgID: h.OrgID})
		if platform.IsNoRows(err) || (err == nil && r.UserID != p.UserID) {
			return platform.ErrNotFound("Permintaan tidak ditemukan.")
		}
		if err != nil {
			return err
		}
		if r.Status != "submitted" {
			return platform.ErrConflict("request_not_cancellable", "Permintaan yang sudah diproses petugas tidak dapat dibatalkan.")
		}
		if out, err = q.CancelDataSubjectRequest(ctx, sqlc.CancelDataSubjectRequestParams{ID: id, UserID: p.UserID}); err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "candidate", Action: "privacy.request_cancelled",
			TargetType: "data_subject_request", TargetID: id.String(), RequestID: platform.RequestID(c)})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toRequest(out, false))
}

// GET /me/data-requests/:id/export : salinan data untuk permintaan akses yang dipenuhi, selama ExportWindow.
func (h *Handler) MyExport(c *gin.Context) {
	p := auth.Current(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound("Permintaan tidak ditemukan."))
		return
	}
	ctx := c.Request.Context()
	var r sqlc.DataSubjectRequest
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		var err error
		r, err = h.Q.WithTx(tx).LockDataSubjectRequest(ctx, sqlc.LockDataSubjectRequestParams{ID: id, OrgID: h.OrgID})
		return err
	})
	if platform.IsNoRows(err) || (err == nil && r.UserID != p.UserID) {
		platform.Fail(c, platform.ErrNotFound("Permintaan tidak ditemukan."))
		return
	}
	if err != nil {
		platform.Fail(c, err)
		return
	}
	if r.ExportUntil == nil || time.Now().After(*r.ExportUntil) {
		platform.Fail(c, platform.ErrConflict("export_unavailable", "Salinan data tidak tersedia atau masa unduhnya sudah lewat. Ajukan permintaan akses baru bila diperlukan."))
		return
	}
	data, err := Export(ctx, h.Pool, p.UserID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	if err := platform.WriteAudit(ctx, h.Q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "candidate", Action: "privacy.export",
		TargetType: "user", TargetID: p.UserID.String(), RequestID: platform.RequestID(c), Detail: map[string]any{"requestId": id.String()}}); err != nil {
		platform.Fail(c, err)
		return
	}
	body, _ := json.MarshalIndent(gin.H{"dibuat": time.Now().UTC(), "kandidat": p.UserID, "data": data}, "", "  ")
	c.Header("Cache-Control", "private, no-store")
	c.Header("Content-Disposition", `attachment; filename="data-saya.json"`)
	c.Data(http.StatusOK, "application/json; charset=utf-8", body)
}

// ---- Petugas (/admin/privacy) ----

type queueDTO struct {
	sqlc.ListDataSubjectRequestQueueRow
	Overdue bool `json:"overdue"`
}

// GET /admin/privacy/requests?state=open|closed
func (h *Handler) ListRequests(c *gin.Context) {
	if !h.allowed(c) {
		return
	}
	rows, err := h.Q.ListDataSubjectRequestQueue(c.Request.Context(), sqlc.ListDataSubjectRequestQueueParams{OrgID: h.OrgID, Open: c.Query("state") != "closed"})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	now := time.Now()
	out := make([]queueDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, queueDTO{r, (r.Status == "submitted" || r.Status == "in_progress") && now.After(r.DueAt)})
	}
	c.JSON(http.StatusOK, gin.H{"items": out})
}

// GET /admin/privacy/candidates/:id : ringkasan kandidat, consent log, dan semua permintaannya.
func (h *Handler) CandidateDetail(c *gin.Context) {
	if !h.allowed(c) {
		return
	}
	d, ok := h.load(c)
	if !ok {
		return
	}
	rows, err := h.Q.ListDataSubjectRequestsByUser(c.Request.Context(), d.ID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	consents, ok := consentLog(c, h.Q, d.ID)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, gin.H{"candidate": d, "requests": toRequests(rows, true), "consents": consents})
}

// POST /admin/privacy/candidates/:id/requests {kind, detail, verificationNote}: permintaan dari kanal resmi selain portal.
func (h *Handler) RecordRequest(c *gin.Context) {
	if !h.allowed(c) {
		return
	}
	d, ok := h.load(c)
	if !ok {
		return
	}
	if d.AnonymizedAt != nil {
		platform.Fail(c, platform.ErrConflict("already_anonymized", "Data kandidat ini sudah dianonimkan."))
		return
	}
	var req newRequest
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	if f := req.validate(true); len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	ctx := c.Request.Context()
	p := auth.Current(c)
	var out sqlc.DataSubjectRequest
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		var err error
		out, err = q.InsertDataSubjectRequest(ctx, sqlc.InsertDataSubjectRequestParams{OrgID: h.OrgID, UserID: d.ID, Kind: req.Kind,
			Detail: req.Detail, Channel: "manual", VerificationMethod: "manual_document", VerificationNote: req.VerificationNote,
			CreatedBy: p.UserID, DueAt: h.dueAt(c, q)})
		if platform.IsNoRows(err) {
			return openConflict()
		}
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "privacy.request_recorded",
			TargetType: "data_subject_request", TargetID: out.ID.String(), RequestID: platform.RequestID(c),
			Detail: map[string]any{"kind": req.Kind, "channel": "manual", "candidateId": d.ID.String()}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, toRequest(out, true))
}

type decideReq struct {
	ExpectedVersion int32  `json:"expectedVersion"`
	Outcome         string `json:"outcome"`
	Response        string `json:"response"`
	ConfirmEmail    string `json:"confirmEmail"`
}

// lockForStaff mengunci permintaan dan memeriksa versi + status terbuka.
func (h *Handler) lockForStaff(c *gin.Context, q *sqlc.Queries, version int32) (sqlc.DataSubjectRequest, error) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return sqlc.DataSubjectRequest{}, platform.ErrNotFound("Permintaan tidak ditemukan.")
	}
	r, err := q.LockDataSubjectRequest(c.Request.Context(), sqlc.LockDataSubjectRequestParams{ID: id, OrgID: h.OrgID})
	if platform.IsNoRows(err) {
		return r, platform.ErrNotFound("Permintaan tidak ditemukan.")
	}
	if err != nil {
		return r, err
	}
	if r.Version != version {
		return r, platform.ErrConflict("stale_version", staleVersionMessage)
	}
	if r.Status != "submitted" && r.Status != "in_progress" {
		return r, platform.ErrConflict("request_closed", "Permintaan ini sudah ditutup.")
	}
	return r, nil
}

// POST /admin/privacy/requests/:id/start {expectedVersion}
func (h *Handler) StartRequest(c *gin.Context) {
	if !h.allowed(c) {
		return
	}
	var req decideReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	ctx := c.Request.Context()
	p := auth.Current(c)
	var out sqlc.DataSubjectRequest
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		r, err := h.lockForStaff(c, q, req.ExpectedVersion)
		if err != nil {
			return err
		}
		if r.Status != "submitted" {
			return platform.ErrConflict("request_started", "Permintaan sudah diproses.")
		}
		if out, err = q.StartDataSubjectRequest(ctx, sqlc.StartDataSubjectRequestParams{ID: r.ID, HandledBy: &p.UserID}); err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "privacy.request_started",
			TargetType: "data_subject_request", TargetID: r.ID.String(), RequestID: platform.RequestID(c)})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toRequest(out, true))
}

// POST /admin/privacy/requests/:id/complete {expectedVersion, outcome, response, confirmEmail}
// Penghapusan hanya dapat dipenuhi seluruhnya (anonimisasi, dengan konfirmasi email). Penolakan lewat /reject.
func (h *Handler) CompleteRequest(c *gin.Context) {
	h.close(c, false)
}

// POST /admin/privacy/requests/:id/reject {expectedVersion, response}
func (h *Handler) RejectRequest(c *gin.Context) {
	h.close(c, true)
}

func (h *Handler) close(c *gin.Context, reject bool) {
	if !h.allowed(c) {
		return
	}
	var req decideReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	req.Response = strings.TrimSpace(req.Response)
	f := map[string]string{}
	if n := runeLen(req.Response); n < 10 || n > maxResponse {
		f["response"] = fmt.Sprintf("Tuliskan tanggapan untuk kandidat, 10 sampai %d karakter.", maxResponse)
	}
	status, outcome := "rejected", "refused"
	if !reject {
		status, outcome = "completed", req.Outcome
		if outcome != "fulfilled" && outcome != "partially_fulfilled" {
			f["outcome"] = "Pilih hasil: dipenuhi atau dipenuhi sebagian."
		}
	}
	if len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	ctx := c.Request.Context()
	p := auth.Current(c)
	var out sqlc.DataSubjectRequest
	var files []string
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		r, err := h.lockForStaff(c, q, req.ExpectedVersion)
		if err != nil {
			return err
		}
		var exportUntil *time.Time
		erase := !reject && r.Kind == "erasure"
		switch {
		case erase:
			if outcome != "fulfilled" {
				return platform.ErrValidation(map[string]string{"outcome": "Permintaan penghapusan dipenuhi seluruhnya (anonimisasi) atau ditolak dengan alasan."})
			}
			u, err := q.GetUser(ctx, r.UserID)
			if err != nil {
				return err
			}
			if e, _ := auth.NormalizeEmail(req.ConfirmEmail); e != u.Email {
				return platform.ErrValidation(map[string]string{"confirmEmail": "Ketik ulang email kandidat persis untuk konfirmasi."})
			}
			if files, err = Anonymize(ctx, tx, r.UserID); err != nil {
				return Message(err)
			}
		case !reject && r.Kind == "access":
			t := time.Now().Add(ExportWindow)
			exportUntil = &t
		}
		if out, err = q.CloseDataSubjectRequest(ctx, sqlc.CloseDataSubjectRequestParams{ID: r.ID, Status: status, Outcome: &outcome,
			Response: req.Response, HandledBy: &p.UserID, ExportUntil: exportUntil}); err != nil {
			return err
		}
		action := "privacy.request_" + status
		if err := platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: action,
			TargetType: "data_subject_request", TargetID: r.ID.String(), Reason: req.Response, RequestID: platform.RequestID(c),
			Detail: map[string]any{"kind": r.Kind, "outcome": outcome, "candidateId": r.UserID.String()}}); err != nil {
			return err
		}
		if erase {
			// Akun sudah dianonimkan (alamat email tidak lagi ada): tanpa email pemberitahuan.
			return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "privacy.anonymize",
				TargetType: "user", TargetID: r.UserID.String(), Reason: "Permintaan penghapusan " + r.ID.String(), RequestID: platform.RequestID(c),
				Detail: map[string]any{"files": len(files), "requestId": r.ID.String()}})
		}
		_, err = platform.Enqueue(ctx, q, h.OrgID, notify.TopicDataRequestClosed, "data_subject_request", r.ID.String(),
			map[string]any{"userId": r.UserID, "kind": r.Kind, "judul": KindLabel(r.Kind)})
		return err
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	if failed := RemoveFiles(h.ObjectDir, files); len(failed) > 0 {
		slog.Warn("anonimisasi: berkas belum terhapus", "user", out.UserID.String(), "files", failed)
	}
	c.JSON(http.StatusOK, toRequest(out, true))
}

// POST /admin/privacy/candidates/:id/freeze {freeze, reason}: bekukan akun yang disalahgunakan (K-06) atau aktifkan kembali.
func (h *Handler) Freeze(c *gin.Context) {
	if !h.allowed(c) {
		return
	}
	d, ok := h.load(c)
	if !ok {
		return
	}
	var req struct {
		Freeze bool   `json:"freeze"`
		Reason string `json:"reason"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	req.Reason = strings.TrimSpace(req.Reason)
	if n := runeLen(req.Reason); n < 10 || n > 500 {
		platform.Fail(c, platform.ErrValidation(map[string]string{"reason": "Alasan 10 sampai 500 karakter."}))
		return
	}
	ctx := c.Request.Context()
	p := auth.Current(c)
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		action := "privacy.account_frozen"
		var n int64
		var err error
		if req.Freeze {
			n, err = q.FreezeCandidate(ctx, sqlc.FreezeCandidateParams{ID: d.ID, OrgID: h.OrgID, FrozenReason: req.Reason})
		} else {
			action = "privacy.account_unfrozen"
			n, err = q.UnfreezeCandidate(ctx, sqlc.UnfreezeCandidateParams{ID: d.ID, OrgID: h.OrgID})
		}
		if err != nil {
			return err
		}
		if n == 0 {
			if d.AnonymizedAt != nil {
				return platform.ErrConflict("already_anonymized", "Data kandidat ini sudah dianonimkan.")
			}
			if req.Freeze {
				return platform.ErrConflict("already_frozen", "Akun sudah dibekukan.")
			}
			return platform.ErrConflict("not_frozen", "Akun tidak sedang dibekukan.")
		}
		if req.Freeze {
			reason := "account_frozen"
			if _, err := q.RevokeUserSessions(ctx, sqlc.RevokeUserSessionsParams{UserID: d.ID, RevokeReason: &reason}); err != nil {
				return err
			}
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: action,
			TargetType: "user", TargetID: d.ID.String(), Reason: req.Reason, RequestID: platform.RequestID(c)})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"frozen": req.Freeze})
}
