package notify

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"ats/db/sqlc"
	"ats/internal/platform"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Template bawaan berversi di kode; admin dapat menggantinya per organisasi lewat editor (lihat Resolve).
// Placeholder hanya dari allowlist; nilai disisipkan sebagai teks polos.
type Template struct {
	Key     string
	Version int
	Subject string
	Body    string
}

var Placeholders = []string{"nama", "lowongan", "tahap", "tautan", "organisasi", "waktu", "waktu_lama", "judul", "kuota", "isi"}

// Email staf untuk persetujuan yang lewat SLA (pekerjaan 2-3). Satu event per penerima.
const (
	TopicApprovalSLAReminder  = "approval.sla_reminder"
	TopicApprovalSLAEscalated = "approval.sla_escalated"
	// Permintaan hak subjek data ditutup petugas (pekerjaan 2-10); payload {userId, kind, judul}.
	TopicDataRequestClosed = "privacy.request_closed"
)

// StaffEmailPayload: penerima staf, nilai placeholder, dan path tautan (origin ditambahkan worker).
type StaffEmailPayload struct {
	UserID uuid.UUID         `json:"userId"`
	Vars   map[string]string `json:"vars"`
	Path   string            `json:"path"`
}

var placeholderRe = regexp.MustCompile(`\{\{\s*([a-z_]+)\s*\}\}`)

