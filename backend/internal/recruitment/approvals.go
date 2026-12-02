package recruitment

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"ats/db/sqlc"
	"ats/internal/auth"
	"ats/internal/notify"
	"ats/internal/platform"
	"ats/internal/workflow"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Pekerjaan 2-3 (BRD 4.4, K-03, UAT-05/06): delegasi kewenangan approval, SLA dengan pengingat dan eskalasi,
// antrean persetujuan. Lewat SLA tidak pernah memindahkan lamaran atau mengubah status PTK.

const (
	// DefaultSLAHours: bawaan 2x24 jam bila pengaturan belum diisi.
	DefaultSLAHours       = 48
	SettingSLADefault     = "approval.sla_hours.default"
	SettingSLARequisition = "approval.sla_hours.requisition"
	MaxDelegationDays     = 90
	// Toleransi tanggal mulai di masa lalu (jam pengisi formulir dan server bisa berbeda beberapa menit).
	delegationBackdate = time.Hour
	approvalQueuePath  = "/staf/persetujuan"
)

var delegationScopes = []string{"all", "application", "requisition", "history_review"}

// slaHours membaca pengaturan SLA yang berlaku; nilai tidak sah atau belum diatur memakai bawaan.
func slaHours(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID, key string) (int, error) {
	var v int
	ver, err := platform.EffectiveSetting(ctx, q, orgID, key, &v)
	if err != nil {
		return 0, err
	}
	if ver == 0 || v < 1 || v > workflow.MaxSLAHours {
		return DefaultSLAHours, nil
	}
	return v, nil
}

// ---- Kapasitas memutus: diri sendiri atau atas nama pemberi delegasi

type capacityDTO struct {
	OnBehalfOf *uuid.UUID `json:"onBehalfOf"`
	Name       string     `json:"name"`
}

// approvalCapacities: kapasitas yang sah untuk memutus pada res. Diri sendiri lebih dulu (bila grant sendiri cocok),
// lalu setiap pemberi delegasi. stageRoles nil = tanpa syarat peran (PTK). excluded(u) = orang yang tidak boleh
// diwakili (mis. pemohon PTK atau orang yang sudah memutus).
func approvalCapacities(p *auth.Principal, perm string, res auth.Resource, stageRoles []string, excluded func(uuid.UUID) bool) []capacityDTO {
	match := func(onBehalf *uuid.UUID) bool {
		roles := p.RolesForAs(perm, res, onBehalf)
		if stageRoles == nil {
			return len(roles) > 0
		}
		return slices.ContainsFunc(roles, func(r string) bool { return slices.Contains(stageRoles, r) })
	}
	out := []capacityDTO{}
	if match(nil) && !excluded(p.UserID) {
		out = append(out, capacityDTO{Name: p.Name})
	}
	for _, d := range p.Delegators(perm, res) {
		id := d.UserID
		if match(&id) && !excluded(id) {
			out = append(out, capacityDTO{OnBehalfOf: &id, Name: d.Name})
		}
	}
	return out
}

// pickCapacity memilih kapasitas: yang diminta (harus ada di daftar), atau diri sendiri, atau satu-satunya
// delegasi. Lebih dari satu delegasi tanpa pilihan = 422 supaya keputusan tidak diatasnamakan orang yang salah.
func pickCapacity(caps []capacityDTO, requested *uuid.UUID) (capacityDTO, error) {
	if requested != nil {
		for _, c := range caps {
			if c.OnBehalfOf != nil && *c.OnBehalfOf == *requested {
				return c, nil
			}
		}
		return capacityDTO{}, &platform.APIError{Status: http.StatusForbidden, Code: "approval_not_permitted",
			Message: "Anda tidak memegang delegasi aktif dari orang tersebut untuk persetujuan ini."}
	}
	for _, c := range caps {
		if c.OnBehalfOf == nil {
			return c, nil
		}
	}
	switch len(caps) {
	case 0:
		return capacityDTO{}, &platform.APIError{Status: http.StatusForbidden, Code: "approval_not_permitted",
			Message: "Anda tidak berwenang memberi keputusan pada persetujuan ini."}
	case 1:
		return caps[0], nil
	}
	return capacityDTO{}, platform.ErrValidation(map[string]string{"onBehalfOf": "Pilih atas nama siapa keputusan ini diberikan."})
}

// decidedOrSelf menghitung pengecualian kapasitas untuk entri tahap approval saat ini (baris transisi terakhir ke
// tahap itu): blockAll bila pelaku sudah memutus atau (tanpa izin setuju-sendiri) dialah yang memindahkan lamaran;
// excluded(u) untuk orang yang sudah diwakili atau yang memindahkan lamaran.
func decidedOrSelf(me uuid.UUID, stage string, allowSelf bool, ts []sqlc.ListTransitionsRow, approvals []sqlc.ListApprovalsRow) (bool, func(uuid.UUID) bool) {
	var entry int64
	var enteredBy *uuid.UUID
	for _, t := range ts {
		if t.ToStage == stage && t.ID > entry {
			entry, enteredBy = t.ID, t.ActorUserID
		}
	}
	principals := []uuid.UUID{}
	for _, a := range approvals {
		if a.StageKey != stage || a.StageEntrySeq != entry || a.InvalidatedAt != nil {
			continue
		}
		if a.ApproverUserID == me {
			return true, nil
		}
		principals = append(principals, a.ApproverUserID)
		if a.OnBehalfOfUserID != nil {
			principals = append(principals, *a.OnBehalfOfUserID)
		}
	}
	movedBy := func(u uuid.UUID) bool { return !allowSelf && enteredBy != nil && *enteredBy == u }
	if movedBy(me) {
		return true, nil
	}
	return false, func(u uuid.UUID) bool { return movedBy(u) || slices.Contains(principals, u) }
}

