package notify

import (
	"context"
	"encoding/json"
	"time"

	"ats/db/sqlc"
	"ats/internal/platform"

	"github.com/google/uuid"
)

// Pekerjaan 2-10 bagian d (BRD 2.1, 2.5, 7.5): pengumuman lewat email/WhatsApp dan undangan dari talent pool.
// Satu event outbox per penerima; keadaan diperiksa ulang saat kirim sehingga pengumuman yang ditarik, persetujuan
// talent pool yang dicabut, atau akun yang dibekukan/dianonimkan tidak menerima pesan yang masih antre.
const (
	TopicAnnouncementPublished = "announcement.published"
	TopicTalentPoolInvited     = "talentpool.invited"
)

func reachable(u sqlc.User) bool {
	return u.Kind == "candidate" && u.Status == "active" && u.AnonymizedAt == nil && u.FrozenAt == nil
}

func (h *Handlers) announcementEvent(ctx context.Context, ev sqlc.Outbox) error {
	var p struct {
		AnnouncementID uuid.UUID `json:"announcementId"`
		UserID         uuid.UUID `json:"userId"`
	}
	if err := json.Unmarshal(ev.Payload, &p); err != nil {
		return err
	}
	a, err := h.Q.GetAnnouncementForSend(ctx, p.AnnouncementID)
	if platform.IsNoRows(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if a.Status != "published" || (a.VisibleUntil != nil && !a.VisibleUntil.After(time.Now())) {
		return nil
	}
	u, err := h.Q.GetUser(ctx, p.UserID)
	if err != nil {
		return err
	}
	if !reachable(u) {
		return nil
	}
	link := h.Origin + "/"
	if a.JobSlug != nil {
		link = h.Origin + "/lowongan/" + *a.JobSlug
	}
	return h.candidateNotice(ctx, ev, u, "announcement", map[string]string{"judul": a.Title, "isi": a.Body, "tautan": link})
}

func (h *Handlers) talentPoolInvite(ctx context.Context, ev sqlc.Outbox) error {
	var p struct {
		UserID uuid.UUID `json:"userId"`
		JobID  uuid.UUID `json:"jobId"`
	}
	if err := json.Unmarshal(ev.Payload, &p); err != nil {
		return err
	}
	u, err := h.Q.GetUser(ctx, p.UserID)
	if err != nil {
		return err
	}
	if !reachable(u) {
		return nil
	}
	c, err := h.Q.LatestTalentPoolConsent(ctx, u.ID)
	if platform.IsNoRows(err) || (err == nil && !c.OptedIn) {
		return nil
	}
	if err != nil {
		return err
	}
	j, err := h.Q.GetJob(ctx, p.JobID)
	if err != nil {
		return err
	}
	if j.Status != "published" {
		return nil
	}
	return h.candidateNotice(ctx, ev, u, "talent_pool_invite", map[string]string{"lowongan": j.Title, "tautan": h.Origin + "/lowongan/" + j.Slug})
}
