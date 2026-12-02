package recruitment

// Pekerjaan 2-10 bagian b (BRD 4.1, K-06, UAT-16): koreksi NIK berapproval empat mata. Diajukan dari lamaran dalam scope
// identity.correct dengan bukti dokumen; diputus pemegang identity.correct_approve yang bukan pengaju. NIK baru disimpan
// terenkripsi hanya selama menunggu; nilai lama/baru tercatat sebagai 4 digit terakhir. Snapshot lamaran tidak diubah.
// Rekonsiliasi saat disetujui: klaim identitas terbuka diselesaikan, dan bila NIK baru cocok dengan data eks-karyawan,
// lamaran aktif yang belum pernah direview histori dievaluasi ulang (bisa membuka Need Review).

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"ats/db/sqlc"
	"ats/internal/auth"
	"ats/internal/identity"
	"ats/internal/platform"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// TopicNikCorrected: email ke kandidat bahwa NIK akunnya dikoreksi petugas (tanpa nilai NIK).
const TopicNikCorrected = "identity.nik_corrected"

type nikReconciliation struct {
	FormerEmployeeMatch bool  `json:"formerEmployeeMatch"`
	ClaimsResolved      int64 `json:"claimsResolved"`
	ReviewsOpened       int   `json:"reviewsOpened"`
	ApplicationsChecked int   `json:"applicationsChecked"`
}

type nikCorrectionDTO struct {
	ID              uuid.UUID       `json:"id"`
	ApplicationID   *uuid.UUID      `json:"applicationId"`
	OldNIKMasked    string          `json:"oldNikMasked"`
	NewNIKMasked    string          `json:"newNikMasked"`
	Reason          string          `json:"reason"`
	EvidenceNote    string          `json:"evidenceNote"`
	Status          string          `json:"status"`
	DecisionNote    string          `json:"decisionNote"`
	DecidedAt       *time.Time      `json:"decidedAt"`
	DecidedByName   *string         `json:"decidedByName"`
	RequestedByName string          `json:"requestedByName"`
	Reconciliation  json.RawMessage `json:"reconciliation"`
	Version         int32           `json:"version"`
	CreatedAt       time.Time       `json:"createdAt"`
}

func maskOrDash(last4 string) string {
	if last4 == "" {
		return "-"
	}
	return identity.Mask(last4)
}

// nikTarget: kandidat yang NIK-nya dikoreksi beserta konteks scope. App nil = jalur tingkat kandidat, hanya untuk scope
// seluruh organisasi (akun yang NIK-nya bentrok saat daftar tidak bisa melamar, jadi tidak punya lamaran).
type nikTarget struct {
	User uuid.UUID
	App  *uuid.UUID
	Unit *uuid.UUID
	Job  *uuid.UUID
}

func nikAllowed(p *auth.Principal, perm string, unit, job *uuid.UUID) bool {
	if unit == nil {
		return p.Scope(perm).OrgWide
	}
	return p.Can(perm, auth.Resource{Unit: *unit, Job: job})
}

// nikAppTarget: dari /applications/:id; lamaran di luar scope = 404, tanpa izin koreksi/putus = 403.
func (h *Handler) nikAppTarget(c *gin.Context) (nikTarget, *auth.Principal, bool) {
	app, p, ok := h.loadScopedApplication(c, auth.PermApplicationsRead)
	if !ok {
		return nikTarget{}, p, false
	}
	t := nikTarget{User: app.CandidateUserID, App: &app.ID, Unit: &app.UnitID, Job: &app.JobID}
	if !nikAllowed(p, auth.PermIdentityCorrect, t.Unit, t.Job) && !nikAllowed(p, auth.PermIdentityApprove, t.Unit, t.Job) {
		platform.Fail(c, platform.ErrForbidden())
		return t, p, false
	}
	return t, p, true
}

// nikCandidateTarget: dari /candidates/:id; hanya pemegang scope seluruh organisasi, selain itu 404.
func (h *Handler) nikCandidateTarget(c *gin.Context) (nikTarget, *auth.Principal, bool) {
	p := auth.Current(c)
	id, err := uuid.Parse(c.Param("id"))
	if err == nil && (p.Scope(auth.PermIdentityCorrect).OrgWide || p.Scope(auth.PermIdentityApprove).OrgWide) {
		u, gerr := h.Q.GetUser(c.Request.Context(), id)
		if gerr == nil && u.OrgID == h.OrgID && u.Kind == "candidate" {
			return nikTarget{User: id}, p, true
		}
		if gerr != nil && !platform.IsNoRows(gerr) {
			platform.Fail(c, gerr)
			return nikTarget{}, p, false
		}
	}
	platform.Fail(c, platform.ErrNotFound("Kandidat tidak ditemukan."))
	return nikTarget{}, p, false
}