func onBehalfDetail(d map[string]any, onBehalf *uuid.UUID) map[string]any {
	if onBehalf != nil {
		d["onBehalfOf"] = onBehalf.String()
	}
	return d
}

// ---- Delegasi

type delegationReq struct {
	DelegatorUserID *uuid.UUID `json:"delegatorUserId"`
	DelegateUserID  uuid.UUID  `json:"delegateUserId"`
	ScopeKind       string     `json:"scopeKind"`
	UnitCode        string     `json:"unitCode"`
	StartsAt        time.Time  `json:"startsAt"`
	EndsAt          time.Time  `json:"endsAt"`
	Reason          string     `json:"reason"`
}

// validateDelegation: aturan yang tidak butuh database. now = jam server saat request.
func validateDelegation(r delegationReq, delegator uuid.UUID, now time.Time) map[string]string {
	f := map[string]string{}
	if r.DelegateUserID == uuid.Nil {
		f["delegateUserId"] = "Pilih penerima delegasi."
	} else if r.DelegateUserID == delegator {
		f["delegateUserId"] = "Penerima delegasi harus orang lain."
	}
	if !slices.Contains(delegationScopes, r.ScopeKind) {
		f["scopeKind"] = "Pilih ruang lingkup: semua, lamaran, PTK, atau review histori."
	}
	if n := utf8.RuneCountInString(strings.TrimSpace(r.Reason)); n < 5 || n > 500 {
		f["reason"] = "Alasan 5 sampai 500 karakter, misalnya cuti tahunan."
	}
	switch {
	case r.StartsAt.IsZero():
		f["startsAt"] = "Tanggal mulai wajib diisi."
	case r.StartsAt.Before(now.Add(-delegationBackdate)):
		f["startsAt"] = "Tanggal mulai tidak boleh di masa lalu."
	}
	switch {
	case r.EndsAt.IsZero():
		f["endsAt"] = "Tanggal berakhir wajib diisi."
	case !r.StartsAt.IsZero() && !r.EndsAt.After(r.StartsAt):
		f["endsAt"] = "Tanggal berakhir harus setelah tanggal mulai."
	case !r.StartsAt.IsZero() && r.EndsAt.After(r.StartsAt.Add(MaxDelegationDays*24*time.Hour)):
		f["endsAt"] = "Delegasi paling lama 90 hari."
	}
	return f
}

type delegationDTO struct {
	sqlc.ListDelegationsRow
	Status string `json:"status"` // scheduled | active | expired | revoked
}

func delegationStatus(d sqlc.ListDelegationsRow) string {
	switch {
	case d.RevokedAt != nil:
		return "revoked"
	case d.DbNow.Before(d.StartsAt):
		return "scheduled"
	case !d.DbNow.Before(d.EndsAt):
		return "expired"
	}
	return "active"
}

func (h *Handler) canManageDelegations(p *auth.Principal) bool {
	return p.Scope(auth.PermDelegationsManage).OrgWide
}

// canManageFor: pengelola delegasi untuk delegasi tanpa unit wajib berlingkup organisasi; delegasi berunit cukup
// dengan grant pada unit itu.
func canManageFor(p *auth.Principal, unit *uuid.UUID) bool {
	if unit == nil {
		return p.Scope(auth.PermDelegationsManage).OrgWide
	}
	return p.Can(auth.PermDelegationsManage, auth.Resource{Unit: *unit})
}

// GET /approvals/delegations?all=true
func (h *Handler) ListDelegations(c *gin.Context) {
	p := auth.Current(c)
	all := c.Query("all") == "true"
	if all && !h.canManageDelegations(p) {
		platform.Fail(c, platform.ErrForbidden())
		return
	}
	rows, err := h.Q.ListDelegations(c.Request.Context(), sqlc.ListDelegationsParams{OrgID: h.OrgID, AllRows: all, UserID: p.UserID})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	items := make([]delegationDTO, 0, len(rows))
	for _, r := range rows {
		items = append(items, delegationDTO{r, delegationStatus(r)})
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "canManage": h.canManageDelegations(p)})
}

