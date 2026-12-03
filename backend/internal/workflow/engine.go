package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"

	"ats/db/sqlc"
	"ats/internal/platform"

	"github.com/google/uuid"
)

const TopicTransitioned = "application.transitioned"

type Actor struct {
	UserID *uuid.UUID
	Kind   string // staff | candidate | system
	Roles  []string
	// OnBehalfOf: keputusan approval diberikan atas nama pemberi delegasi; Roles adalah peran milik orang itu.
	OnBehalfOf *uuid.UUID
}

// Command adalah satu perintah atau event untuk satu lamaran. ExecutionID unik membuat event duplikat menjadi no-op.
type Command struct {
	ExecutionID     uuid.UUID
	ApplicationID   uuid.UUID
	Kind            string // manual | reject | event | approval | withdraw
	ToStage         string
	ExpectedVersion *int32
	Event           string
	AssessmentKey   string
	Facts           Facts
	Decision        string // approve | reject
	Actor           Actor
	Reason          string
	RequestID       string
	// BypassHold: hanya keputusan peninjau Need Review yang boleh menolak lamaran yang sedang ditahan (pekerjaan 2-2).
	BypassHold bool
	// Source: penanda asal transisi di rule_ref (mis. "history_review"), dipakai syarat buka kembali.
	Source string
	// LoadFacts (opsional): memuat fakta lamaran (profil saat melamar, lowongan, histori) sesudah lamaran dikunci, untuk
	// perintah manual, event, dan approval. Fakta di Facts (hasil ujian) tidak ditimpa. Diisi caller agar paket workflow
	// tidak bergantung pada modul rekrutmen.
	LoadFacts FactLoader
}

// FactLoader memuat fakta rule untuk satu lamaran di transaksi engine.
type FactLoader func(ctx context.Context, q *sqlc.Queries, applicationID uuid.UUID) (Facts, error)

// UnmetCond: satu syarat yang belum terpenuhi, untuk pesan galat dan simulasi. Tidak memuat nilai fakta kandidat.
type UnmetCond struct {
	Field string `json:"field"`
	Label string `json:"label"`
	Op    string `json:"op"`
	Value any    `json:"value"`
}

func DescribeUnmet(rs []Rule) []UnmetCond {
	out := make([]UnmetCond, 0, len(rs))
	for _, r := range rs {
		out = append(out, UnmetCond{Field: r.Field, Label: Fields[r.Field].Label, Op: r.Op, Value: r.Value})
	}
	return out
}

type Result struct {
	Duplicate bool   `json:"duplicate"`
	Changed   bool   `json:"changed"`
	FromStage string `json:"fromStage"`
	ToStage   string `json:"toStage"`
	Status    string `json:"status"`
	Version   int32  `json:"version"`
	Note      string `json:"note"`
}

func conflict(code, msg string) error { return platform.ErrConflict(code, msg) }

func LoadVersion(ctx context.Context, q *sqlc.Queries, id uuid.UUID) (Definition, error) {
	v, err := q.GetWorkflowVersion(ctx, id)
	if err != nil {
		return Definition{}, err
	}
	var d Definition
	if err := json.Unmarshal(v.Definition, &d); err != nil {
		return Definition{}, fmt.Errorf("definisi workflow versi %s rusak: %w", id, err)
	}
	return d, nil
}

