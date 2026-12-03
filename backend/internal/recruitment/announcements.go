package recruitment

import (
	"encoding/json"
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

// Pengumuman resmi (BRD 2.1). Isi teks polos: klien wajib merender sebagai teks, bukan HTML.
// Baris tidak pernah dihapus; penarikan mengubah status dan menyimpan alasan.

var announcementTargets = []string{"all", "track", "job"}

type announcementReq struct {
	Title        string     `json:"title"`
	Body         string     `json:"body"`
	TargetType   string     `json:"targetType"`
	TargetTrack  *string    `json:"targetTrack"`
	TargetJobID  *uuid.UUID `json:"targetJobId"`
	VisibleFrom  *time.Time `json:"visibleFrom"`
	VisibleUntil *time.Time `json:"visibleUntil"`
	Version      int32      `json:"version"`
}

// validate menormalkan dan memeriksa isian. Lowongan target harus milik organisasi dan dalam scope pengelola;
// lowongan di luar scope dijawab sama dengan lowongan yang tidak ada.
func (h *Handler) validateAnnouncement(c *gin.Context, q *sqlc.Queries, p *auth.Principal, r *announcementReq) map[string]string {
	f := map[string]string{}
	r.Title = strings.TrimSpace(r.Title)
	if n := utf8.RuneCountInString(r.Title); n < 3 || n > 200 {
		f["title"] = "Judul 3 sampai 200 karakter."
	}
	r.Body = strings.TrimSpace(r.Body)
	if n := utf8.RuneCountInString(r.Body); n < 1 || n > 5000 {
		f["body"] = "Isi pengumuman 1 sampai 5000 karakter."
	}
	if !slices.Contains(announcementTargets, r.TargetType) {
		f["targetType"] = "Sasaran pengumuman tidak dikenal (all, track, atau job)."
	}
	if r.TargetType != "track" {
		r.TargetTrack = nil
	} else if r.TargetTrack == nil {
		f["targetTrack"] = "Pilih track sasaran."
	} else if ok, err := trackOK(c.Request.Context(), q, h.OrgID, *r.TargetTrack, true); err != nil || !ok {
		f["targetTrack"] = "Pilih track sasaran yang aktif."
	}
	if r.TargetType != "job" {
		r.TargetJobID = nil
	} else if r.TargetJobID == nil {
		f["targetJobId"] = "Pilih lowongan sasaran."
	} else {
		j, err := q.GetJob(c.Request.Context(), *r.TargetJobID)
		if err != nil || j.OrgID != h.OrgID || !p.Can(auth.PermAnnouncementsManage, auth.Resource{Unit: j.UnitID, Job: &j.ID}) {
			f["targetJobId"] = "Lowongan tidak ditemukan."
		}
	}
	if r.VisibleFrom == nil {
		f["visibleFrom"] = "Isi waktu mulai tampil."
	} else if r.VisibleUntil != nil && !r.VisibleUntil.After(*r.VisibleFrom) {
		f["visibleUntil"] = "Waktu akhir tampil harus setelah waktu mulai."
	}
	return f
}

// lockAnnouncement mengunci pengumuman; pengumuman lowongan di luar scope pengelola = 404.
func (h *Handler) lockAnnouncement(c *gin.Context, q *sqlc.Queries, p *auth.Principal, id uuid.UUID) (sqlc.Announcement, error) {
	a, err := q.LockAnnouncement(c.Request.Context(), sqlc.LockAnnouncementParams{ID: id, OrgID: h.OrgID})
	if platform.IsNoRows(err) {
		return a, platform.ErrNotFound("Pengumuman tidak ditemukan.")
	}
	if err != nil {
		return a, err
	}
	if a.TargetJobID != nil {
		j, err := q.GetJob(c.Request.Context(), *a.TargetJobID)
		if err != nil || !p.Can(auth.PermAnnouncementsManage, auth.Resource{Unit: j.UnitID, Job: &j.ID}) {
			return a, platform.ErrNotFound("Pengumuman tidak ditemukan.")
		}
	}
	return a, nil
}

func staleAnnouncement() error {
	return platform.ErrConflict("stale_version", "Pengumuman sudah diubah orang lain. Muat ulang.")
}

func announcementAudit(h *Handler, c *gin.Context, p *auth.Principal, action string, a sqlc.Announcement, reason string) platform.AuditEntry {
	return platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "announcement." + action,
		TargetType: "announcement", TargetID: a.ID.String(), Reason: reason, RequestID: platform.RequestID(c),
		Detail: map[string]any{"title": a.Title, "target_type": a.TargetType, "target_track": a.TargetTrack, "target_job_id": a.TargetJobID,
			"visible_from": a.VisibleFrom, "visible_until": a.VisibleUntil, "status": a.Status, "version": a.Version, "notified_count": a.NotifiedCount}}
}