// POST /approvals/delegations: pemberi mendelegasikan kewenangannya sendiri, atau pengelola delegasi (organisasi)
// mendelegasikan atas nama approver yang berhalangan (bukan kepada dirinya sendiri).
func (h *Handler) CreateDelegation(c *gin.Context) {
	p := auth.Current(c)
	var req delegationReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	delegator := p.UserID
	onBehalfAdmin := req.DelegatorUserID != nil && *req.DelegatorUserID != p.UserID
	if onBehalfAdmin {
		if !p.CanAny(auth.PermDelegationsManage) {
			platform.Fail(c, platform.ErrForbidden())
			return
		}
		delegator = *req.DelegatorUserID
	}
	f := validateDelegation(req, delegator, time.Now())
	if onBehalfAdmin && req.DelegateUserID == p.UserID {
		f["delegateUserId"] = "Pengelola tidak boleh mendelegasikan kewenangan orang lain kepada dirinya sendiri."
	}
	ctx := c.Request.Context()
	var unitID *uuid.UUID
	if code := strings.TrimSpace(req.UnitCode); code != "" {
		units, err := h.Q.ListUnits(ctx, h.OrgID)
		if err != nil {
			platform.Fail(c, err)
			return
		}
		for _, u := range units {
			if u.Code == code {
				id := u.ID
				unitID = &id
			}
		}
		if unitID == nil {
			f["unitCode"] = "Unit tidak dikenal."
		}
	}
	if len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	if onBehalfAdmin && !canManageFor(p, unitID) {
		platform.Fail(c, platform.ErrForbidden())
		return
	}
	var out sqlc.ApprovalDelegation
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		for field, id := range map[string]uuid.UUID{"delegateUserId": req.DelegateUserID, "delegatorUserId": delegator} {
			u, err := q.GetStaffUser(ctx, id)
			if platform.IsNoRows(err) || (err == nil && (u.OrgID != h.OrgID || u.Status != "active")) {
				return platform.ErrValidation(map[string]string{field: "Pengguna harus staf aktif."})
			}
			if err != nil {
				return err
			}
		}
		has, err := q.HasOwnApprovalGrant(ctx, sqlc.HasOwnApprovalGrantParams{UserID: delegator, ScopeKind: req.ScopeKind, UnitID: unitID})
		if err != nil {
			return err
		}
		if !has {
			return platform.ErrValidation(map[string]string{"scopeKind": "Pemberi delegasi tidak memegang kewenangan persetujuan untuk ruang lingkup ini."})
		}
		out, err = q.InsertDelegation(ctx, sqlc.InsertDelegationParams{OrgID: h.OrgID, DelegatorUserID: delegator, DelegateUserID: req.DelegateUserID,
			ScopeKind: req.ScopeKind, UnitID: unitID, StartsAt: req.StartsAt, EndsAt: req.EndsAt, Reason: strings.TrimSpace(req.Reason), CreatedBy: p.UserID})
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "approval.delegation_created",
			TargetType: "approval_delegation", TargetID: out.ID.String(), ScopeUnit: unitID, Reason: out.Reason, RequestID: platform.RequestID(c),
			Detail: map[string]any{"delegator": delegator.String(), "delegate": out.DelegateUserID.String(), "scopeKind": out.ScopeKind,
				"startsAt": out.StartsAt, "endsAt": out.EndsAt, "onBehalfAdmin": onBehalfAdmin}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, out)
}

// GET /approvals/delegate-candidates: staf aktif (id dan nama saja) untuk dipilih sebagai penerima atau, bagi
// pengelola, pemberi delegasi. Hanya untuk yang bisa mendelegasikan.
func (h *Handler) DelegateCandidates(c *gin.Context) {
	p := auth.Current(c)
	if !p.CanAny(auth.PermApprovalsDecide) && !p.CanAny(auth.PermRequisitionsApprove) && !h.canManageDelegations(p) {
		platform.Fail(c, platform.ErrForbidden())
		return
	}
	rows, err := h.Q.ListActiveStaff(c.Request.Context(), h.OrgID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": rows})
}

type revokeReq struct {
	Reason string `json:"reason"`
}

// POST /approvals/delegations/:id/revoke: pemberi, penerima, atau pengelola delegasi. Langsung berlaku pada request
// berikutnya karena grant delegasi dibaca ulang setiap request.
func (h *Handler) RevokeDelegation(c *gin.Context) {
	p := auth.Current(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound("Delegasi tidak ditemukan."))
		return
	}
	var req revokeReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if n := utf8.RuneCountInString(reason); n < 5 || n > 500 {
		platform.Fail(c, platform.ErrValidation(map[string]string{"reason": "Alasan pencabutan 5 sampai 500 karakter."}))
		return
	}
	ctx := c.Request.Context()
	var out sqlc.ApprovalDelegation
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		d, err := q.LockDelegation(ctx, sqlc.LockDelegationParams{ID: id, OrgID: h.OrgID})
		if platform.IsNoRows(err) || (err == nil && d.DelegatorUserID != p.UserID && d.DelegateUserID != p.UserID && d.CreatedBy != p.UserID && !canManageFor(p, d.UnitID)) {
			return platform.ErrNotFound("Delegasi tidak ditemukan.")
		}
		if err != nil {
			return err
		}
		if d.RevokedAt != nil {
			return platform.ErrConflict("already_revoked", "Delegasi sudah dicabut.")
		}
		out, err = q.RevokeDelegation(ctx, sqlc.RevokeDelegationParams{ID: id, RevokedBy: &p.UserID, Reason: reason})
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "approval.delegation_revoked",
			TargetType: "approval_delegation", TargetID: id.String(), ScopeUnit: d.UnitID, Reason: reason, RequestID: platform.RequestID(c),
			Detail: map[string]any{"delegator": d.DelegatorUserID.String(), "delegate": d.DelegateUserID.String()}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// ---- Antrean persetujuan

type queueItem struct {
	Kind       string        `json:"kind"` // application | requisition | requisition_amendment | history_review | objection | offer | nik_correction
	ID         uuid.UUID     `json:"id"`
	Version    int32         `json:"version"`
	Title      string        `json:"title"`
	Subtitle   string        `json:"subtitle"`
	UnitName   string        `json:"unitName"`
	StageName  string        `json:"stageName"`
	EnteredAt  time.Time     `json:"enteredAt"`
	DueAt      *time.Time    `json:"dueAt"` // nil = PTK diajukan sebelum fitur SLA
	SLAHours   *int          `json:"slaHours"`
	Breached   bool          `json:"breached"`
	Capacities []capacityDTO `json:"capacities"`
	// ApplicationID: lamaran terkait untuk kasus Need Review dan keberatan (tautan ke detail).
	ApplicationID *uuid.UUID `json:"applicationId,omitempty"`
	// RequisitionID: PTK induk untuk amandemen headcount (pekerjaan 2-4).
	RequisitionID *uuid.UUID `json:"requisitionId,omitempty"`
	// NikCorrection: rincian koreksi NIK untuk diputus langsung di antrean (pekerjaan 2-10b).
	NikCorrection *nikQueueDetail `json:"nikCorrection,omitempty"`
}

type nikQueueDetail struct {
	OldNIKMasked    string `json:"oldNikMasked"`
	NewNIKMasked    string `json:"newNikMasked"`
	Reason          string `json:"reason"`
	EvidenceNote    string `json:"evidenceNote"`
	RequestedByName string `json:"requestedByName"`
}

// nikQueueItems: koreksi NIK yang menunggu dalam scope identity.correct_approve; pengaju tidak mendapat kapasitas.
func (h *Handler) nikQueueItems(ctx context.Context, p *auth.Principal, s auth.Scope) ([]queueItem, error) {
	out := []queueItem{}
	if s.Empty() {
		return out, nil
	}
	rows, err := h.Q.ListPendingNikCorrections(ctx, sqlc.ListPendingNikCorrectionsParams{OrgID: h.OrgID, OrgWide: s.OrgWide, UnitIds: s.Units, JobIds: s.Jobs})
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if r.RequestedBy == p.UserID || !nikAllowed(p, auth.PermIdentityApprove, r.UnitID, r.JobID) {
			continue
		}
		out = append(out, queueItem{Kind: "nik_correction", ID: r.ID, ApplicationID: r.ApplicationID, Version: r.Version, Title: "Koreksi NIK " + r.CandidateName,
			Subtitle: r.JobTitle, UnitName: r.UnitName, StageName: "Koreksi NIK", EnteredAt: r.CreatedAt, Capacities: []capacityDTO{{Name: p.Name}},
			NikCorrection: &nikQueueDetail{OldNIKMasked: maskOrDash(r.OldLast4), NewNIKMasked: maskOrDash(r.NewLast4), Reason: r.Reason,
				EvidenceNote: r.EvidenceNote, RequestedByName: r.RequestedByName}})
	}
	return out, nil
}