// GET /applications/:id/nik-corrections dan /candidates/:id/nik-corrections: riwayat koreksi NIK kandidat.
func (h *Handler) ListNikCorrections(c *gin.Context) {
	if t, p, ok := h.nikAppTarget(c); ok {
		h.listNikCorrections(c, p, t)
	}
}

func (h *Handler) ListCandidateNikCorrections(c *gin.Context) {
	if t, p, ok := h.nikCandidateTarget(c); ok {
		h.listNikCorrections(c, p, t)
	}
}

func (h *Handler) listNikCorrections(c *gin.Context, p *auth.Principal, t nikTarget) {
	rows, err := h.Q.ListNikCorrectionsByUser(c.Request.Context(), t.User)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	out := make([]nikCorrectionDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, nikCorrectionDTO{ID: r.ID, ApplicationID: r.ApplicationID, OldNIKMasked: maskOrDash(r.OldLast4),
			NewNIKMasked: maskOrDash(r.NewLast4), Reason: r.Reason, EvidenceNote: r.EvidenceNote, Status: r.Status,
			DecisionNote: r.DecisionNote, DecidedAt: r.DecidedAt, DecidedByName: r.DecidedByName, RequestedByName: r.RequestedByName,
			Reconciliation: r.Reconciliation, Version: r.Version, CreatedAt: r.CreatedAt})
	}
	c.JSON(http.StatusOK, gin.H{"items": out, "canRequest": nikAllowed(p, auth.PermIdentityCorrect, t.Unit, t.Job)})
}

type nikCorrectionReq struct {
	NIK          string `json:"nik"`
	Reason       string `json:"reason"`
	EvidenceNote string `json:"evidenceNote"`
}

// POST /applications/:id/nik-corrections dan /candidates/:id/nik-corrections: ajukan koreksi NIK.
func (h *Handler) RequestNikCorrection(c *gin.Context) {
	if t, p, ok := h.nikAppTarget(c); ok {
		h.requestNikCorrection(c, p, t)
	}
}

func (h *Handler) RequestCandidateNikCorrection(c *gin.Context) {
	if t, p, ok := h.nikCandidateTarget(c); ok {
		h.requestNikCorrection(c, p, t)
	}
}

func (h *Handler) requestNikCorrection(c *gin.Context, p *auth.Principal, t nikTarget) {
	if !nikAllowed(p, auth.PermIdentityCorrect, t.Unit, t.Job) {
		platform.Fail(c, platform.ErrForbidden())
		return
	}
	var req nikCorrectionReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	f := map[string]string{}
	nik, err := identity.Normalize(req.NIK)
	if err != nil {
		f["nik"] = "NIK harus 16 digit angka."
	}
	reason, evidence := strings.TrimSpace(req.Reason), strings.TrimSpace(req.EvidenceNote)
	if n := len([]rune(reason)); n < 10 || n > 1000 {
		f["reason"] = "Alasan koreksi wajib 10 sampai 1000 karakter."
	}
	if n := len([]rune(evidence)); n < 10 || n > 500 {
		f["evidenceNote"] = "Sebutkan dokumen yang diperiksa (10 sampai 500 karakter), misalnya KTP asli atau Kartu Keluarga."
	}
	if len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	sealed, err := h.Keys.Seal(nik, h.OrgID[:])
	if err != nil {
		platform.Fail(c, err)
		return
	}
	ctx := c.Request.Context()
	var out sqlc.NikCorrection
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		u, err := q.GetUser(ctx, t.User)
		if err != nil {
			return err
		}
		if u.AnonymizedAt != nil {
			return platform.ErrConflict("already_anonymized", "Data kandidat sudah dianonimkan.")
		}
		old := ""
		cur, err := q.GetCandidateIdentity(ctx, t.User)
		switch {
		case err == nil:
			old = cur.NikLast4
			if string(cur.NikBlindIndex) == string(sealed.BlindIndex) {
				return platform.ErrValidation(map[string]string{"nik": "NIK baru sama dengan NIK yang tercatat."})
			}
		case !platform.IsNoRows(err):
			return err
		}
		if owner, err := q.IdentityOwnerByBlindIndex(ctx, sqlc.IdentityOwnerByBlindIndexParams{OrgID: h.OrgID, NikBlindIndex: sealed.BlindIndex}); err == nil && owner != t.User {
			return platform.ErrConflict("nik_in_use", "NIK baru sudah terkait akun kandidat lain. Selesaikan lewat verifikasi identitas manual, bukan koreksi.")
		} else if err != nil && !platform.IsNoRows(err) {
			return err
		}
		kv, iv := int32(sealed.KeyVersion), int32(sealed.IndexVersion)
		out, err = q.InsertNikCorrection(ctx, sqlc.InsertNikCorrectionParams{OrgID: h.OrgID, UserID: t.User,
			ApplicationID: t.App, UnitID: t.Unit, OldLast4: old, NewLast4: sealed.Last4, NewNikCiphertext: sealed.Ciphertext,
			NewNikNonce: sealed.Nonce, NewKeyVersion: &kv, NewBlindIndex: sealed.BlindIndex, NewBlindKeyVersion: &iv,
			Reason: reason, EvidenceNote: evidence, RequestedBy: p.UserID})
		if platform.IsNoRows(err) {
			return platform.ErrConflict("correction_pending", "Masih ada koreksi NIK kandidat ini yang menunggu keputusan.")
		}
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff",
			Action: "identity.correction_requested", TargetType: "candidate", TargetID: t.User.String(), ScopeUnit: t.Unit,
			Reason: reason, RequestID: platform.RequestID(c), Detail: map[string]any{"correctionId": out.ID.String(), "applicationId": t.App}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": out.ID, "status": out.Status, "version": out.Version,
		"oldNikMasked": maskOrDash(out.OldLast4), "newNikMasked": maskOrDash(out.NewLast4)})
}