// Execute dijalankan di dalam transaksi caller: lock lamaran, periksa state asal + versi, evaluasi guard,
// tulis approval/transisi/history/outbox secara atomik.
func Execute(ctx context.Context, q *sqlc.Queries, cmd Command) (Result, error) {
	if prev, err := q.GetTransitionByExecution(ctx, cmd.ExecutionID); err == nil {
		return Result{Duplicate: true, FromStage: deref(prev.FromStage), ToStage: prev.ToStage, Status: prev.ToStatus, Note: "eksekusi sudah diproses"}, nil
	} else if !platform.IsNoRows(err) {
		return Result{}, err
	}
	app, err := q.LockApplication(ctx, cmd.ApplicationID)
	if platform.IsNoRows(err) {
		return Result{}, platform.ErrNotFound("Lamaran tidak ditemukan.")
	}
	if err != nil {
		return Result{}, err
	}
	res := Result{FromStage: app.StageKey, ToStage: app.StageKey, Status: app.Status, Version: app.Version}
	if cmd.ExpectedVersion != nil && *cmd.ExpectedVersion != app.Version {
		e := platform.ErrConflict("stale_version", "Lamaran sudah diubah orang lain. Muat ulang untuk melihat data terbaru.")
		e.Details = map[string]any{"currentVersion": app.Version, "stage": app.StageKey, "status": app.Status}
		return res, e
	}
	if cmd.Kind == "reopen" {
		return reopen(ctx, q, cmd, app, res)
	}
	if app.Status != "active" {
		if cmd.Kind == "event" || cmd.Kind == "approval" {
			res.Note = "lamaran tidak aktif; event diabaikan"
			if cmd.Kind == "approval" {
				return res, conflict("application_inactive", "Lamaran sudah tidak aktif sehingga persetujuan tidak berlaku.")
			}
			return res, nil
		}
		return res, conflict("application_inactive", "Lamaran sudah tidak aktif.")
	}
	// Lamaran ditahan Need Review: pindah tahap dan tolak manual diblokir sampai peninjau memutus. Event sistem tidak
	// diblokir karena lamaran yang ditahan tidak dapat mencapai tahap ujian (ditahan sejak melamar).
	if (cmd.Kind == "manual" || cmd.Kind == "reject") && !cmd.BypassHold {
		held, err := q.ApplicationOnHold(ctx, app.ID)
		if err != nil {
			return res, err
		}
		if held {
			return res, conflict("history_review_pending", "Lamaran sedang ditahan untuk Need Review. Putuskan review histori lebih dulu.")
		}
	}
	def, err := LoadVersion(ctx, q, app.WorkflowVersionID)
	if err != nil {
		return res, err
	}
	cur, _ := def.Stage(app.StageKey)
	if cmd.LoadFacts != nil && (cmd.Kind == "manual" || cmd.Kind == "event" || cmd.Kind == "approval") {
		base, err := cmd.LoadFacts(ctx, q, app.ID)
		if err != nil {
			return res, err
		}
		if base == nil {
			base = Facts{}
		}
		for k, v := range cmd.Facts {
			base[k] = v
		}
		cmd.Facts = base
	}

	var (
		target  Stage
		edge    *Edge
		ruleRef map[string]any
		trigger = cmd.Kind
		status  = app.Status
	)
	switch cmd.Kind {
	case "withdraw":
		target = cur
		status = "withdrawn"
		if err := q.InvalidateApprovals(ctx, app.ID); err != nil {
			return res, err
		}
	case "reject":
		rs, ok := def.RejectStage()
		if !ok {
			return res, conflict("transition_not_allowed", "Workflow tidak memiliki tahap penolakan.")
		}
		target = rs
	case "manual":
		for _, e := range def.OutEdges(app.StageKey, "manual") {
			if e.To == cmd.ToStage {
				e := e
				edge = &e
				break
			}
		}
		if edge == nil {
			return res, conflict("transition_not_allowed", "Perpindahan ke tahap tersebut tidak tersedia dari tahap saat ini.")
		}
		if edge.When != nil && !Eval(*edge.When, cmd.Facts) {
			e := platform.ErrConflict("guard_failed", "Syarat perpindahan tahap belum terpenuhi.")
			e.Details = map[string]any{"unmet": DescribeUnmet(Unmet(*edge.When, cmd.Facts))}
			return res, e
		}
		target, _ = def.Stage(edge.To)
		// Gerbang MCU (pekerjaan 2-5): keluar dari tahap MCU selain ke penolakan butuh hasil fit/fit_restricted yang
		// masih berlaku. Hasil unfit tidak menolak otomatis; penolakan tetap keputusan manusia (kind reject).
		if cur.Type == "mcu" && !(target.Type == "terminal" && target.Outcome == "rejected") {
			ok, err := q.McuGateSatisfied(ctx, app.ID)
			if err != nil {
				return res, err
			}
			if !ok {
				return res, conflict("mcu_required", "Lamaran belum memiliki hasil MCU fit atau fit dengan pembatasan yang masih berlaku.")
			}
		}
		// Gerbang offering (pekerjaan 2-6): keluar dari tahap offering selain ke penolakan butuh offer bertanda tangan,
		// data karyawan lengkap, dan semua tugas onboarding wajib selesai. Kandidat menolak offer tidak menolak otomatis.
		if cur.Type == "offering" && !(target.Type == "terminal" && target.Outcome == "rejected") {
			ok, err := q.OfferGateSatisfied(ctx, app.ID)
			if err != nil {
				return res, err
			}
			if !ok {
				return res, conflict("offer_required", "Offer belum ditandatangani, data karyawan belum lengkap, atau tugas onboarding wajib belum selesai.")
			}
		}
	case "event":
		// Hasil ujian hanya memicu transisi pada lamaran yang sedang di tahap ujian dengan kunci paket yang sama.
		if cur.Type != "assessment" || cur.AssessmentKey != cmd.AssessmentKey {
			res.Note = "lamaran tidak berada pada tahap ujian yang sesuai; event diabaikan"
			return res, nil
		}
		var why string
		edge, why = Decide(&def, app.StageKey, "event", cmd.Event, cmd.Facts)
		if edge == nil {
			res.Note = why
			return res, nil
		}
		target, _ = def.Stage(edge.To)
		ruleRef = map[string]any{"edgeId": edge.ID, "matchedBy": why, "rule": edge.When}
	case "approval":
		if cur.Type != "approval" || cur.Approval == nil {
			return res, conflict("not_in_approval", "Lamaran tidak sedang menunggu persetujuan.")
		}
		if cmd.Decision != "approve" && cmd.Decision != "reject" {
			return res, platform.ErrValidation(map[string]string{"decision": "Pilih setujui atau tolak."})
		}
		if cmd.Actor.UserID == nil || !slices.ContainsFunc(cmd.Actor.Roles, func(r string) bool { return slices.Contains(cur.Approval.Roles, r) }) {
			return res, &platform.APIError{Status: http.StatusForbidden, Code: "approval_not_permitted", Message: "Peran Anda tidak termasuk penyetuju tahap ini."}
		}
		seq, err := q.LastStageEntrySeq(ctx, sqlc.LastStageEntrySeqParams{ApplicationID: app.ID, ToStage: app.StageKey})
		if err != nil {
			return res, err
		}
		if !cur.Approval.AllowSelfApproval {
			entry, err := q.ListTransitions(ctx, app.ID)
			if err != nil {
				return res, err
			}
			for _, t := range entry {
				if t.ID != seq || t.ActorUserID == nil {
					continue
				}
				if *t.ActorUserID == *cmd.Actor.UserID {
					return res, conflict("self_approval", "Anda memindahkan lamaran ke tahap ini sehingga tidak dapat menyetujuinya sendiri.")
				}
				if cmd.Actor.OnBehalfOf != nil && *t.ActorUserID == *cmd.Actor.OnBehalfOf {
					return res, conflict("self_approval", "Orang yang Anda wakili memindahkan lamaran ke tahap ini sehingga keputusan atas namanya tidak diizinkan.")
				}
			}
		}
		id, err := q.InsertApproval(ctx, sqlc.InsertApprovalParams{OrgID: app.OrgID, ApplicationID: app.ID, StageKey: app.StageKey,
			StageEntrySeq: seq, ApproverUserID: *cmd.Actor.UserID, Decision: cmd.Decision, Comment: cmd.Reason, OnBehalfOfUserID: cmd.Actor.OnBehalfOf})
		if platform.IsNoRows(err) || id == uuid.Nil {
			return res, conflict("already_decided", "Anda, atau orang yang Anda wakili, sudah memberikan keputusan pada tahap ini.")
		}
		if err != nil {
			return res, err
		}
		counts, err := q.CountApprovals(ctx, sqlc.CountApprovalsParams{ApplicationID: app.ID, StageKey: app.StageKey, StageEntrySeq: seq})
		if err != nil {
			return res, err
		}
		outcome := ""
		if counts.Rejects > 0 {
			outcome = "rejected"
		} else if int(counts.Approves) >= cur.Approval.Quorum {
			outcome = "approved"
		}
		if outcome == "" {
			res.Note = fmt.Sprintf("persetujuan tercatat (%d/%d)", counts.Approves, cur.Approval.Quorum)
			if cmd.Actor.OnBehalfOf != nil {
				res.Note += " atas nama pemberi delegasi"
			}
			res.Changed = false
			return res, nil
		}
		facts := Facts{}
		for k, v := range cmd.Facts {
			facts[k] = v
		}
		facts["approval.outcome"] = outcome
		var why string
		edge, why = Decide(&def, app.StageKey, "approval", "", facts)
		if edge == nil {
			return res, conflict("guard_failed", "Tidak ada transisi untuk hasil persetujuan: "+why)
		}
		target, _ = def.Stage(edge.To)
		cmd.Facts = facts
		ruleRef = map[string]any{"edgeId": edge.ID, "matchedBy": why, "quorum": cur.Approval.Quorum, "approves": counts.Approves, "rejects": counts.Rejects}
		if cmd.Actor.OnBehalfOf != nil {
			ruleRef["onBehalfOf"] = cmd.Actor.OnBehalfOf.String()
		}
	default:
		return res, platform.ErrBadRequest("Jenis perintah tidak dikenal.")
	}

	if target.Type == "terminal" {
		status = target.Outcome
	}
	if edge != nil && ruleRef == nil {
		ruleRef = map[string]any{"edgeId": edge.ID}
	}
	if cmd.Source != "" {
		if ruleRef == nil {
			ruleRef = map[string]any{}
		}
		ruleRef["source"] = cmd.Source
	}
	updated, err := q.UpdateApplicationState(ctx, sqlc.UpdateApplicationStateParams{ID: app.ID, StageKey: target.Key, Status: status})
	if err != nil {
		return res, err
	}
	var rr []byte
	if ruleRef != nil {
		ruleRef["workflowVersionId"] = app.WorkflowVersionID
		rr, _ = json.Marshal(ruleRef)
	}
	var used *Rule
	if edge != nil {
		used = edge.When
	}
	summary, _ := json.Marshal(summarize(cmd.Facts, used))
	fromStatus := app.Status
	if _, err := q.InsertTransition(ctx, sqlc.InsertTransitionParams{
		OrgID: app.OrgID, ApplicationID: app.ID, ExecutionID: cmd.ExecutionID, WorkflowVersionID: app.WorkflowVersionID,
		FromStage: &app.StageKey, ToStage: target.Key, FromStatus: &fromStatus, ToStatus: status, Trigger: trigger,
		ActorUserID: cmd.Actor.UserID, ActorKind: cmd.Actor.Kind, Reason: cmd.Reason, RuleRef: rr, InputSummary: summary,
		RequestID: strOrNil(cmd.RequestID),
	}); err != nil {
		return res, err
	}
	if _, err := platform.Enqueue(ctx, q, app.OrgID, TopicTransitioned, "application", app.ID.String(), map[string]any{
		"applicationId": app.ID, "executionId": cmd.ExecutionID, "from": app.StageKey, "to": target.Key,
		"fromStatus": fromStatus, "status": status, "candidateId": app.CandidateUserID,
	}); err != nil {
		return res, err
	}
	return Result{Changed: true, FromStage: app.StageKey, ToStage: target.Key, Status: status, Version: updated.Version}, nil
}