var Templates = map[string]Template{
	"verify_email": {Key: "verify_email", Version: 1, Subject: "Verifikasi email Anda",
		Body: "Halo {{nama}},\n\nKlik tautan berikut untuk memverifikasi email Anda di portal karier {{organisasi}}:\n{{tautan}}\n\nTautan berlaku 24 jam. Abaikan email ini bila Anda tidak mendaftar."},
	"password_reset": {Key: "password_reset", Version: 1, Subject: "Atur ulang kata sandi",
		Body: "Halo {{nama}},\n\nGunakan tautan berikut untuk mengatur ulang kata sandi:\n{{tautan}}\n\nTautan berlaku 30 menit dan hanya dapat dipakai sekali. Abaikan email ini bila Anda tidak memintanya."},
	"account_exists": {Key: "account_exists", Version: 1, Subject: "Akun Anda sudah terdaftar",
		Body: "Halo {{nama}},\n\nAda permintaan pendaftaran dengan email ini, padahal akun Anda sudah ada. Bila Anda lupa kata sandi, gunakan:\n{{tautan}}"},
	"application_submitted": {Key: "application_submitted", Version: 1, Subject: "Lamaran diterima: {{lowongan}}",
		Body: "Halo {{nama}},\n\nLamaran Anda untuk posisi {{lowongan}} sudah kami terima. Pantau statusnya di:\n{{tautan}}"},
	"stage_changed": {Key: "stage_changed", Version: 1, Subject: "Pembaruan lamaran: {{lowongan}}",
		Body: "Halo {{nama}},\n\nLamaran Anda untuk posisi {{lowongan}} kini berada pada tahap {{tahap}}. Detail:\n{{tautan}}"},
	"exam_invited": {Key: "exam_invited", Version: 1, Subject: "Undangan ujian: {{lowongan}}",
		Body: "Halo {{nama}},\n\nAnda diundang mengikuti ujian untuk posisi {{lowongan}}. Lihat jadwal dan mulai ujian di:\n{{tautan}}"},
	"result_released": {Key: "result_released", Version: 1, Subject: "Hasil ujian tersedia: {{lowongan}}",
		Body: "Halo {{nama}},\n\nHasil ujian Anda untuk posisi {{lowongan}} sudah dirilis. Tahap lamaran saat ini: {{tahap}}. Detail:\n{{tautan}}"},
	"interview_scheduled": {Key: "interview_scheduled", Version: 1, Subject: "Jadwal interview: {{lowongan}}",
		Body: "Halo {{nama}},\n\nAnda dijadwalkan interview untuk posisi {{lowongan}} pada {{waktu}}. Detail:\n{{tautan}}"},
	"interview_rescheduled": {Key: "interview_rescheduled", Version: 1, Subject: "Perubahan jadwal interview: {{lowongan}}",
		Body: "Halo {{nama}},\n\nJadwal interview untuk posisi {{lowongan}} berubah dari {{waktu_lama}} menjadi {{waktu}}. Detail:\n{{tautan}}"},
	"interview_cancelled": {Key: "interview_cancelled", Version: 1, Subject: "Interview dibatalkan: {{lowongan}}",
		Body: "Halo {{nama}},\n\nInterview untuk posisi {{lowongan}} pada {{waktu}} dibatalkan. Kami akan menghubungi Anda bila ada jadwal baru."},
	"decision_hired": {Key: "decision_hired", Version: 1, Subject: "Hasil seleksi: {{lowongan}}",
		Body: "Halo {{nama}},\n\nSelamat, Anda dinyatakan diterima untuk posisi {{lowongan}}. Tim kami akan menghubungi Anda untuk langkah berikutnya."},
	"decision_rejected": {Key: "decision_rejected", Version: 1, Subject: "Hasil seleksi: {{lowongan}}",
		Body: "Halo {{nama}},\n\nTerima kasih atas minat Anda pada posisi {{lowongan}}. Saat ini kami belum dapat melanjutkan lamaran Anda."},
	"approval_sla_reminder": {Key: "approval_sla_reminder", Version: 1, Subject: "Persetujuan lewat batas waktu: {{judul}}",
		Body: "Halo {{nama}},\n\nPersetujuan untuk {{judul}} (tahap {{tahap}}) belum diputuskan dan sudah melewati batas waktu {{waktu}}. Sistem tidak meloloskan atau menolak secara otomatis. Mohon beri keputusan di antrean persetujuan:\n{{tautan}}"},
	"approval_sla_escalated": {Key: "approval_sla_escalated", Version: 1, Subject: "Eskalasi persetujuan: {{judul}}",
		Body: "Halo {{nama}},\n\nPersetujuan untuk {{judul}} (tahap {{tahap}}) melewati batas waktu {{waktu}} tanpa keputusan. Anda menerima eskalasi ini sebagai penanggung jawab: hubungi penyetuju, atau atur delegasi bila penyetuju berhalangan. Lihat antrean persetujuan:\n{{tautan}}"},
	"objection_resolved": {Key: "objection_resolved", Version: 1, Subject: "Tanggapan keberatan: {{lowongan}}",
		Body: "Halo {{nama}},\n\nKeberatan Anda atas lamaran {{lowongan}} sudah selesai ditinjau. Baca tanggapan tim rekrutmen di:\n{{tautan}}"},
	"job_content_changed": {Key: "job_content_changed", Version: 1, Subject: "Perubahan informasi lowongan: {{lowongan}}",
		Body: "Halo {{nama}},\n\nDeskripsi pekerjaan atau kualifikasi lowongan {{lowongan}} yang Anda lamar telah diperbarui. Lamaran Anda tetap berjalan; silakan baca informasi terbaru dan hubungi tim rekrutmen bila ada pertanyaan:\n{{tautan}}"},
	"mcu_scheduled": {Key: "mcu_scheduled", Version: 1, Subject: "Rujukan MCU: {{lowongan}}",
		Body: "Halo {{nama}},\n\nAnda dijadwalkan menjalani pemeriksaan kesehatan (MCU) untuk lamaran {{lowongan}} pada {{waktu}}. Surat rujukan berisi nama dan alamat klinik serta instruksi persiapan dapat dibuka dan dicetak di:\n{{tautan}}"},
	"offer_issued": {Key: "offer_issued", Version: 1, Subject: "Penawaran kerja: {{lowongan}}",
		Body: "Halo {{nama}},\n\n{{organisasi}} menyampaikan penawaran kerja (offering letter) untuk lamaran {{lowongan}}. Rincian penawaran dan draf perjanjian kerja dapat dibaca di portal kandidat. Mohon berikan jawaban paling lambat {{waktu}}:\n{{tautan}}"},
	"offer_withdrawn": {Key: "offer_withdrawn", Version: 1, Subject: "Penawaran kerja ditarik: {{lowongan}}",
		Body: "Halo {{nama}},\n\nPenawaran kerja untuk lamaran {{lowongan}} ditarik oleh {{organisasi}}. Tim rekrutmen akan menghubungi Anda bila ada penawaran baru. Lihat status lamaran:\n{{tautan}}"},
	"mcu_cancelled": {Key: "mcu_cancelled", Version: 1, Subject: "Jadwal MCU dibatalkan: {{lowongan}}",
		Body: "Halo {{nama}},\n\nJadwal pemeriksaan kesehatan (MCU) Anda untuk lamaran {{lowongan}} pada {{waktu}} dibatalkan. Tim rekrutmen akan menghubungi Anda bila ada jadwal baru. Lihat status lamaran:\n{{tautan}}"},
	"job_quota_changed": {Key: "job_quota_changed", Version: 1, Subject: "Kuota lowongan diubah: {{judul}}",
		Body: "Halo {{nama}},\n\nKuota lowongan {{judul}} dari PTK Anda diubah dari {{kuota}}. Lihat daftar lowongan:\n{{tautan}}"},
	"data_request_closed": {Key: "data_request_closed", Version: 1, Subject: "Tanggapan permintaan data pribadi Anda",
		Body: "Halo {{nama}},\n\nPermintaan {{judul}} yang Anda ajukan kepada {{organisasi}} sudah selesai ditinjau. Baca hasil dan tanggapan petugas di halaman Privasi akun Anda:\n{{tautan}}"},
	"nik_corrected": {Key: "nik_corrected", Version: 1, Subject: "NIK pada akun Anda telah dikoreksi",
		Body: "Halo {{nama}},\n\nPetugas {{organisasi}} telah mengoreksi NIK pada akun Anda setelah memeriksa dokumen identitas. NIK yang tercatat dapat Anda lihat (tersamar) di halaman Profil:\n{{tautan}}\n\nBila Anda tidak pernah meminta atau menyerahkan dokumen untuk koreksi ini, segera hubungi tim rekrutmen."},
	"announcement": {Key: "announcement", Version: 1, Subject: "Pengumuman {{organisasi}}: {{judul}}",
		Body: "Halo {{nama}},\n\n{{organisasi}} menerbitkan pengumuman untuk pelamar:\n\n{{judul}}\n\n{{isi}}\n\nPengumuman ini juga dapat dibaca di:\n{{tautan}}"},
	"talent_pool_invite": {Key: "talent_pool_invite", Version: 1, Subject: "Undangan melamar: {{lowongan}}",
		Body: "Halo {{nama}},\n\nAnda terdaftar di talent pool {{organisasi}}. Tim rekrutmen mengundang Anda melamar lowongan {{lowongan}} yang dinilai sesuai dengan profil Anda. Undangan ini bukan jaminan diterima; lamaran tetap melalui tahapan seleksi yang sama. Baca lowongan dan lamar di:\n{{tautan}}\n\nAnda dapat mencabut persetujuan talent pool kapan saja di halaman akun."},
	"application_withdrawn": {Key: "application_withdrawn", Version: 1, Subject: "Lamaran ditarik: {{lowongan}}",
		Body: "Halo {{nama}},\n\nLamaran Anda untuk posisi {{lowongan}} sudah ditarik sesuai permintaan Anda."},
}