// appQueueItems: lamaran di tahap approval dalam scope; onlyActionable = hanya yang masih bisa diputus principal.
func (h *Handler) appQueueItems(ctx context.Context, p *auth.Principal, s auth.Scope, defaultHours int, onlyActionable, onlyBreached bool) ([]queueItem, error) {
	out := []queueItem{}
	if s.Empty() {
		return out, nil
	}
	rows, err := h.Q.ListPendingApprovalApplications(ctx, sqlc.ListPendingApprovalApplicationsParams{OrgID: h.OrgID, DefaultHours: int32(defaultHours),
		OrgWide: s.OrgWide, UnitIds: s.Units, JobIds: s.Jobs})
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if onlyBreached && !r.Breached {
			continue
		}
		var def workflow.Definition
		if json.Unmarshal(r.WorkflowDefinition, &def) != nil {
			continue
		}
		st, _ := def.Stage(r.StageKey)
		if st.Approval == nil {
			continue
		}
		caps := []capacityDTO{}
		if !slices.Contains(r.Actors, p.UserID) {
			enteredBy := func(u uuid.UUID) bool { return r.EnteredBy != nil && *r.EnteredBy == u }
			if !st.Approval.AllowSelfApproval && enteredBy(p.UserID) {
				// Orang yang memindahkan lamaran ke tahap ini tidak boleh memutus, juga atas nama orang lain.
			} else {
				caps = approvalCapacities(p, auth.PermApprovalsDecide, auth.Resource{Unit: r.UnitID, Job: &r.JobID}, st.Approval.Roles, func(u uuid.UUID) bool {
					return slices.Contains(r.Principals, u) || (!st.Approval.AllowSelfApproval && enteredBy(u))
				})
			}
		}
		if onlyActionable && len(caps) == 0 {
			continue
		}
		due := r.EnteredAt.Add(time.Duration(r.SlaHours) * time.Hour)
		hours := int(r.SlaHours)
		out = append(out, queueItem{Kind: "application", ID: r.ID, Version: r.Version, Title: r.JobTitle, Subtitle: r.CandidateName,
			UnitName: r.UnitName, StageName: r.StageName, EnteredAt: r.EnteredAt, DueAt: &due, SLAHours: &hours, Breached: r.Breached, Capacities: caps})
	}
	return out, nil
}

func (h *Handler) reqQueueItems(ctx context.Context, p *auth.Principal, s auth.Scope, hours int, onlyActionable, onlyBreached bool) ([]queueItem, error) {
	out := []queueItem{}
	if !s.OrgWide && len(s.Units) == 0 {
		return out, nil
	}
	rows, err := h.Q.ListPendingRequisitions(ctx, sqlc.ListPendingRequisitionsParams{OrgID: h.OrgID, OrgWide: s.OrgWide, UnitIds: s.Units})
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if onlyBreached && !r.Breached {
			continue
		}
		caps := []capacityDTO{}
		if onlyActionable {
			full, err := h.Q.GetRequisition(ctx, r.ID)
			if err != nil {
				return nil, err
			}
			if caps, _, err = ptkCaps(ctx, h.Q, p, full, r.RequestedBy, r.ApprovalLevel, nil); err != nil {
				return nil, err
			}
			if len(caps) == 0 {
				continue
			}
		}
		it := queueItem{Kind: "requisition", ID: r.ID, Version: r.Version, Title: r.Number + " " + r.Title, Subtitle: r.RequestedByName,
			UnitName: r.UnitName, StageName: levelStageName(r.ApprovalLevel, r.ApprovalLevels), EnteredAt: r.EnteredAt, Breached: r.Breached,
			Capacities: caps}
		if r.SlaFrom != nil {
			due := r.SlaFrom.Add(time.Duration(hours) * time.Hour)
			it.DueAt, it.SLAHours = &due, &hours
		}
		out = append(out, it)
	}
	return out, nil
}

