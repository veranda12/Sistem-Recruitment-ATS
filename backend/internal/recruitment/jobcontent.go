package recruitment

// Pekerjaan 2-4 (BRD 3.1): perubahan JD/kualifikasi dan kuota lowongan yang sudah tayang berversi
// (job_content_versions, append-only) dan memberi tahu pihak terdampak: perubahan JD/kualifikasi ke pelamar yang
// masih berjalan, perubahan kuota hanya ke hiring manager PTK (dampak ke kandidat tidak langsung).

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"ats/db/sqlc"
	"ats/internal/auth"
	"ats/internal/notify"
	"ats/internal/platform"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	TopicJobContentChanged = "job.content_changed"
	TopicJobQuotaChanged   = "job.quota_changed"
)

type fieldChange struct {
	From any `json:"from"`
	To   any `json:"to"`
}

// recordJobVersion menulis satu versi perubahan lowongan tayang. Dipanggil di transaksi yang sama dengan perubahan.
func recordJobVersion(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID, j sqlc.JobOpening, kind string, changes map[string]fieldChange,
	reason string, notified int, actor uuid.UUID) error {
	raw, err := json.Marshal(changes)
	if err != nil {
		return err
	}
	return q.InsertJobContentVersion(ctx, sqlc.InsertJobContentVersionParams{OrgID: orgID, JobID: j.ID, JobVersion: j.Version, Kind: kind,
		Changes: raw, Reason: reason, Notified: int32(notified), ChangedBy: actor})
}

// notifyQuotaChange: kabar perubahan kuota lowongan tayang ke hiring manager PTK (bukan pelaku perubahan).
func notifyQuotaChange(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID, j sqlc.JobOpening, from, to int32, actor uuid.UUID) error {
	if j.RequisitionID == nil {
		return nil
	}
	r, err := q.GetRequisition(ctx, *j.RequisitionID)
	if err != nil {
		return err
	}
	if r.HiringManagerID == nil || *r.HiringManagerID == actor {
		return nil
	}
	_, err = platform.Enqueue(ctx, q, orgID, TopicJobQuotaChanged, "job", j.ID.String(), notify.StaffEmailPayload{UserID: *r.HiringManagerID,
		Vars: map[string]string{"judul": j.Title, "kuota": fmt.Sprintf("%d menjadi %d", from, to)}, Path: "/staf/lowongan"})
	return err
}