// Render mengganti placeholder allowlist. Placeholder tak dikenal menghasilkan error (dicek juga saat template disimpan).
func Render(t Template, vars map[string]string) (subject, body string, err error) {
	sub := func(s string) (string, error) {
		var bad string
		out := placeholderRe.ReplaceAllStringFunc(s, func(m string) string {
			k := placeholderRe.FindStringSubmatch(m)[1]
			v, ok := vars[k]
			if !ok {
				bad = k
				return m
			}
			return v
		})
		if bad != "" {
			return "", fmt.Errorf("placeholder %q tidak diizinkan atau tidak diisi", bad)
		}
		return out, nil
	}
	if subject, err = sub(t.Subject); err != nil {
		return
	}
	// Header injection: subject satu baris.
	subject = strings.NewReplacer("\r", " ", "\n", " ").Replace(subject)
	body, err = sub(t.Body)
	return
}

type Handlers struct {
	Pool     *pgxpool.Pool
	Q        *sqlc.Queries
	Mailer   Mailer
	WhatsApp WhatsAppSender // nil = kanal WhatsApp nonaktif
	Origin   string
}

// Handle memproses satu event outbox. Mengembalikan error untuk retry; efek bisnis dideduplikasi per consumer + event ID.
func (h *Handlers) Handle(ctx context.Context, ev sqlc.Outbox) error {
	switch ev.Topic {
	case TopicResend:
		return h.handleResend(ctx, ev)
	case "auth.verify_email":
		return h.tokenEmail(ctx, ev, "verify_email", 24*time.Hour, "/verifikasi-email?token=")
	case "auth.password_reset":
		return h.tokenEmail(ctx, ev, "password_reset", 30*time.Minute, "/atur-ulang-sandi?token=")
	case "auth.account_exists":
		return h.userEmail(ctx, ev, "account_exists", map[string]string{"tautan": h.Origin + "/lupa-sandi"})
	case "application.submitted":
		return h.applicationEvent(ctx, ev, "application_submitted", "")
	case "interview.scheduled", "interview.rescheduled", "interview.cancelled":
		return h.applicationEvent(ctx, ev, "interview_"+strings.TrimPrefix(ev.Topic, "interview."), "")
	case "application.decision":
		var p struct {
			Status string `json:"status"`
		}
		_ = json.Unmarshal(ev.Payload, &p)
		if p.Status != "hired" && p.Status != "rejected" {
			return nil
		}
		return h.applicationEvent(ctx, ev, "decision_"+p.Status, "")
	case TopicApprovalSLAReminder, TopicApprovalSLAEscalated:
		var p StaffEmailPayload
		if err := json.Unmarshal(ev.Payload, &p); err != nil {
			return err
		}
		vars := map[string]string{}
		for k, v := range p.Vars {
			vars[k] = v
		}
		vars["tautan"] = h.Origin + p.Path
		tpl := map[string]string{TopicApprovalSLAReminder: "approval_sla_reminder", TopicApprovalSLAEscalated: "approval_sla_escalated"}[ev.Topic]
		return h.userEmail(ctx, ev, tpl, vars)
	case "mcu.scheduled":
		return h.applicationEvent(ctx, ev, "mcu_scheduled", "")
	case "mcu.cancelled":
		return h.applicationEvent(ctx, ev, "mcu_cancelled", "")
	case "offer.issued":
		return h.applicationEvent(ctx, ev, "offer_issued", "")
	case "offer.withdrawn":
		return h.applicationEvent(ctx, ev, "offer_withdrawn", "")
	case TopicAnnouncementPublished:
		return h.announcementEvent(ctx, ev)
	case TopicTalentPoolInvited:
		return h.talentPoolInvite(ctx, ev)
	case "job.content_changed":
		return h.applicationEvent(ctx, ev, "job_content_changed", "")
	case "job.quota_changed":
		var p StaffEmailPayload
		if err := json.Unmarshal(ev.Payload, &p); err != nil {
			return err
		}
		vars := map[string]string{"tautan": h.Origin + p.Path}
		for k, v := range p.Vars {
			vars[k] = v
		}
		return h.userEmail(ctx, ev, "job_quota_changed", vars)
	case "objection.resolved":
		return h.applicationEvent(ctx, ev, "objection_resolved", "")
	case "identity.nik_corrected":
		return h.userEmail(ctx, ev, "nik_corrected", map[string]string{"tautan": h.Origin + "/akun/profil"})
	case TopicDataRequestClosed:
		var p struct {
			Judul string `json:"judul"`
		}
		if err := json.Unmarshal(ev.Payload, &p); err != nil {
			return err
		}
		return h.userEmail(ctx, ev, "data_request_closed", map[string]string{"judul": p.Judul, "tautan": h.Origin + "/akun/privasi"})
	case "exam.invited":
		return h.applicationEvent(ctx, ev, "exam_invited", "")
	case "exam.result_released":
		return h.applicationEvent(ctx, ev, "result_released", "")
	case "application.transitioned":
		var p struct {
			From, To, Status, FromStatus string
		}
		_ = json.Unmarshal(ev.Payload, &p)
		switch {
		case p.Status == "withdrawn" && p.FromStatus != "withdrawn":
			return h.applicationEvent(ctx, ev, "application_withdrawn", "")
		case p.Status == "active" && p.From != p.To:
			return h.applicationEvent(ctx, ev, "stage_changed", p.To)
		}
		// Hasil akhir (diterima/ditolak) dikirim recruiter secara eksplisit, bukan otomatis.
		return nil
	}
	return nil
}

