package recruitment

// Pekerjaan 2-4 (BRD 3.1): approval PTK bertingkat (level 1 HR, level 2 Manajemen), amandemen penambahan headcount,
// dan rincian PTK. Level wajib dihitung saat diajukan dari headcount dan pengaturan requisition.mgmt_min_headcount,
// lalu dibekukan di baris PTK/amandemen agar perubahan pengaturan tidak mengubah pengajuan yang sedang berjalan.

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"ats/db/sqlc"
	"ats/internal/auth"
	"ats/internal/platform"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	SettingMgmtMinHeadcount = "requisition.mgmt_min_headcount"
	// DefaultMgmtMinHeadcount: PTK dengan kebutuhan >= 10 orang wajib disetujui Manajemen; 0 = level Manajemen tidak dipakai.
	DefaultMgmtMinHeadcount = 10
)

var levelName = map[int16]string{1: "HR", 2: "Manajemen"}

func mgmtMinHeadcount(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID) (int, error) {
	return settingInt(ctx, q, orgID, SettingMgmtMinHeadcount, DefaultMgmtMinHeadcount, 0, 1000)
}

// approvalLevelsFor: jumlah level wajib untuk headcount tertentu.
func approvalLevelsFor(headcount int32, minMgmt int) int16 {
	if minMgmt > 0 && int(headcount) >= minMgmt {
		return 2
	}
	return 1
}

// levelPerm: izin pemutus untuk level tertentu.
func levelPerm(level int16) string {
	if level >= 2 {
		return auth.PermRequisitionsMgmt
	}
	return auth.PermRequisitionsApprove
}

func levelStageName(level, levels int16) string {
	if levels <= 1 {
		return "Persetujuan PTK"
	}
	return fmt.Sprintf("Persetujuan PTK level %d dari %d (%s)", level, levels, levelName[level])
}

// ptkCaps: kapasitas principal untuk memutus level berjalan PTK/amandemen. requester tidak boleh memutus atau diwakili;
// pemutus level sebelumnya untuk subjek yang sama tidak boleh memutus level berikutnya (empat mata), baik langsung
// maupun atas nama orang itu. selfEarlier = principal sendiri sudah memutus level sebelumnya.
func ptkCaps(ctx context.Context, q *sqlc.Queries, p *auth.Principal, r sqlc.Requisition, requester uuid.UUID, level int16,
	amendmentID *uuid.UUID) (caps []capacityDTO, selfEarlier bool, err error) {
	perm := levelPerm(level)
	res := auth.Resource{Unit: r.UnitID}
	if !p.Can(perm, res) || requester == p.UserID {
		return []capacityDTO{}, false, nil
	}
	prior, err := q.ListRequisitionApprovals(ctx, r.ID)
	if err != nil {
		return nil, false, err
	}
	earlier := map[uuid.UUID]bool{}
	for _, a := range prior {
		sameSubject := (a.AmendmentID == nil && amendmentID == nil) || (a.AmendmentID != nil && amendmentID != nil && *a.AmendmentID == *amendmentID)
		if sameSubject && a.Level < level {
			earlier[a.DecidedBy] = true
		}
	}
	caps = approvalCapacities(p, perm, res, nil, func(u uuid.UUID) bool { return u == requester || earlier[u] })
	caps = slices.DeleteFunc(caps, func(c capacityDTO) bool { return c.OnBehalfOf == nil && earlier[p.UserID] })
	return caps, earlier[p.UserID], nil
}

// ptkDecision: pemeriksaan bersama keputusan PTK dan amandemen di level berjalan; mengembalikan atas nama siapa.
func ptkDecision(ctx context.Context, q *sqlc.Queries, p *auth.Principal, r sqlc.Requisition, requester uuid.UUID, level int16,
	amendmentID *uuid.UUID, onBehalfOf *uuid.UUID) (*uuid.UUID, error) {
	if !p.Can(levelPerm(level), auth.Resource{Unit: r.UnitID}) {
		return nil, platform.ErrForbidden()
	}
	if requester == p.UserID {
		return nil, platform.ErrConflict("self_approval", "Anda tidak dapat menyetujui pengajuan Anda sendiri.")
	}
	caps, selfEarlier, err := ptkCaps(ctx, q, p, r, requester, level, amendmentID)
	if err != nil {
		return nil, err
	}
	if len(caps) == 0 {
		if selfEarlier {
			return nil, platform.ErrConflict("same_approver", "Anda sudah memutus level sebelumnya; level ini harus diputus orang lain.")
		}
		return nil, platform.ErrConflict("self_approval", "Pemohon tidak dapat diwakili dan pemutus level sebelumnya tidak dapat memutus level ini.")
	}
	capa, err := pickCapacity(caps, onBehalfOf)
	if err != nil {
		return nil, err
	}
	return capa.OnBehalfOf, nil
}