// PUT /staff/jobs/:id/content: ubah JD (description) dan kualifikasi (requirements) lowongan draft/published.
// Lowongan tayang: alasan wajib, versi dicatat, pelamar aktif diberi tahu lewat outbox (satu event per lamaran).
func (h *Handler) UpdateJobContent(c *gin.Context) {
	p := auth.Current(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound(""))
		return
	}
	var req struct {
		ExpectedVersion int32  `json:"expectedVersion"`
		Description     string `json:"description"`
		Requirements    string `json:"requirements"`
		Reason          string `json:"reason"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	reason := strings.TrimSpace(req.Reason)
	ctx := c.Request.Context()
	var out sqlc.JobOpening
	notified := 0
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		j, err := q.LockJobForUpdate(ctx, id)
		if platform.IsNoRows(err) || (err == nil && j.OrgID != h.OrgID) {
			return platform.ErrNotFound("Lowongan tidak ditemukan.")
		}
		if err != nil {
			return err
		}
		if !p.Can(auth.PermJobsManage, auth.Resource{Unit: j.UnitID, Job: &j.ID}) {
			return platform.ErrNotFound("Lowongan tidak ditemukan.")
		}
		if j.Version != req.ExpectedVersion {
			return platform.ErrConflict("stale_version", "Lowongan sudah diubah orang lain. Muat ulang.")
		}
		if j.Status == "closed" {
			return platform.ErrConflict("invalid_status", "Lowongan yang sudah ditutup tidak dapat diubah.")
		}
		f := map[string]string{}
		if len(req.Description) > 20000 {
			f["description"] = "Deskripsi maksimal 20000 karakter."
		}
		if len(req.Requirements) > 20000 {
			f["requirements"] = "Kualifikasi maksimal 20000 karakter."
		}
		published := j.Status == "published"
		if n := utf8.RuneCountInString(reason); published && (n < 10 || n > 2000) {
			f["reason"] = "Alasan perubahan 10 sampai 2000 karakter (lowongan sudah tayang)."
		}
		if len(f) > 0 {
			return platform.ErrValidation(f)
		}
		changes := map[string]fieldChange{}
		if req.Description != j.Description {
			changes["description"] = fieldChange{j.Description, req.Description}
		}
		if req.Requirements != j.Requirements {
			changes["requirements"] = fieldChange{j.Requirements, req.Requirements}
		}
		if len(changes) == 0 {
			out = j
			return nil
		}
		out, err = q.UpdateJobText(ctx, sqlc.UpdateJobTextParams{ID: id, Description: req.Description, Requirements: req.Requirements,
			ExpectedVersion: req.ExpectedVersion})
		if platform.IsNoRows(err) {
			return platform.ErrConflict("stale_version", "Lowongan sudah diubah orang lain. Muat ulang.")
		}
		if err != nil {
			return err
		}
		if published {
			apps, err := q.ActiveApplicationIDsForJob(ctx, j.ID)
			if err != nil {
				return err
			}
			for _, a := range apps {
				if _, err := platform.Enqueue(ctx, q, h.OrgID, TopicJobContentChanged, "application", a.String(),
					map[string]any{"applicationId": a, "jobVersion": out.Version}); err != nil {
					return err
				}
			}
			notified = len(apps)
			if err := recordJobVersion(ctx, q, h.OrgID, out, "content", changes, reason, notified, p.UserID); err != nil {
				return err
			}
		}
		fields := make([]string, 0, len(changes))
		for k := range changes {
			fields = append(fields, k)
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "job.content_update",
			TargetType: "job", TargetID: id.String(), ScopeUnit: &j.UnitID, Reason: reason, RequestID: platform.RequestID(c),
			Detail: map[string]any{"fields": fields, "published": published, "notified": notified, "jobVersion": out.Version}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	if out.Status == "published" {
		h.Cache.Invalidate(ctx)
	}
	c.JSON(http.StatusOK, gin.H{"job": out, "notified": notified})
}

// GET /staff/jobs/:id/content: JD/kualifikasi terkini + riwayat perubahan lowongan tayang (terbaru dulu).
func (h *Handler) GetJobContent(c *gin.Context) {
	p := auth.Current(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound(""))
		return
	}
	ctx := c.Request.Context()
	j, err := h.Q.GetJob(ctx, id)
	if platform.IsNoRows(err) || (err == nil && (j.OrgID != h.OrgID || !p.Can(auth.PermJobsRead, auth.Resource{Unit: j.UnitID, Job: &j.ID}))) {
		platform.Fail(c, platform.ErrNotFound("Lowongan tidak ditemukan."))
		return
	}
	if err != nil {
		platform.Fail(c, err)
		return
	}
	rows, err := h.Q.ListJobContentVersions(ctx, id)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	type item struct {
		JobVersion    int32           `json:"jobVersion"`
		Kind          string          `json:"kind"`
		Changes       json.RawMessage `json:"changes"`
		Reason        string          `json:"reason"`
		Notified      int32           `json:"notified"`
		ChangedByName string          `json:"changedByName"`
		CreatedAt     any             `json:"createdAt"`
	}
	items := make([]item, 0, len(rows))
	for _, r := range rows {
		items = append(items, item{r.JobVersion, r.Kind, r.Changes, r.Reason, r.Notified, r.ChangedByName, r.CreatedAt})
	}
	c.JSON(http.StatusOK, gin.H{"description": j.Description, "requirements": j.Requirements, "version": j.Version, "status": j.Status,
		"versions": items})
}