// GET /staff/announcements (announcements.manage): pengumuman lowongan di luar scope pengelola tidak ditampilkan.
func (h *Handler) ListStaffAnnouncements(c *gin.Context) {
	p := auth.Current(c)
	rows, err := h.Q.ListStaffAnnouncements(c.Request.Context(), h.OrgID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	out := make([]sqlc.ListStaffAnnouncementsRow, 0, len(rows))
	for _, r := range rows {
		if r.TargetJobID != nil && (r.JobUnitID == nil || !p.Can(auth.PermAnnouncementsManage, auth.Resource{Unit: *r.JobUnitID, Job: r.TargetJobID})) {
			continue
		}
		out = append(out, r)
	}
	c.JSON(http.StatusOK, gin.H{"items": out})
}

// POST /staff/announcements: membuat draft.
func (h *Handler) CreateAnnouncement(c *gin.Context) {
	p := auth.Current(c)
	var req announcementReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	if f := h.validateAnnouncement(c, h.Q, p, &req); len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	ctx := c.Request.Context()
	var out sqlc.Announcement
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		var err error
		out, err = q.CreateAnnouncement(ctx, sqlc.CreateAnnouncementParams{OrgID: h.OrgID, Title: req.Title, Body: req.Body, TargetType: req.TargetType,
			TargetTrack: req.TargetTrack, TargetJobID: req.TargetJobID, VisibleFrom: *req.VisibleFrom, VisibleUntil: req.VisibleUntil, CreatedBy: p.UserID})
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, announcementAudit(h, c, p, "create", out, ""))
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, out)
}

// PUT /staff/announcements/:id: draft dan terbit dapat diubah dengan version; pengumuman ditarik tidak.
func (h *Handler) UpdateAnnouncement(c *gin.Context) {
	p := auth.Current(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound("Pengumuman tidak ditemukan."))
		return
	}
	var req announcementReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	ctx := c.Request.Context()
	var out sqlc.Announcement
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		cur, err := h.lockAnnouncement(c, q, p, id)
		if err != nil {
			return err
		}
		if cur.Status == "withdrawn" {
			return platform.ErrConflict("announcement_withdrawn", "Pengumuman yang sudah ditarik tidak dapat diubah. Buat pengumuman baru.")
		}
		if cur.Version != req.Version {
			return staleAnnouncement()
		}
		if f := h.validateAnnouncement(c, q, p, &req); len(f) > 0 {
			return platform.ErrValidation(f)
		}
		out, err = q.UpdateAnnouncement(ctx, sqlc.UpdateAnnouncementParams{ID: id, Version: req.Version, Title: req.Title, Body: req.Body,
			TargetType: req.TargetType, TargetTrack: req.TargetTrack, TargetJobID: req.TargetJobID, VisibleFrom: *req.VisibleFrom,
			VisibleUntil: req.VisibleUntil, UpdatedBy: p.UserID})
		if platform.IsNoRows(err) {
			return staleAnnouncement()
		}
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, announcementAudit(h, c, p, "update", out, ""))
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	if out.Status == "published" {
		h.Cache.Invalidate(ctx)
	}
	c.JSON(http.StatusOK, out)
}