// decideRequisition: approve/reject PTK berstatus submitted di level berjalan. Dipanggil dengan PTK terkunci.
func decideRequisition(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID, p *auth.Principal, r sqlc.Requisition, action string,
	version int32, note string, onBehalfOf *uuid.UUID) (sqlc.Requisition, *uuid.UUID, error) {
	ob, err := ptkDecision(ctx, q, p, r, r.RequestedBy, r.ApprovalLevel, nil, onBehalfOf)
	if err != nil {
		return r, nil, err
	}
	if action == "reject" && len(strings.TrimSpace(note)) < 5 {
		return r, nil, platform.ErrValidation(map[string]string{"note": "Alasan penolakan wajib diisi."})
	}
	if r.Version != version {
		return r, nil, platform.ErrConflict("stale_version", "Permintaan sudah diubah orang lain. Muat ulang.")
	}
	decision := map[string]string{"approve": "approved", "reject": "rejected"}[action]
	if err := q.InsertRequisitionApproval(ctx, sqlc.InsertRequisitionApprovalParams{OrgID: orgID, RequisitionID: r.ID, Level: r.ApprovalLevel,
		Decision: decision, DecidedBy: p.UserID, DecidedOnBehalfOf: ob, Note: strings.TrimSpace(note)}); err != nil {
		return r, nil, err
	}
	var out sqlc.Requisition
	if action == "approve" && r.ApprovalLevel < r.ApprovalLevels {
		out, err = q.AdvanceRequisitionLevel(ctx, sqlc.AdvanceRequisitionLevelParams{ID: r.ID, ExpectedVersion: version})
	} else {
		out, err = q.SetRequisitionStatus(ctx, sqlc.SetRequisitionStatusParams{ID: r.ID, Status: decision, DecidedBy: &p.UserID, Note: note,
			ExpectedVersion: version, DecidedOnBehalfOf: ob})
	}
	if platform.IsNoRows(err) {
		return r, nil, platform.ErrConflict("stale_version", "Permintaan sudah diubah orang lain. Muat ulang.")
	}
	return out, ob, err
}

// ---- Rincian PTK

type ptkApprovalDTO struct {
	Level          int16      `json:"level"`
	LevelName      string     `json:"levelName"`
	Decision       string     `json:"decision"`
	Note           string     `json:"note"`
	DecidedByName  string     `json:"decidedByName"`
	OnBehalfOfName *string    `json:"onBehalfOfName"`
	AmendmentID    *uuid.UUID `json:"amendmentId"`
	CreatedAt      time.Time  `json:"createdAt"`
}

type amendmentDTO struct {
	ID              uuid.UUID     `json:"id"`
	HeadcountFrom   int32         `json:"headcountFrom"`
	HeadcountTo     int32         `json:"headcountTo"`
	Reason          string        `json:"reason"`
	Status          string        `json:"status"`
	ApprovalLevel   int16         `json:"approvalLevel"`
	ApprovalLevels  int16         `json:"approvalLevels"`
	Version         int32         `json:"version"`
	RequestedByName string        `json:"requestedByName"`
	CreatedAt       time.Time     `json:"createdAt"`
	DecidedAt       *time.Time    `json:"decidedAt"`
	CanCancel       bool          `json:"canCancel"`
	Capacities      []capacityDTO `json:"capacities"`
}

