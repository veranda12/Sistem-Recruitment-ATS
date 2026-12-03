package recruitment

import (
	"net/http"
	"slices"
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

// Talent pool untuk staf (pekerjaan 2-10 bagian d, BRD 7.5, UAT-23). Kandidat yang opt-in menyetujui dihubungi
// "tim rekrutmen organisasi ini", jadi daftar dapat dilihat pemegang talentpool.use dengan scope apa pun. Undangan
// hanya ke lowongan tayang dalam scope pengundang. Data dibatasi: tanpa NIK, email, telepon, alamat, isi CV.

var likeEscaper = strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`)

type talentPoolMember struct {
	UserID          uuid.UUID          `json:"userId"`
	FullName        string             `json:"fullName"`
	City            string             `json:"city"`
	Education       *string            `json:"education"`
	Since           time.Time          `json:"since"`
	Applications    int32              `json:"applications"`
	LastApplication *talentPoolLastApp `json:"lastApplication"`
	InvitedJobIDs   []uuid.UUID        `json:"invitedJobIds"`
}

type talentPoolLastApp struct {
	JobTitle  string    `json:"jobTitle"`
	Status    string    `json:"status"`
	AppliedAt time.Time `json:"appliedAt"`
}

// GET /staff/talent-pool?q=&track=&minEducation= (talentpool.use). Maksimal 100 baris, terbaru bergabung dulu.
func (h *Handler) SearchTalentPool(c *gin.Context) {
	p := auth.Current(c)
	q := strings.TrimSpace(c.Query("q"))
	track, minEdu := c.Query("track"), c.Query("minEducation")
	f := map[string]string{}
	if utf8.RuneCountInString(q) > 100 {
		f["q"] = "Kata kunci maksimal 100 karakter."
	}
	if track != "" {
		if ok, err := trackOK(c.Request.Context(), h.Q, h.OrgID, track, false); err != nil {
			platform.Fail(c, err)
			return
		} else if !ok {
			f["track"] = msgTrackUnknown
		}
	}
	if minEdu != "" && !slices.Contains(minEducations, minEdu) {
		f["minEducation"] = "Jenjang tidak dikenal: SMA_SMK, D3, S1_D4, atau S2."
	}
	if len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	ctx := c.Request.Context()
	rows, err := h.Q.SearchTalentPool(ctx, sqlc.SearchTalentPoolParams{OrgID: h.OrgID, Q: likeEscaper.Replace(q), Track: track,
		MinRank: int32(minEducationRank[minEdu])})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	ids := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		ids[i] = r.UserID
	}
	last, err := h.Q.TalentPoolLastApplications(ctx, ids)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	inv, err := h.Q.TalentPoolInvitationsFor(ctx, sqlc.TalentPoolInvitationsForParams{OrgID: h.OrgID, UserIds: ids})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	lastBy := map[uuid.UUID]*talentPoolLastApp{}
	for _, l := range last {
		lastBy[l.CandidateUserID] = &talentPoolLastApp{JobTitle: l.JobTitle, Status: l.Status, AppliedAt: l.AppliedAt}
	}
	invBy := map[uuid.UUID][]uuid.UUID{}
	for _, i := range inv {
		invBy[i.UserID] = append(invBy[i.UserID], i.JobID)
	}
	items := make([]talentPoolMember, 0, len(rows))
	for _, r := range rows {
		m := talentPoolMember{UserID: r.UserID, FullName: r.FullName, City: r.City, Since: r.Since, Applications: r.Applications,
			LastApplication: lastBy[r.UserID], InvitedJobIDs: invBy[r.UserID]}
		if m.InvitedJobIDs == nil {
			m.InvitedJobIDs = []uuid.UUID{}
		}
		if lvl, ok := educationLevelByRank[int(r.EducationRank)]; ok {
			m.Education = &lvl
		}
		items = append(items, m)
	}
	// Penelusuran data pribadi dicatat (filter saja, tanpa hasil) agar akses ke talent pool dapat diaudit.
	if err := platform.WriteAudit(ctx, h.Q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff",
		Action: "talentpool.search", TargetType: "talent_pool", TargetID: h.OrgID.String(), RequestID: platform.RequestID(c),
		Detail: map[string]any{"q_len": utf8.RuneCountInString(q), "track": track, "min_education": minEdu, "results": len(items)}}); err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "limit": 100})
}

// POST /staff/talent-pool/:userId/invitations {jobId} (talentpool.use dalam scope lowongan).
func (h *Handler) InviteFromTalentPool(c *gin.Context) {
	p := auth.Current(c)
	userID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound("Kandidat tidak ada di talent pool."))
		return
	}
	var req struct {
		JobID *uuid.UUID `json:"jobId"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	if req.JobID == nil {
		platform.Fail(c, platform.ErrValidation(map[string]string{"jobId": "Pilih lowongan."}))
		return
	}
	ctx := c.Request.Context()
	var out sqlc.TalentPoolInvitation
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		j, err := q.GetJob(ctx, *req.JobID)
		if platform.IsNoRows(err) || (err == nil && (j.OrgID != h.OrgID || !p.Can(auth.PermTalentPoolUse, auth.Resource{Unit: j.UnitID, Job: &j.ID}))) {
			return platform.ErrValidation(map[string]string{"jobId": "Lowongan tidak ditemukan."})
		}
		if err != nil {
			return err
		}
		if j.Status != "published" || (j.ClosesAt != nil && !j.ClosesAt.After(time.Now())) {
			return platform.ErrConflict("job_not_open", "Lowongan tidak sedang dibuka, jadi kandidat tidak dapat diundang melamar.")
		}
		if _, err := q.LockTalentPoolMember(ctx, sqlc.LockTalentPoolMemberParams{UserID: userID, OrgID: h.OrgID}); platform.IsNoRows(err) {
			return platform.ErrNotFound("Kandidat tidak ada di talent pool.")
		} else if err != nil {
			return err
		}
		applied, err := q.ApplicationExistsForJob(ctx, sqlc.ApplicationExistsForJobParams{JobID: j.ID, UserID: userID})
		if err != nil {
			return err
		}
		if applied {
			return platform.ErrConflict("already_applied", "Kandidat sudah melamar lowongan ini.")
		}
		out, err = q.InsertTalentPoolInvitation(ctx, sqlc.InsertTalentPoolInvitationParams{OrgID: h.OrgID, UserID: userID, JobID: j.ID, InvitedBy: p.UserID})
		if platform.IsNoRows(err) {
			return platform.ErrConflict("already_invited", "Kandidat sudah diundang melamar lowongan ini.")
		}
		if err != nil {
			return err
		}
		if _, err := platform.Enqueue(ctx, q, h.OrgID, notify.TopicTalentPoolInvited, "talent_pool_invitation", out.ID.String(),
			map[string]any{"userId": userID, "jobId": j.ID, "invitationId": out.ID}); err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "talentpool.invite",
			TargetType: "user", TargetID: userID.String(), ScopeUnit: &j.UnitID, RequestID: platform.RequestID(c),
			Detail: map[string]any{"job_id": j.ID, "invitation_id": out.ID}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, out)
}