type userPayload struct {
	UserID uuid.UUID `json:"userId"`
}

func (h *Handlers) orgName(ctx context.Context, orgID uuid.UUID) string {
	if o, err := h.Q.GetOrganization(ctx, orgID); err == nil {
		return o.Name
	}
	return ""
}

func (h *Handlers) tokenEmail(ctx context.Context, ev sqlc.Outbox, tpl string, ttl time.Duration, path string) error {
	var p userPayload
	if err := json.Unmarshal(ev.Payload, &p); err != nil {
		return err
	}
	u, err := h.Q.GetUser(ctx, p.UserID)
	if err != nil {
		return err
	}
	if tpl == "verify_email" && u.EmailVerifiedAt != nil {
		return nil
	}
	// Token dibuat di worker dan hanya ada di email; DB menyimpan digest.
	token, digest := platform.RandomToken()
	if _, err := h.Q.CreateEmailToken(ctx, sqlc.CreateEmailTokenParams{UserID: u.ID, Purpose: map[string]string{"verify_email": "verify_email", "password_reset": "reset_password"}[tpl],
		TokenDigest: digest, ExpiresAt: time.Now().Add(ttl)}); err != nil {
		return err
	}
	return h.send(ctx, ev, u, tpl, map[string]string{"tautan": h.Origin + path + token})
}