// ptkCapacities: seperti ptkCaps, untuk tampilan (galat dianggap tanpa kapasitas).
func ptkCapacities(ctx context.Context, q *sqlc.Queries, p *auth.Principal, r sqlc.Requisition, requester uuid.UUID, level int16, amendmentID *uuid.UUID) []capacityDTO {
	caps, _, err := ptkCaps(ctx, q, p, r, requester, level, amendmentID)
	if err != nil {
		return []capacityDTO{}
	}
	return caps
}

// canAmend: pemohon/hiring manager PTK, atau pengelola lowongan di unit PTK.
func canAmend(p *auth.Principal, r sqlc.Requisition) bool {
	return r.RequestedBy == p.UserID || (r.HiringManagerID != nil && *r.HiringManagerID == p.UserID) ||
		p.Can(auth.PermJobsManage, auth.Resource{Unit: r.UnitID})
}

// lockVisibleRequisition: PTK dalam organisasi yang terlihat principal (milik sendiri atau requisitions.read di unit).
func lockVisibleRequisition(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID, p *auth.Principal, id uuid.UUID) (sqlc.Requisition, error) {
	r, err := q.LockRequisition(ctx, id)
	if platform.IsNoRows(err) || (err == nil && r.OrgID != orgID) {
		return r, platform.ErrNotFound("Permintaan tidak ditemukan.")
	}
	if err != nil {
		return r, err
	}
	own := r.RequestedBy == p.UserID || (r.HiringManagerID != nil && *r.HiringManagerID == p.UserID)
	if !own && !p.Can(auth.PermRequisitionsRead, auth.Resource{Unit: r.UnitID}) {
		return r, platform.ErrNotFound("Permintaan tidak ditemukan.")
	}
	return r, nil
}

// GET /requisitions/:id: PTK + jejak keputusan per level + amandemen + kapasitas memutus.
func (h *Handler) GetRequisition(c *gin.Context) {
	p := auth.Current(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound(""))
		return
	}
	ctx := c.Request.Context()
	var body gin.H
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		r, err := lockVisibleRequisition(ctx, q, h.OrgID, p, id)
		if err != nil {
			return err
		}
		apprs, err := q.ListRequisitionApprovals(ctx, r.ID)
		if err != nil {
			return err
		}
		approvals := make([]ptkApprovalDTO, 0, len(apprs))
		for _, a := range apprs {
			approvals = append(approvals, ptkApprovalDTO{Level: a.Level, LevelName: levelName[a.Level], Decision: a.Decision, Note: a.Note,
				DecidedByName: a.DecidedByName, OnBehalfOfName: a.OnBehalfOfName, AmendmentID: a.AmendmentID, CreatedAt: a.CreatedAt})
		}
		ams, err := q.ListAmendments(ctx, r.ID)
		if err != nil {
			return err
		}
		amendments := make([]amendmentDTO, 0, len(ams))
		hasOpen := false
		for _, m := range ams {
			d := amendmentDTO{ID: m.ID, HeadcountFrom: m.HeadcountFrom, HeadcountTo: m.HeadcountTo, Reason: m.Reason, Status: m.Status,
				ApprovalLevel: m.ApprovalLevel, ApprovalLevels: m.ApprovalLevels, Version: m.Version, RequestedByName: m.RequestedByName,
				CreatedAt: m.CreatedAt, DecidedAt: m.DecidedAt, Capacities: []capacityDTO{}}
			if m.Status == "submitted" {
				hasOpen = true
				d.CanCancel = m.RequestedBy == p.UserID
				mid := m.ID
				d.Capacities = ptkCapacities(ctx, q, p, r, m.RequestedBy, m.ApprovalLevel, &mid)
			}
			amendments = append(amendments, d)
		}
		caps := []capacityDTO{}
		if r.Status == "submitted" {
			caps = ptkCapacities(ctx, q, p, r, r.RequestedBy, r.ApprovalLevel, nil)
		}
		body = gin.H{"requisition": r, "approvals": approvals, "amendments": amendments, "capacities": caps,
			"stageName": levelStageName(r.ApprovalLevel, r.ApprovalLevels),
			"canAmend":  r.Status == "approved" && !hasOpen && canAmend(p, r) && r.Headcount < 1000}
		return nil
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, body)
}

// ---- Amandemen headcount