type nikDecisionReq struct {
	ExpectedVersion int32  `json:"expectedVersion"`
	Note            string `json:"note"`
}

// POST /nik-corrections/:id/approve|reject|cancel.
func (h *Handler) ApproveNikCorrection(c *gin.Context) { h.decideNikCorrection(c, "approved") }
func (h *Handler) RejectNikCorrection(c *gin.Context)  { h.decideNikCorrection(c, "rejected") }
func (h *Handler) CancelNikCorrection(c *gin.Context)  { h.decideNikCorrection(c, "cancelled") }

func (h *Handler) decideNikCorrection(c *gin.Context, status string) {
	p := auth.Current(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound("Koreksi NIK tidak ditemukan."))
		return
	}
	var req nikDecisionReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	note := strings.TrimSpace(req.Note)
	if status == "rejected" && len([]rune(note)) < 10 {
		platform.Fail(c, platform.ErrValidation(map[string]string{"note": "Alasan penolakan wajib minimal 10 karakter."}))
		return
	}
	if len([]rune(note)) > 1000 {
		platform.Fail(c, platform.ErrValidation(map[string]string{"note": "Catatan maksimal 1000 karakter."}))
		return
	}
	perm := auth.PermIdentityApprove
	if status == "cancelled" {
		perm = auth.PermIdentityCorrect
	}
	ctx := c.Request.Context()
	var out sqlc.NikCorrection
	rec := nikReconciliation{}
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		cr, err := q.LockNikCorrection(ctx, sqlc.LockNikCorrectionParams{ID: id, OrgID: h.OrgID})
		if platform.IsNoRows(err) || (err == nil && !nikAllowed(p, perm, cr.UnitID, cr.JobID) &&
			(cr.UnitID == nil || !p.Can(auth.PermApplicationsRead, auth.Resource{Unit: *cr.UnitID, Job: cr.JobID}))) {
			return platform.ErrNotFound("Koreksi NIK tidak ditemukan.")
		}
		if err != nil {
			return err
		}
		if !nikAllowed(p, perm, cr.UnitID, cr.JobID) {
			return platform.ErrForbidden()
		}
		if cr.Version != req.ExpectedVersion {
			return platform.ErrConflict("stale_version", "Koreksi NIK sudah diubah orang lain. Muat ulang.")
		}
		if cr.Status != "pending" {
			return platform.ErrConflict("correction_closed", "Koreksi NIK ini sudah diputus atau dibatalkan.")
		}
		if status != "cancelled" && cr.RequestedBy == p.UserID {
			return platform.ErrConflict("same_approver", "Koreksi NIK harus diputus orang lain selain pengajunya.")
		}
		if status == "approved" {
			if rec, err = h.applyNikCorrection(c, q, cr, p.UserID); err != nil {
				return err
			}
		}
		recJSON, _ := json.Marshal(rec)
		var decidedBy *uuid.UUID
		if status != "cancelled" {
			decidedBy = &p.UserID
		} else {
			recJSON = []byte("{}")
		}
		out, err = q.CloseNikCorrection(ctx, sqlc.CloseNikCorrectionParams{ID: cr.ID, Status: status, DecidedBy: decidedBy,
			DecisionNote: note, Reconciliation: recJSON})
		if err != nil {
			return err
		}
		detail := map[string]any{"correctionId": cr.ID.String(), "applicationId": cr.ApplicationID}
		if status == "approved" {
			detail["reconciliation"] = rec
			if _, err := platform.Enqueue(ctx, q, h.OrgID, TopicNikCorrected, "user", cr.UserID.String(), gin.H{"userId": cr.UserID}); err != nil {
				return err
			}
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff",
			Action: "identity.correction_" + status, TargetType: "candidate", TargetID: cr.UserID.String(), ScopeUnit: cr.UnitID,
			Reason: note, RequestID: platform.RequestID(c), Detail: detail})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": out.ID, "status": out.Status, "version": out.Version, "reconciliation": rec})
}