func (h *Handlers) userEmail(ctx context.Context, ev sqlc.Outbox, tpl string, vars map[string]string) error {
	var p userPayload
	if err := json.Unmarshal(ev.Payload, &p); err != nil {
		return err
	}
	u, err := h.Q.GetUser(ctx, p.UserID)
	if err != nil {
		return err
	}
	return h.send(ctx, ev, u, tpl, vars)
}

func (h *Handlers) applicationEvent(ctx context.Context, ev sqlc.Outbox, tpl, stageKey string) error {
	var p struct {
		ApplicationID uuid.UUID `json:"applicationId"`
	}
	if err := json.Unmarshal(ev.Payload, &p); err != nil {
		return err
	}
	app, err := h.Q.GetApplication(ctx, p.ApplicationID)
	if err != nil {
		return err
	}
	u, err := h.Q.GetUser(ctx, app.CandidateUserID)
	if err != nil {
		return err
	}
	vars := map[string]string{"lowongan": app.JobTitle, "tahap": app.StageName, "tautan": h.Origin + "/akun/lamaran/" + app.ID.String()}
	var extra struct {
		When    string `json:"when"`
		OldWhen string `json:"oldWhen"`
	}
	_ = json.Unmarshal(ev.Payload, &extra)
	vars["waktu"], vars["waktu_lama"] = extra.When, extra.OldWhen
	_ = stageKey
	return h.candidateNotice(ctx, ev, u, tpl, vars)
}

// candidateNotice: inbox + email + WhatsApp (bila disetujui) untuk kandidat. Saat kirim ulang hanya email template itu.
func (h *Handlers) candidateNotice(ctx context.Context, ev sqlc.Outbox, u sqlc.User, tpl string, vars map[string]string) error {
	if r, ok := resendFrom(ctx); ok {
		if r.template != tpl {
			return nil
		}
		return h.send(ctx, ev, u, tpl, vars)
	}
	// Inbox: idempoten melalui unique(event_id, user_id, template_key).
	t, err := Resolve(ctx, h.Q, u.OrgID, tpl, "email")
	if err != nil {
		return err
	}
	vars["nama"], vars["organisasi"] = u.DisplayName, h.orgName(ctx, u.OrgID)
	subject, body, err := Render(t, vars)
	if err != nil {
		return err
	}
	if _, err := h.Q.InsertNotification(ctx, sqlc.InsertNotificationParams{OrgID: u.OrgID, UserID: u.ID, EventID: ev.ID,
		TemplateKey: tpl, Subject: subject, Body: body}); err != nil {
		return err
	}
	if err := h.send(ctx, ev, u, tpl, vars); err != nil {
		return err
	}
	return h.sendWhatsApp(ctx, ev, u, tpl, vars)
}