// POST /requisitions/:id/amendments: ajukan penambahan headcount PTK yang sudah disetujui.
func (h *Handler) CreateAmendment(c *gin.Context) {
	p := auth.Current(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound(""))
		return
	}
	var req struct {
		HeadcountTo int32  `json:"headcountTo"`
		Reason      string `json:"reason"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	ctx := c.Request.Context()
	var out sqlc.RequisitionAmendment
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		r, err := lockVisibleRequisition(ctx, q, h.OrgID, p, id)
		if err != nil {
			return err
		}
		if !canAmend(p, r) {
			return platform.ErrForbidden()
		}
		if r.Status != "approved" {
			return platform.ErrConflict("invalid_status", "Amandemen hanya untuk PTK yang sudah disetujui.")
		}
		f := map[string]string{}
		if req.HeadcountTo <= r.Headcount || req.HeadcountTo > 1000 {
			f["headcountTo"] = fmt.Sprintf("Kebutuhan baru harus lebih dari %d dan paling banyak 1000.", r.Headcount)
		}
		reason := strings.TrimSpace(req.Reason)
		if n := utf8.RuneCountInString(reason); n < 10 || n > 2000 {
			f["reason"] = "Alasan 10 sampai 2000 karakter."
		}
		if len(f) > 0 {
			return platform.ErrValidation(f)
		}
		minMgmt, err := mgmtMinHeadcount(ctx, q, h.OrgID)
		if err != nil {
			return err
		}
		out, err = q.InsertAmendment(ctx, sqlc.InsertAmendmentParams{OrgID: h.OrgID, RequisitionID: r.ID, HeadcountFrom: r.Headcount,
			HeadcountTo: req.HeadcountTo, Reason: reason, RequestedBy: p.UserID, ApprovalLevels: approvalLevelsFor(req.HeadcountTo, minMgmt)})
		if platform.IsUniqueViolation(err, "requisition_amendments_one_open") {
			return platform.ErrConflict("amendment_open", "Masih ada amandemen PTK ini yang menunggu keputusan.")
		}
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "requisition.amendment_submit",
			TargetType: "requisition", TargetID: r.ID.String(), ScopeUnit: &r.UnitID, Reason: reason, RequestID: platform.RequestID(c),
			Detail: map[string]any{"amendmentId": out.ID, "headcountFrom": r.Headcount, "headcountTo": req.HeadcountTo, "levels": out.ApprovalLevels}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, out)
}

// POST /requisition-amendments/:id/{approve,reject,cancel}. Urutan kunci: PTK lalu amandemen (sama dengan ubah kuota
// lowongan yang mengunci PTK).
func (h *Handler) AmendmentAction(action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		p := auth.Current(c)
		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			platform.Fail(c, platform.ErrNotFound(""))
			return
		}
		var req struct {
			Version    int32      `json:"version"`
			Note       string     `json:"note"`
			OnBehalfOf *uuid.UUID `json:"onBehalfOf"`
		}
		if err := platform.BindJSON(c, &req); err != nil {
			platform.Fail(c, err)
			return
		}
		ctx := c.Request.Context()
		var out sqlc.RequisitionAmendment
		err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
			q := h.Q.WithTx(tx)
			peek, err := q.LockAmendment(ctx, id)
			if platform.IsNoRows(err) || (err == nil && peek.OrgID != h.OrgID) {
				return platform.ErrNotFound("Amandemen tidak ditemukan.")
			}
			if err != nil {
				return err
			}
			r, err := lockVisibleRequisition(ctx, q, h.OrgID, p, peek.RequisitionID)
			if err != nil {
				return err
			}
			m := peek
			if m.Status != "submitted" {
				return platform.ErrConflict("invalid_status", "Amandemen ini sudah diputus atau dibatalkan.")
			}
			if m.Version != req.Version {
				return platform.ErrConflict("stale_version", "Amandemen sudah diubah orang lain. Muat ulang.")
			}
			var ob *uuid.UUID
			detail := map[string]any{"amendmentId": m.ID, "headcountFrom": m.HeadcountFrom, "headcountTo": m.HeadcountTo, "level": m.ApprovalLevel}
			switch action {
			case "cancel":
				if m.RequestedBy != p.UserID {
					return platform.ErrForbidden()
				}
				out, err = q.FinishAmendment(ctx, sqlc.FinishAmendmentParams{ID: m.ID, Status: "cancelled", ExpectedVersion: req.Version})
			case "approve", "reject":
				mid := m.ID
				ob, err = ptkDecision(ctx, q, p, r, m.RequestedBy, m.ApprovalLevel, &mid, req.OnBehalfOf)
				if err != nil {
					return err
				}
				if action == "reject" && len(strings.TrimSpace(req.Note)) < 5 {
					return platform.ErrValidation(map[string]string{"note": "Alasan penolakan wajib diisi."})
				}
				decision := map[string]string{"approve": "approved", "reject": "rejected"}[action]
				if err := q.InsertRequisitionApproval(ctx, sqlc.InsertRequisitionApprovalParams{OrgID: h.OrgID, RequisitionID: r.ID, AmendmentID: &mid,
					Level: m.ApprovalLevel, Decision: decision, DecidedBy: p.UserID, DecidedOnBehalfOf: ob, Note: strings.TrimSpace(req.Note)}); err != nil {
					return err
				}
				switch {
				case action == "approve" && m.ApprovalLevel < m.ApprovalLevels:
					out, err = q.AdvanceAmendmentLevel(ctx, sqlc.AdvanceAmendmentLevelParams{ID: m.ID, ExpectedVersion: req.Version})
				case action == "approve":
					if r.Status != "approved" || r.Headcount != m.HeadcountFrom {
						return platform.ErrConflict("requisition_changed", "PTK sudah berubah sejak amandemen diajukan. Batalkan dan ajukan ulang.")
					}
					if _, err := q.SetRequisitionHeadcount(ctx, sqlc.SetRequisitionHeadcountParams{ID: r.ID, Headcount: m.HeadcountTo}); err != nil {
						return err
					}
					out, err = q.FinishAmendment(ctx, sqlc.FinishAmendmentParams{ID: m.ID, Status: "approved", ExpectedVersion: req.Version})
				default:
					out, err = q.FinishAmendment(ctx, sqlc.FinishAmendmentParams{ID: m.ID, Status: "rejected", ExpectedVersion: req.Version})
				}
			}
			if platform.IsNoRows(err) {
				return platform.ErrConflict("stale_version", "Amandemen sudah diubah orang lain. Muat ulang.")
			}
			if err != nil {
				return err
			}
			return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff",
				Action: "requisition.amendment_" + action, TargetType: "requisition", TargetID: r.ID.String(), ScopeUnit: &r.UnitID,
				Reason: req.Note, RequestID: platform.RequestID(c), Detail: onBehalfDetail(detail, ob)})
		})
		if err != nil {
			platform.Fail(c, err)
			return
		}
		c.JSON(http.StatusOK, out)
	}
}

// ---- Antrean dan SLA

func (h *Handler) amendmentQueueItems(ctx context.Context, p *auth.Principal, s auth.Scope, hours int, onlyActionable, onlyBreached bool) ([]queueItem, error) {
	out := []queueItem{}
	if !s.OrgWide && len(s.Units) == 0 {
		return out, nil
	}
	rows, err := h.Q.ListPendingAmendments(ctx, sqlc.ListPendingAmendmentsParams{OrgID: h.OrgID, OrgWide: s.OrgWide, UnitIds: s.Units})
	if err != nil {
		return nil, err
	}
	for _, m := range rows {
		if onlyBreached && !m.Breached {
			continue
		}
		caps := []capacityDTO{}
		if onlyActionable {
			r, err := h.Q.GetRequisition(ctx, m.RequisitionID)
			if err != nil {
				return nil, err
			}
			mid := m.ID
			caps = ptkCapacities(ctx, h.Q, p, r, m.RequestedBy, m.ApprovalLevel, &mid)
			if len(caps) == 0 {
				continue
			}
		}
		due := m.EnteredAt.Add(time.Duration(hours) * time.Hour)
		rid := m.RequisitionID
		out = append(out, queueItem{Kind: "requisition_amendment", ID: m.ID, Version: m.Version,
			Title:    fmt.Sprintf("%s %s: kebutuhan %d menjadi %d", m.Number, m.Title, m.HeadcountFrom, m.HeadcountTo),
			Subtitle: m.RequestedByName, UnitName: m.UnitName, StageName: "Amandemen " + strings.ToLower(levelStageName(m.ApprovalLevel, m.ApprovalLevels)),
			EnteredAt: m.EnteredAt, DueAt: &due, SLAHours: &hours, Breached: m.Breached, Capacities: caps, RequisitionID: &rid})
	}
	return out, nil
}

// breachPTK: catat lewat SLA PTK atau amandemen di level berjalan sekali, kirim pengingat ke pemutus level itu
// (dan delegate-nya) serta eskalasi. Dipanggil dengan baris subjek sudah terkunci dan masih sesuai.
func breachPTK(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID, tz string, hours int, subjectType string, subjectID, unitID, requester uuid.UUID,
	level int16, label string, enteredAt time.Time, entryRef int64) (bool, error) {
	due := enteredAt.Add(time.Duration(hours) * time.Hour)
	id, err := q.InsertSLABreach(ctx, sqlc.InsertSLABreachParams{OrgID: orgID, SubjectType: subjectType, SubjectID: subjectID, EntryRef: entryRef,
		UnitID: unitID, DueAt: due, SlaHours: int32(hours)})
	if platform.IsNoRows(err) || (err == nil && id == 0) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	notRequester := func(u sqlc.ListUsersWithPermissionRow) bool { return u.ID == requester }
	approvers, err := usersWith(ctx, q, orgID, levelPerm(level), nil, unitID, nil)
	if err != nil {
		return false, err
	}
	approvers = slices.DeleteFunc(approvers, notRequester)
	approvers, err = withDelegates(ctx, q, approvers, "requisition", unitID)
	if err != nil {
		return false, err
	}
	approvers = slices.DeleteFunc(approvers, notRequester)
	esc, err := usersWith(ctx, q, orgID, auth.PermApprovalsEscalation, nil, unitID, nil)
	if err != nil {
		return false, err
	}
	vars := map[string]string{"judul": label, "tahap": "Persetujuan " + levelName[level], "waktu": whenLabel(due, tz)}
	if err := enqueueSLANotices(ctx, q, orgID, subjectType, subjectID.String(), slaNotice{approvers, esc}, vars); err != nil {
		return false, err
	}
	if len(esc) == 0 {
		slog.Warn("lewat SLA tanpa penerima eskalasi", "subject_type", subjectType, "subject_id", subjectID.String())
	}
	return true, platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: orgID, ActorKind: "system", Action: "approval.sla_breached",
		TargetType: subjectType, TargetID: subjectID.String(), ScopeUnit: &unitID,
		Detail: map[string]any{"entryRef": entryRef, "dueAt": due, "slaHours": hours, "level": level, "reminders": len(approvers), "escalations": len(esc)}})
}

func breachRequisition(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID, tz string, hours int, d sqlc.DueRequisitionsRow) (bool, error) {
	r, err := q.LockRequisition(ctx, d.ID)
	if err != nil {
		return false, err
	}
	entered := r.LevelEnteredAt
	if entered == nil {
		entered = r.SubmittedAt
	}
	if r.Status != "submitted" || entered == nil || !entered.Equal(d.EnteredAt) || r.ApprovalLevel != d.ApprovalLevel {
		return false, nil
	}
	return breachPTK(ctx, q, orgID, tz, hours, "requisition", d.ID, d.UnitID, d.RequestedBy, d.ApprovalLevel,
		"PTK "+d.Number+" "+d.Title, d.EnteredAt, d.EntryRef)
}

func breachAmendment(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID, tz string, hours int, d sqlc.DueAmendmentsRow) (bool, error) {
	m, err := q.LockAmendment(ctx, d.ID)
	if err != nil {
		return false, err
	}
	if m.Status != "submitted" || !m.LevelEnteredAt.Equal(d.EnteredAt) || m.ApprovalLevel != d.ApprovalLevel {
		return false, nil
	}
	return breachPTK(ctx, q, orgID, tz, hours, "requisition_amendment", d.ID, d.UnitID, d.RequestedBy, d.ApprovalLevel,
		"amandemen PTK "+d.Number+" "+d.Title, d.EnteredAt, d.EntryRef)
}