func mergeScopes(a, b auth.Scope) auth.Scope {
	return auth.Scope{OrgWide: a.OrgWide || b.OrgWide, Units: append(append([]uuid.UUID{}, a.Units...), b.Units...),
		Jobs: append(append([]uuid.UUID{}, a.Jobs...), b.Jobs...)}
}

var reviewStageName = map[string]string{CategoryYellow: "Need Review Kuning", CategoryRed: "Restricted Review Merah"}

// reviewQueueItems: kasus Need Review terbuka dalam scope; kapasitas mengikuti izin per kategori (termasuk delegasi).
func (h *Handler) reviewQueueItems(ctx context.Context, p *auth.Principal, s auth.Scope, onlyActionable, onlyBreached bool) ([]queueItem, error) {
	out := []queueItem{}
	if s.Empty() {
		return out, nil
	}
	yellow, red, err := reviewSLAHours(ctx, h.Q, h.OrgID)
	if err != nil {
		return nil, err
	}
	rows, err := h.Q.ListOpenHistoryReviews(ctx, sqlc.ListOpenHistoryReviewsParams{OrgID: h.OrgID, OrgWide: s.OrgWide, UnitIds: s.Units, JobIds: s.Jobs})
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if onlyBreached && !r.Breached {
			continue
		}
		job, appID := r.JobID, r.ApplicationID
		caps := approvalCapacities(p, reviewPerm(r.Category), auth.Resource{Unit: r.UnitID, Job: &job}, nil, func(uuid.UUID) bool { return false })
		if onlyActionable && len(caps) == 0 {
			continue
		}
		hours := yellow
		if r.Category == CategoryRed {
			hours = red
		}
		due := r.OpenedAt.Add(time.Duration(hours) * time.Hour)
		out = append(out, queueItem{Kind: "history_review", ID: r.ID, ApplicationID: &appID, Version: r.Version, Title: r.JobTitle,
			Subtitle: r.CandidateName, UnitName: r.UnitName, StageName: reviewStageName[r.Category], EnteredAt: r.OpenedAt, DueAt: &due,
			SLAHours: &hours, Breached: r.Breached, Capacities: caps})
	}
	return out, nil
}

// objectionQueueItems: keberatan belum selesai dalam scope objections.handle (tanpa delegasi).
func (h *Handler) objectionQueueItems(ctx context.Context, p *auth.Principal, s auth.Scope, onlyBreached bool) ([]queueItem, error) {
	out := []queueItem{}
	if s.Empty() {
		return out, nil
	}
	hours, err := objectionSLAHours(ctx, h.Q, h.OrgID)
	if err != nil {
		return nil, err
	}
	rows, err := h.Q.ListObjections(ctx, sqlc.ListObjectionsParams{OrgID: h.OrgID, OrgWide: s.OrgWide, UnitIds: s.Units, JobIds: s.Jobs})
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if onlyBreached && !r.Breached {
			continue
		}
		caps := []capacityDTO{}
		job, appID := r.JobID, r.ApplicationID
		if p.Can(auth.PermObjectionsHandle, auth.Resource{Unit: r.UnitID, Job: &job}) {
			caps = append(caps, capacityDTO{Name: p.Name})
		}
		due := r.CreatedAt.Add(time.Duration(hours) * time.Hour)
		hrs := hours
		out = append(out, queueItem{Kind: "objection", ID: r.ID, ApplicationID: &appID, Version: r.Version, Title: r.JobTitle,
			Subtitle: r.CandidateName, UnitName: r.UnitName, StageName: "Keberatan kandidat", EnteredAt: r.CreatedAt, DueAt: &due,
			SLAHours: &hrs, Breached: r.Breached, Capacities: caps})
	}
	return out, nil
}