// applyNikCorrection memasang NIK baru ke candidate_identities (atau membuatnya bila akun belum punya identitas karena
// NIK saat daftar bentrok), menyelesaikan klaim terbuka, lalu mengevaluasi ulang histori bila NIK baru cocok eks-karyawan.
func (h *Handler) applyNikCorrection(c *gin.Context, q *sqlc.Queries, cr sqlc.LockNikCorrectionRow, approver uuid.UUID) (nikReconciliation, error) {
	ctx := c.Request.Context()
	rec := nikReconciliation{}
	if owner, err := q.IdentityOwnerByBlindIndex(ctx, sqlc.IdentityOwnerByBlindIndexParams{OrgID: h.OrgID, NikBlindIndex: cr.NewBlindIndex}); err == nil && owner != cr.UserID {
		return rec, platform.ErrConflict("nik_in_use", "NIK baru sudah terkait akun kandidat lain sejak koreksi diajukan. Tolak koreksi ini.")
	} else if err != nil && !platform.IsNoRows(err) {
		return rec, err
	}
	var oldFormer *uuid.UUID
	cur, err := q.LockCandidateIdentity(ctx, cr.UserID)
	switch {
	case err == nil:
		if fe, err := q.GetActiveFormerEmployeeByBlindIndex(ctx, sqlc.GetActiveFormerEmployeeByBlindIndexParams{OrgID: h.OrgID,
			NikBlindIndex: cur.NikBlindIndex, BlindKeyVersion: cur.BlindKeyVersion}); err == nil {
			oldFormer = &fe.ID
		} else if !platform.IsNoRows(err) {
			return rec, err
		}
		if err := q.UpdateCandidateIdentityNik(ctx, sqlc.UpdateCandidateIdentityNikParams{UserID: cr.UserID, NikCiphertext: cr.NewNikCiphertext,
			NikNonce: cr.NewNikNonce, KeyVersion: *cr.NewKeyVersion, NikBlindIndex: cr.NewBlindIndex, BlindKeyVersion: *cr.NewBlindKeyVersion,
			NikLast4: cr.NewLast4}); err != nil {
			if platform.IsUniqueViolation(err, "candidate_identities_org_id_nik_blind_index_key") {
				return rec, platform.ErrConflict("nik_in_use", "NIK baru sudah terkait akun kandidat lain. Tolak koreksi ini.")
			}
			return rec, err
		}
	case platform.IsNoRows(err):
		if _, err := q.InsertCandidateIdentity(ctx, sqlc.InsertCandidateIdentityParams{OrgID: h.OrgID, UserID: cr.UserID,
			NikCiphertext: cr.NewNikCiphertext, NikNonce: cr.NewNikNonce, KeyVersion: *cr.NewKeyVersion, NikBlindIndex: cr.NewBlindIndex,
			BlindKeyVersion: *cr.NewBlindKeyVersion, NikLast4: cr.NewLast4}); err != nil {
			if platform.IsNoRows(err) {
				return rec, platform.ErrConflict("nik_in_use", "NIK baru sudah terkait akun kandidat lain. Tolak koreksi ini.")
			}
			return rec, err
		}
	default:
		return rec, err
	}
	if rec.ClaimsResolved, err = q.ResolveIdentityClaims(ctx, sqlc.ResolveIdentityClaimsParams{UserID: cr.UserID, ResolvedBy: &approver}); err != nil {
		return rec, err
	}
	fe, err := q.GetActiveFormerEmployeeByBlindIndex(ctx, sqlc.GetActiveFormerEmployeeByBlindIndexParams{OrgID: h.OrgID,
		NikBlindIndex: cr.NewBlindIndex, BlindKeyVersion: *cr.NewBlindKeyVersion})
	if platform.IsNoRows(err) {
		return rec, nil
	}
	if err != nil {
		return rec, err
	}
	rec.FormerEmployeeMatch = true
	if oldFormer != nil && *oldFormer == fe.ID {
		return rec, nil
	}
	apps, err := q.ListActiveApplicationsWithoutReview(ctx, cr.UserID)
	if err != nil {
		return rec, err
	}
	now := time.Now()
	for _, a := range apps {
		rec.ApplicationsChecked++
		cat, err := OpenHistoryReview(ctx, q, h.OrgID, a.JobApplication, a.Track, now)
		if err != nil {
			return rec, err
		}
		if cat != CategoryGreen {
			rec.ReviewsOpened++
		}
	}
	return rec, nil
}