// sendWhatsApp: hanya untuk kandidat yang menyetujui, bernomor valid, dan template yang punya versi WhatsApp.
// Deduplikasi dan penanganan hasil ambigu sama dengan email (catatan pengiriman per event, template, alamat).
func (h *Handlers) sendWhatsApp(ctx context.Context, ev sqlc.Outbox, u sqlc.User, tpl string, vars map[string]string) error {
	if h.WhatsApp == nil {
		return nil
	}
	if _, ok := WhatsAppTemplates[tpl]; !ok {
		return nil
	}
	pref, err := h.Q.GetWhatsAppPreference(ctx, u.ID)
	if platform.IsNoRows(err) {
		return nil
	}
	if err != nil {
		return err
	}
	to := NormalizeWhatsApp(pref.Phone)
	if pref.WhatsappOptInAt == nil || to == "" {
		return nil
	}
	t, err := Resolve(ctx, h.Q, u.OrgID, tpl, "whatsapp")
	if err != nil {
		return err
	}
	_, body, err := Render(t, vars)
	if err != nil {
		return err
	}
	d, err := h.Q.BeginWhatsAppDelivery(ctx, sqlc.BeginWhatsAppDeliveryParams{OrgID: u.OrgID, EventID: ev.ID, TemplateKey: tpl, ToUserID: &u.ID, ToAddress: "+" + to})
	if err != nil {
		return err
	}
	switch {
	case d.Status == "sent" || d.Status == "ambiguous":
		return nil
	case d.Status == "pending" && d.Attempts > 1:
		return h.Q.FinishDelivery(ctx, sqlc.FinishDeliveryParams{ID: d.ID, Status: "ambiguous", LastError: strp("percobaan sebelumnya terhenti sebelum hasil tercatat")})
	}
	pid, err := h.WhatsApp.Send(ctx, to, body, ev.ID.String()+"-wa-"+tpl)
	if err != nil {
		_ = h.Q.FinishDelivery(ctx, sqlc.FinishDeliveryParams{ID: d.ID, Status: "failed", LastError: strp(truncate(err.Error(), 500))})
		return fmt.Errorf("kirim WhatsApp %s: %w", tpl, err)
	}
	return h.Q.FinishDelivery(ctx, sqlc.FinishDeliveryParams{ID: d.ID, Status: "sent", ProviderID: &pid})
}

// send: catat delivery sebelum kirim, kirim di luar transaksi, lalu catat hasil.
func (h *Handlers) send(ctx context.Context, ev sqlc.Outbox, u sqlc.User, tpl string, vars map[string]string) error {
	t, err := Resolve(ctx, h.Q, u.OrgID, tpl, "email")
	if err != nil {
		return err
	}
	if vars["nama"] == "" {
		vars["nama"] = u.DisplayName
	}
	if vars["organisasi"] == "" {
		vars["organisasi"] = h.orgName(ctx, u.OrgID)
	}
	subject, body, err := Render(t, vars)
	if err != nil {
		return err
	}
	r, resend := resendFrom(ctx)
	if resend && r.template != tpl {
		return nil
	}
	var d sqlc.BeginDeliveryRow
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		var err error
		if resend {
			var rd sqlc.BeginResendDeliveryRow
			rd, err = h.Q.WithTx(tx).BeginResendDelivery(ctx, sqlc.BeginResendDeliveryParams{OrgID: u.OrgID, EventID: ev.ID, TemplateKey: tpl,
				ToUserID: &u.ID, ToAddress: u.Email, ResendOf: &r.of, ResentBy: &r.by})
			d = sqlc.BeginDeliveryRow(rd)
			return err
		}
		d, err = h.Q.WithTx(tx).BeginDelivery(ctx, sqlc.BeginDeliveryParams{OrgID: u.OrgID, EventID: ev.ID, TemplateKey: tpl, ToUserID: &u.ID, ToAddress: u.Email})
		return err
	})
	if err != nil {
		return err
	}
	switch {
	case d.Status == "sent" || d.Status == "ambiguous":
		return nil
	case d.Status == "pending" && d.Attempts > 1:
		// Percobaan sebelumnya terhenti setelah mulai kirim: tandai untuk rekonsiliasi, jangan kirim ulang otomatis.
		return h.Q.FinishDelivery(ctx, sqlc.FinishDeliveryParams{ID: d.ID, Status: "ambiguous", LastError: strp("percobaan sebelumnya terhenti sebelum hasil tercatat")})
	}
	pid, err := h.Mailer.Send(ctx, Message{To: u.Email, Subject: subject, Body: body, IdempotencyKey: ev.ID.String() + "-" + tpl})
	if err != nil {
		_ = h.Q.FinishDelivery(ctx, sqlc.FinishDeliveryParams{ID: d.ID, Status: "failed", LastError: strp(truncate(err.Error(), 500))})
		return fmt.Errorf("kirim email %s: %w", tpl, err)
	}
	return h.Q.FinishDelivery(ctx, sqlc.FinishDeliveryParams{ID: d.ID, Status: "sent", ProviderID: &pid})
}

func strp(s string) *string { return &s }

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