// summarize menyimpan ringkasan input tanpa PII: nilai hanya untuk field allowlist yang bukan data pribadi; field pribadi
// yang dipakai rule edge tercatat namanya saja (transition_history tidak dapat dianonimkan).
func summarize(f Facts, used *Rule) map[string]any {
	out := map[string]any{}
	for k, v := range f {
		if s, ok := Fields[k]; ok && !s.Personal {
			out[k] = v
		}
	}
	var personal []string
	for _, k := range RuleFields(used) {
		if Fields[k].Personal {
			personal = append(personal, k)
		}
	}
	if len(personal) > 0 {
		out["personalFieldsEvaluated"] = personal
	}
	return out
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func strOrNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// reopen mengaktifkan kembali lamaran yang ditolak ke tahap cmd.ToStage (tahap tempat ia ditolak), hanya lewat keberatan
// yang dikabulkan (pekerjaan 2-2, BRD 4.5/UAT-19). Kelayakan bisnis (sumber penolakan, batas 30 hari, lowongan terbit)
// diperiksa pemanggil; engine menjaga invarian status dan tahap. Riwayat tercatat sebagai transisi 'reopen'.
func reopen(ctx context.Context, q *sqlc.Queries, cmd Command, app sqlc.JobApplication, res Result) (Result, error) {
	if app.Status != "rejected" {
		return res, conflict("not_rejected", "Hanya lamaran yang ditolak yang dapat dibuka kembali.")
	}
	def, err := LoadVersion(ctx, q, app.WorkflowVersionID)
	if err != nil {
		return res, err
	}
	target, ok := def.Stage(cmd.ToStage)
	if !ok || target.Type == "terminal" {
		return res, conflict("reopen_stage_invalid", "Tahap tujuan buka kembali tidak valid.")
	}
	updated, err := q.UpdateApplicationState(ctx, sqlc.UpdateApplicationStateParams{ID: app.ID, StageKey: target.Key, Status: "active"})
	if err != nil {
		return res, err
	}
	src := cmd.Source
	if src == "" {
		src = "reopen"
	}
	rr, _ := json.Marshal(map[string]any{"source": src, "workflowVersionId": app.WorkflowVersionID})
	fromStatus := app.Status
	if _, err := q.InsertTransition(ctx, sqlc.InsertTransitionParams{
		OrgID: app.OrgID, ApplicationID: app.ID, ExecutionID: cmd.ExecutionID, WorkflowVersionID: app.WorkflowVersionID,
		FromStage: &app.StageKey, ToStage: target.Key, FromStatus: &fromStatus, ToStatus: "active", Trigger: "reopen",
		ActorUserID: cmd.Actor.UserID, ActorKind: cmd.Actor.Kind, Reason: cmd.Reason, RuleRef: rr, InputSummary: []byte("{}"),
		RequestID: strOrNil(cmd.RequestID),
	}); err != nil {
		return res, err
	}
	if _, err := platform.Enqueue(ctx, q, app.OrgID, TopicTransitioned, "application", app.ID.String(), map[string]any{
		"applicationId": app.ID, "executionId": cmd.ExecutionID, "from": app.StageKey, "to": target.Key,
		"fromStatus": fromStatus, "status": "active", "candidateId": app.CandidateUserID,
	}); err != nil {
		return res, err
	}
	return Result{Changed: true, FromStage: app.StageKey, ToStage: target.Key, Status: "active", Version: updated.Version}, nil
}