// GET /approvals/queue: items = yang bisa saya putuskan (termasuk lewat delegasi); escalated = yang lewat SLA dalam
// scope approvals.escalation. Urut dari batas waktu terdekat.
func (h *Handler) ApprovalQueue(c *gin.Context) {
	p := auth.Current(c)
	ctx := c.Request.Context()
	appH, err := slaHours(ctx, h.Q, h.OrgID, SettingSLADefault)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	reqH, err := slaHours(ctx, h.Q, h.OrgID, SettingSLARequisition)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	items, err := h.appQueueItems(ctx, p, p.Scope(auth.PermApprovalsDecide), appH, true, false)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	ptkScope := mergeScopes(p.Scope(auth.PermRequisitionsApprove), p.Scope(auth.PermRequisitionsMgmt))
	reqs, err := h.reqQueueItems(ctx, p, ptkScope, reqH, true, false)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	ams, err := h.amendmentQueueItems(ctx, p, ptkScope, reqH, true, false)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	items = append(append(items, reqs...), ams...)
	reviews, err := h.reviewQueueItems(ctx, p, mergeScopes(p.Scope(auth.PermHistoryReview), p.Scope(auth.PermHistoryRestricted)), true, false)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	objs, err := h.objectionQueueItems(ctx, p, p.Scope(auth.PermObjectionsHandle), false)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	items = append(append(items, reviews...), objs...)
	offers, err := h.offerQueueItems(ctx, p, p.Scope(auth.PermOffersApprove), appH, true, false)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	items = append(items, offers...)
	niks, err := h.nikQueueItems(ctx, p, p.Scope(auth.PermIdentityApprove))
	if err != nil {
		platform.Fail(c, err)
		return
	}
	items = append(items, niks...)
	escalated := []queueItem{}
	canEscalation := p.CanAny(auth.PermApprovalsEscalation)
	if canEscalation {
		es := p.Scope(auth.PermApprovalsEscalation)
		a, err := h.appQueueItems(ctx, p, es, appH, false, true)
		if err != nil {
			platform.Fail(c, err)
			return
		}
		r, err := h.reqQueueItems(ctx, p, es, reqH, false, true)
		if err != nil {
			platform.Fail(c, err)
			return
		}
		am, err := h.amendmentQueueItems(ctx, p, es, reqH, false, true)
		if err != nil {
			platform.Fail(c, err)
			return
		}
		r = append(r, am...)
		rv, err := h.reviewQueueItems(ctx, p, es, false, true)
		if err != nil {
			platform.Fail(c, err)
			return
		}
		ob, err := h.objectionQueueItems(ctx, p, es, true)
		if err != nil {
			platform.Fail(c, err)
			return
		}
		of, err := h.offerQueueItems(ctx, p, es, appH, false, true)
		if err != nil {
			platform.Fail(c, err)
			return
		}
		escalated = append(append(append(append(a, r...), rv...), ob...), of...)
	}
	byDue := func(a, b queueItem) int {
		da, db := a.EnteredAt, b.EnteredAt
		if a.DueAt != nil {
			da = *a.DueAt
		}
		if b.DueAt != nil {
			db = *b.DueAt
		}
		return da.Compare(db)
	}
	slices.SortStableFunc(items, byDue)
	slices.SortStableFunc(escalated, byDue)
	c.JSON(http.StatusOK, gin.H{"items": items, "escalated": escalated, "canEscalation": canEscalation, "now": time.Now().UTC()})
}

// ---- SLA: deteksi lewat batas waktu, pengingat, eskalasi (worker)

type slaNotice struct {
	reminders, escalations []sqlc.ListUsersWithPermissionRow
}

// enqueueSLANotices: satu event outbox per penerima per jenis, supaya dedup pengiriman per event + alamat tetap
// berlaku. Isi email tanpa nama/NIK kandidat.
func enqueueSLANotices(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID, aggType, aggID string, n slaNotice, vars map[string]string) error {
	send := func(topic string, users []sqlc.ListUsersWithPermissionRow) error {
		seen := map[uuid.UUID]bool{}
		for _, u := range users {
			if seen[u.ID] {
				continue
			}
			seen[u.ID] = true
			if _, err := platform.Enqueue(ctx, q, orgID, topic, aggType, aggID, notify.StaffEmailPayload{UserID: u.ID, Vars: vars, Path: approvalQueuePath}); err != nil {
				return err
			}
		}
		return nil
	}
	if err := send(notify.TopicApprovalSLAReminder, n.reminders); err != nil {
		return err
	}
	return send(notify.TopicApprovalSLAEscalated, n.escalations)
}

func withDelegates(ctx context.Context, q *sqlc.Queries, approvers []sqlc.ListUsersWithPermissionRow, kind string, unit uuid.UUID) ([]sqlc.ListUsersWithPermissionRow, error) {
	if len(approvers) == 0 {
		return approvers, nil
	}
	ids := make([]uuid.UUID, 0, len(approvers))
	for _, a := range approvers {
		ids = append(ids, a.ID)
	}
	ds, err := q.ListActiveDelegates(ctx, sqlc.ListActiveDelegatesParams{Delegators: ids, ScopeKind: kind, UnitID: &unit})
	if err != nil {
		return nil, err
	}
	for _, d := range ds {
		approvers = append(approvers, sqlc.ListUsersWithPermissionRow(d))
	}
	return approvers, nil
}

func usersWith(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID, perm string, roles []string, unit uuid.UUID, job *uuid.UUID) ([]sqlc.ListUsersWithPermissionRow, error) {
	return q.ListUsersWithPermission(ctx, sqlc.ListUsersWithPermissionParams{Perm: perm, OrgID: orgID, Roles: roles, JobID: job, UnitID: &unit})
}