// POST /staff/announcements/:id/publish {version, notify} dan /withdraw {version, reason}. notify = kirim juga lewat email
// (dan WhatsApp bagi yang setuju) ke kandidat dengan lamaran berjalan pada sasaran; hanya saat terbit, sekali.
func (h *Handler) AnnouncementStatus(action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		p := auth.Current(c)
		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			platform.Fail(c, platform.ErrNotFound("Pengumuman tidak ditemukan."))
			return
		}
		var req struct {
			Version int32  `json:"version"`
			Reason  string `json:"reason"`
			Notify  bool   `json:"notify"`
		}
		if err := platform.BindJSON(c, &req); err != nil {
			platform.Fail(c, err)
			return
		}
		req.Reason = strings.TrimSpace(req.Reason)
		if action == "withdraw" && (utf8.RuneCountInString(req.Reason) < 5 || utf8.RuneCountInString(req.Reason) > 500) {
			platform.Fail(c, platform.ErrValidation(map[string]string{"reason": "Alasan penarikan 5 sampai 500 karakter."}))
			return
		}
		ctx := c.Request.Context()
		var out sqlc.Announcement
		err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
			q := h.Q.WithTx(tx)
			cur, err := h.lockAnnouncement(c, q, p, id)
			if err != nil {
				return err
			}
			if cur.Version != req.Version {
				return staleAnnouncement()
			}
			if action == "publish" {
				if cur.Status != "draft" {
					return platform.ErrConflict("invalid_status", "Hanya draft yang dapat diterbitkan.")
				}
				out, err = q.PublishAnnouncement(ctx, sqlc.PublishAnnouncementParams{ID: id, Version: req.Version, UpdatedBy: p.UserID})
			} else {
				if cur.Status == "withdrawn" {
					return platform.ErrConflict("invalid_status", "Pengumuman sudah ditarik.")
				}
				out, err = q.WithdrawAnnouncement(ctx, sqlc.WithdrawAnnouncementParams{ID: id, Version: req.Version, WithdrawReason: req.Reason, UpdatedBy: p.UserID})
			}
			if platform.IsNoRows(err) {
				return staleAnnouncement()
			}
			if err != nil {
				return err
			}
			if action == "publish" && req.Notify {
				n, err := q.EnqueueAnnouncementRecipients(ctx, sqlc.EnqueueAnnouncementRecipientsParams{OrgID: h.OrgID, AnnouncementID: out.ID,
					VisibleFrom: out.VisibleFrom, TargetType: out.TargetType, TargetTrack: out.TargetTrack, TargetJobID: out.TargetJobID})
				if err != nil {
					return err
				}
				if out, err = q.MarkAnnouncementNotified(ctx, sqlc.MarkAnnouncementNotifiedParams{ID: out.ID, NotifiedCount: int32(n)}); err != nil {
					return err
				}
			}
			return platform.WriteAudit(ctx, q, announcementAudit(h, c, p, action, out, req.Reason))
		})
		if err != nil {
			platform.Fail(c, err)
			return
		}
		h.Cache.Invalidate(ctx)
		c.JSON(http.StatusOK, out)
	}
}

// GET /announcements?track=: pengumuman portal (target all dan track) yang terbit dan dalam periode tampil.
// Cache publik 30 detik; pengumuman terjadwal muncul paling lambat setelah TTL.
func (h *Handler) ListPublicAnnouncements(c *gin.Context) {
	ctx := c.Request.Context()
	track := optStr(c, "track")
	if track != nil {
		if ok, err := trackOK(ctx, h.Q, h.OrgID, *track, false); err != nil {
			platform.Fail(c, err)
			return
		} else if !ok {
			platform.Fail(c, platform.ErrValidation(map[string]string{"track": msgTrackUnknown}))
			return
		}
	}
	key := "announcements:"
	if track != nil {
		key += *track
	}
	if b, ok := h.Cache.Get(ctx, key); ok {
		c.Data(http.StatusOK, "application/json; charset=utf-8", b)
		return
	}
	rows, err := h.Q.ListPublicAnnouncements(ctx, sqlc.ListPublicAnnouncementsParams{OrgID: h.OrgID, Track: track})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	body, _ := json.Marshal(gin.H{"items": rows})
	h.Cache.Set(ctx, key, body)
	c.Data(http.StatusOK, "application/json; charset=utf-8", body)
}

// GET /me/announcements: pengumuman untuk lowongan yang pernah dilamar kandidat.
func (h *Handler) MyAnnouncements(c *gin.Context) {
	rows, err := h.Q.ListCandidateAnnouncements(c.Request.Context(), sqlc.ListCandidateAnnouncementsParams{OrgID: h.OrgID, CandidateUserID: auth.Current(c).UserID})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": rows})
}