// SweepApprovalSLA mencatat setiap persetujuan yang lewat SLA tepat sekali per entri tahap, lalu mengantrekan
// pengingat (approver yang belum memutus + delegate aktifnya) dan eskalasi (pemegang approvals.escalation di scope).
// asOf disuntikkan agar test tidak perlu mengubah tabel append-only. Tidak pernah mengubah lamaran atau PTK.
func SweepApprovalSLA(ctx context.Context, pool *pgxpool.Pool, orgID uuid.UUID, asOf time.Time) (int, error) {
	q := sqlc.New(pool)
	appH, err := slaHours(ctx, q, orgID, SettingSLADefault)
	if err != nil {
		return 0, err
	}
	reqH, err := slaHours(ctx, q, orgID, SettingSLARequisition)
	if err != nil {
		return 0, err
	}
	org, err := q.GetOrganization(ctx, orgID)
	if err != nil {
		return 0, err
	}
	n := 0
	apps, err := q.DueApplicationApprovals(ctx, sqlc.DueApplicationApprovalsParams{OrgID: orgID, DefaultHours: int32(appH), AsOf: asOf, Lim: 100})
	if err != nil {
		return n, err
	}
	for _, d := range apps {
		err := platform.WithTx(ctx, pool, func(tx pgx.Tx) error {
			done, err := breachApplication(ctx, sqlc.New(tx), orgID, org.Timezone, d)
			if done {
				n++
			}
			return err
		})
		if err != nil {
			slog.Error("pencatatan lewat SLA lamaran gagal", "application_id", d.ID.String(), "err", err.Error())
		}
	}
	if err := sweepReviewsAndObjections(ctx, pool, q, orgID, org.Timezone, asOf, &n); err != nil {
		return n, err
	}
	reqs, err := q.DueRequisitions(ctx, sqlc.DueRequisitionsParams{OrgID: orgID, SlaHours: int32(reqH), AsOf: asOf, Lim: 100})
	if err != nil {
		return n, err
	}
	for _, d := range reqs {
		err := platform.WithTx(ctx, pool, func(tx pgx.Tx) error {
			done, err := breachRequisition(ctx, sqlc.New(tx), orgID, org.Timezone, reqH, d)
			if done {
				n++
			}
			return err
		})
		if err != nil {
			slog.Error("pencatatan lewat SLA PTK gagal", "requisition_id", d.ID.String(), "err", err.Error())
		}
	}
	ams, err := q.DueAmendments(ctx, sqlc.DueAmendmentsParams{OrgID: orgID, SlaHours: int32(reqH), AsOf: asOf, Lim: 100})
	if err != nil {
		return n, err
	}
	for _, d := range ams {
		err := platform.WithTx(ctx, pool, func(tx pgx.Tx) error {
			done, err := breachAmendment(ctx, sqlc.New(tx), orgID, org.Timezone, reqH, d)
			if done {
				n++
			}
			return err
		})
		if err != nil {
			slog.Error("pencatatan lewat SLA amandemen PTK gagal", "amendment_id", d.ID.String(), "err", err.Error())
		}
	}
	return n, nil
}

func breachApplication(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID, tz string, d sqlc.DueApplicationApprovalsRow) (bool, error) {
	// Lock yang sama dengan engine: keputusan yang sedang berjalan selesai dulu, lalu kondisi diperiksa ulang.
	app, err := q.LockApplication(ctx, d.ID)
	if err != nil {
		return false, err
	}
	seq, err := q.LastStageEntrySeq(ctx, sqlc.LastStageEntrySeqParams{ApplicationID: d.ID, ToStage: d.StageKey})
	if err != nil {
		return false, err
	}
	if app.Status != "active" || app.StageKey != d.StageKey || seq != d.EntryRef {
		return false, nil
	}
	def, err := workflow.LoadVersion(ctx, q, app.WorkflowVersionID)
	if err != nil {
		return false, err
	}
	st, _ := def.Stage(app.StageKey)
	if st.Approval == nil {
		return false, nil
	}
	due := d.EnteredAt.Add(time.Duration(d.SlaHours) * time.Hour)
	id, err := q.InsertSLABreach(ctx, sqlc.InsertSLABreachParams{OrgID: orgID, SubjectType: "application", SubjectID: d.ID, EntryRef: d.EntryRef,
		UnitID: d.UnitID, DueAt: due, SlaHours: d.SlaHours})
	if platform.IsNoRows(err) || (err == nil && id == 0) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	decided, err := q.ListApprovals(ctx, d.ID)
	if err != nil {
		return false, err
	}
	done := func(u uuid.UUID) bool {
		return slices.ContainsFunc(decided, func(a sqlc.ListApprovalsRow) bool {
			return a.StageKey == d.StageKey && a.StageEntrySeq == d.EntryRef && a.InvalidatedAt == nil &&
				(a.ApproverUserID == u || (a.OnBehalfOfUserID != nil && *a.OnBehalfOfUserID == u))
		})
	}
	approvers, err := usersWith(ctx, q, orgID, auth.PermApprovalsDecide, st.Approval.Roles, d.UnitID, &d.JobID)
	if err != nil {
		return false, err
	}
	approvers = slices.DeleteFunc(approvers, func(u sqlc.ListUsersWithPermissionRow) bool { return done(u.ID) })
	approvers, err = withDelegates(ctx, q, approvers, "application", d.UnitID)
	if err != nil {
		return false, err
	}
	esc, err := usersWith(ctx, q, orgID, auth.PermApprovalsEscalation, nil, d.UnitID, &d.JobID)
	if err != nil {
		return false, err
	}
	job, err := q.GetJob(ctx, d.JobID)
	if err != nil {
		return false, err
	}
	vars := map[string]string{"judul": "lamaran " + job.Title, "tahap": st.Name, "waktu": whenLabel(due, tz)}
	if err := enqueueSLANotices(ctx, q, orgID, "application", d.ID.String(), slaNotice{approvers, esc}, vars); err != nil {
		return false, err
	}
	if len(esc) == 0 {
		slog.Warn("lewat SLA tanpa penerima eskalasi", "application_id", d.ID.String())
	}
	return true, platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: orgID, ActorKind: "system", Action: "approval.sla_breached",
		TargetType: "application", TargetID: d.ID.String(), ScopeUnit: &d.UnitID,
		Detail: map[string]any{"stage": d.StageKey, "entryRef": d.EntryRef, "dueAt": due, "slaHours": d.SlaHours,
			"reminders": len(approvers), "escalations": len(esc)}})
}

// sweepReviewsAndObjections: lewat SLA untuk kasus Need Review (Kuning/Merah) dan keberatan kandidat (pekerjaan 2-2).
// Sama dengan persetujuan: dicatat sekali, pengingat ke pemutus (dan delegate untuk review), eskalasi, tanpa efek ke lamaran.
func sweepReviewsAndObjections(ctx context.Context, pool *pgxpool.Pool, q *sqlc.Queries, orgID uuid.UUID, tz string, asOf time.Time, n *int) error {
	yellow, red, err := reviewSLAHours(ctx, q, orgID)
	if err != nil {
		return err
	}
	revs, err := q.DueHistoryReviews(ctx, sqlc.DueHistoryReviewsParams{OrgID: orgID, KuningHours: int32(yellow), MerahHours: int32(red), AsOf: asOf, Lim: 100})
	if err != nil {
		return err
	}
	for _, d := range revs {
		hours := yellow
		if d.Category == CategoryRed {
			hours = red
		}
		err := platform.WithTx(ctx, pool, func(tx pgx.Tx) error {
			done, err := breachHistoryReview(ctx, sqlc.New(tx), orgID, tz, hours, d)
			if done {
				*n++
			}
			return err
		})
		if err != nil {
			slog.Error("pencatatan lewat SLA review histori gagal", "review_id", d.ID.String(), "err", err.Error())
		}
	}
	objH, err := objectionSLAHours(ctx, q, orgID)
	if err != nil {
		return err
	}
	objs, err := q.DueObjections(ctx, sqlc.DueObjectionsParams{OrgID: orgID, SlaHours: int32(objH), AsOf: asOf, Lim: 100})
	if err != nil {
		return err
	}
	for _, d := range objs {
		err := platform.WithTx(ctx, pool, func(tx pgx.Tx) error {
			done, err := breachObjection(ctx, sqlc.New(tx), orgID, tz, objH, d)
			if done {
				*n++
			}
			return err
		})
		if err != nil {
			slog.Error("pencatatan lewat SLA keberatan gagal", "objection_id", d.ID.String(), "err", err.Error())
		}
	}
	return nil
}

func breachHistoryReview(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID, tz string, hours int, d sqlc.DueHistoryReviewsRow) (bool, error) {
	if _, err := q.LockApplication(ctx, d.ApplicationID); err != nil {
		return false, err
	}
	rv, err := q.LockHistoryReview(ctx, sqlc.LockHistoryReviewParams{ID: d.ID, OrgID: orgID})
	if err != nil {
		return false, err
	}
	if rv.Status != "open" {
		return false, nil
	}
	due := d.OpenedAt.Add(time.Duration(hours) * time.Hour)
	id, err := q.InsertSLABreach(ctx, sqlc.InsertSLABreachParams{OrgID: orgID, SubjectType: "history_review", SubjectID: d.ID, EntryRef: 0,
		UnitID: d.UnitID, DueAt: due, SlaHours: int32(hours)})
	if platform.IsNoRows(err) || (err == nil && id == 0) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	reviewers, err := usersWith(ctx, q, orgID, reviewPerm(d.Category), nil, d.UnitID, &d.JobID)
	if err != nil {
		return false, err
	}
	reviewers, err = withDelegates(ctx, q, reviewers, "history_review", d.UnitID)
	if err != nil {
		return false, err
	}
	esc, err := usersWith(ctx, q, orgID, auth.PermApprovalsEscalation, nil, d.UnitID, &d.JobID)
	if err != nil {
		return false, err
	}
	vars := map[string]string{"judul": "lamaran " + d.JobTitle, "tahap": reviewStageName[d.Category], "waktu": whenLabel(due, tz)}
	if err := enqueueSLANotices(ctx, q, orgID, "history_review", d.ID.String(), slaNotice{reviewers, esc}, vars); err != nil {
		return false, err
	}
	return true, platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: orgID, ActorKind: "system", Action: "approval.sla_breached",
		TargetType: "application", TargetID: d.ApplicationID.String(), ScopeUnit: &d.UnitID,
		Detail: map[string]any{"subjectType": "history_review", "reviewId": d.ID.String(), "category": d.Category, "dueAt": due,
			"slaHours": hours, "reminders": len(reviewers), "escalations": len(esc)}})
}

func breachObjection(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID, tz string, hours int, d sqlc.DueObjectionsRow) (bool, error) {
	if _, err := q.LockApplication(ctx, d.ApplicationID); err != nil {
		return false, err
	}
	o, err := q.LockObjection(ctx, sqlc.LockObjectionParams{ID: d.ID, OrgID: orgID})
	if err != nil {
		return false, err
	}
	if o.Status == "resolved" {
		return false, nil
	}
	due := d.CreatedAt.Add(time.Duration(hours) * time.Hour)
	id, err := q.InsertSLABreach(ctx, sqlc.InsertSLABreachParams{OrgID: orgID, SubjectType: "objection", SubjectID: d.ID, EntryRef: 0,
		UnitID: d.UnitID, DueAt: due, SlaHours: int32(hours)})
	if platform.IsNoRows(err) || (err == nil && id == 0) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	handlers, err := usersWith(ctx, q, orgID, auth.PermObjectionsHandle, nil, d.UnitID, &d.JobID)
	if err != nil {
		return false, err
	}
	esc, err := usersWith(ctx, q, orgID, auth.PermApprovalsEscalation, nil, d.UnitID, &d.JobID)
	if err != nil {
		return false, err
	}
	vars := map[string]string{"judul": "keberatan atas lamaran " + d.JobTitle, "tahap": "Keberatan kandidat", "waktu": whenLabel(due, tz)}
	if err := enqueueSLANotices(ctx, q, orgID, "objection", d.ID.String(), slaNotice{handlers, esc}, vars); err != nil {
		return false, err
	}
	return true, platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: orgID, ActorKind: "system", Action: "approval.sla_breached",
		TargetType: "application", TargetID: d.ApplicationID.String(), ScopeUnit: &d.UnitID,
		Detail: map[string]any{"subjectType": "objection", "objectionId": d.ID.String(), "dueAt": due, "slaHours": hours,
			"reminders": len(handlers), "escalations": len(esc)}})
}
