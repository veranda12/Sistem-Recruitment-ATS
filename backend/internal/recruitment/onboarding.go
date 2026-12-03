package recruitment

// Pekerjaan 2-6 (BRD 2.4 Onboarding, Bab 3 tahap 6, 3.5, model data Onboarding/HRIS): data karyawan dari kandidat
// setelah menerima offer dan checklist tugas onboarding per track. Nomor rekening, BPJS TK/Kes, dan NPWP dienkripsi;
// staf melihat 4 digit terakhir, nilai lengkap hanya lewat onboarding.reveal + alasan + audit.

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"ats/db/sqlc"
	"ats/internal/auth"
	"ats/internal/platform"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const onboardingPurpose = "onboarding"

var (
	uniformSizes = []string{"", "XS", "S", "M", "L", "XL", "XXL", "XXXL"}
	nonDigitRe   = regexp.MustCompile(`[\s.\-]`)
	digitsRe     = regexp.MustCompile(`^[0-9]+$`)
)

// onboardingSecrets: isi blob terenkripsi.
type onboardingSecrets struct {
	BankAccount string `json:"bankAccount"`
	BpjsTk      string `json:"bpjsTk"`
	BpjsKes     string `json:"bpjsKes"`
	Npwp        string `json:"npwp"`
}

type onboardingReq struct {
	BankName          string `json:"bankName"`
	BankAccountHolder string `json:"bankAccountHolder"`
	BankAccount       string `json:"bankAccount"` // kosong = tetap memakai nilai tersimpan
	BpjsTk            string `json:"bpjsTk"`
	BpjsKes           string `json:"bpjsKes"`
	Npwp              string `json:"npwp"`
	UniformSize       string `json:"uniformSize"`
	ShoeSize          *int16 `json:"shoeSize"`
	EmergencyName     string `json:"emergencyName"`
	EmergencyRelation string `json:"emergencyRelation"`
	EmergencyPhone    string `json:"emergencyPhone"`
	Version           int32  `json:"version"` // 0 = belum pernah diisi
}

// validateOnboarding: aturan murni data karyawan. hasAccount = nomor rekening sudah tersimpan sebelumnya.
// Nomor dinormalkan (spasi, titik, strip dibuang) sebelum diperiksa.
func validateOnboarding(r *onboardingReq, hasAccount bool) map[string]string {
	f := map[string]string{}
	trim := func(s string) string { return strings.TrimSpace(s) }
	r.BankName, r.BankAccountHolder = trim(r.BankName), trim(r.BankAccountHolder)
	r.EmergencyName, r.EmergencyRelation, r.EmergencyPhone = trim(r.EmergencyName), trim(r.EmergencyRelation), trim(r.EmergencyPhone)
	norm := func(s string) string { return nonDigitRe.ReplaceAllString(trim(s), "") }
	r.BankAccount, r.BpjsTk, r.BpjsKes, r.Npwp = norm(r.BankAccount), norm(r.BpjsTk), norm(r.BpjsKes), norm(r.Npwp)
	if n := runeLen(r.BankName); n < 2 || n > 100 {
		f["bankName"] = "Nama bank 2 sampai 100 karakter."
	}
	if n := runeLen(r.BankAccountHolder); n < 2 || n > 150 {
		f["bankAccountHolder"] = "Nama pemilik rekening 2 sampai 150 karakter."
	}
	switch {
	case r.BankAccount == "" && !hasAccount:
		f["bankAccount"] = "Nomor rekening wajib diisi."
	case r.BankAccount != "" && (!digitsRe.MatchString(r.BankAccount) || len(r.BankAccount) < 6 || len(r.BankAccount) > 20):
		f["bankAccount"] = "Nomor rekening 6 sampai 20 digit angka."
	}
	if r.BpjsTk != "" && (!digitsRe.MatchString(r.BpjsTk) || len(r.BpjsTk) != 11) {
		f["bpjsTk"] = "Nomor BPJS Ketenagakerjaan 11 digit."
	}
	if r.BpjsKes != "" && (!digitsRe.MatchString(r.BpjsKes) || len(r.BpjsKes) != 13) {
		f["bpjsKes"] = "Nomor BPJS Kesehatan 13 digit."
	}
	if r.Npwp != "" && (!digitsRe.MatchString(r.Npwp) || (len(r.Npwp) != 15 && len(r.Npwp) != 16)) {
		f["npwp"] = "NPWP 15 atau 16 digit."
	}
	if !slices.Contains(uniformSizes, r.UniformSize) {
		f["uniformSize"] = "Pilih ukuran seragam XS sampai XXXL."
	}
	if r.ShoeSize != nil && (*r.ShoeSize < 34 || *r.ShoeSize > 50) {
		f["shoeSize"] = "Ukuran sepatu 34 sampai 50."
	}
	if n := runeLen(r.EmergencyName); n < 2 || n > 100 {
		f["emergencyName"] = "Nama kontak darurat 2 sampai 100 karakter."
	}
	if runeLen(r.EmergencyRelation) > 50 {
		f["emergencyRelation"] = "Hubungan maksimal 50 karakter."
	}
	if !phoneRe.MatchString(r.EmergencyPhone) {
		f["emergencyPhone"] = "Telepon kontak darurat 8 sampai 15 digit (boleh diawali +)."
	}
	return f
}

func last4(s string) string {
	if len(s) < 4 {
		return ""
	}
	return s[len(s)-4:]
}

// onboardingProfileDTO: tampilan tersamar (staf dan kandidat).
type onboardingProfileDTO struct {
	BankName          string `json:"bankName"`
	BankAccountHolder string `json:"bankAccountHolder"`
	BankAccountLast4  string `json:"bankAccountLast4"`
	BpjsTkLast4       string `json:"bpjsTkLast4"`
	BpjsKesLast4      string `json:"bpjsKesLast4"`
	NpwpLast4         string `json:"npwpLast4"`
	UniformSize       string `json:"uniformSize"`
	ShoeSize          *int16 `json:"shoeSize"`
	EmergencyName     string `json:"emergencyName"`
	EmergencyRelation string `json:"emergencyRelation"`
	EmergencyPhone    string `json:"emergencyPhone"`
	Complete          bool   `json:"complete"`
	Version           int32  `json:"version"`
}

func onboardingView(p sqlc.OnboardingProfile) onboardingProfileDTO {
	return onboardingProfileDTO{BankName: p.BankName, BankAccountHolder: p.BankAccountHolder, BankAccountLast4: p.BankAccountLast4,
		BpjsTkLast4: p.BpjsTkLast4, BpjsKesLast4: p.BpjsKesLast4, NpwpLast4: p.NpwpLast4, UniformSize: p.UniformSize, ShoeSize: p.ShoeSize,
		EmergencyName: p.EmergencyName, EmergencyRelation: p.EmergencyRelation, EmergencyPhone: p.EmergencyPhone,
		Complete: p.BankName != "" && p.BankAccountHolder != "" && p.BankAccountLast4 != "" && p.EmergencyName != "" && p.EmergencyPhone != "",
		Version:  p.Version}
}

type candidateTaskDTO struct {
	Label    string `json:"label"`
	Required bool   `json:"required"`
	Done     bool   `json:"done"`
}

// candidateOnboarding: data onboarding untuk timeline kandidat; available = offer sudah diterima/ditandatangani.
func (h *Handler) candidateOnboarding(ctx context.Context, appID uuid.UUID) (gin.H, error) {
	st, err := h.Q.OpenOfferStatus(ctx, appID)
	if err != nil {
		return nil, err
	}
	out := gin.H{"available": st == "accepted" || st == "signed", "profile": nil, "tasks": []candidateTaskDTO{}}
	if st != "accepted" && st != "signed" {
		return out, nil
	}
	prof, err := h.Q.GetOnboardingProfile(ctx, appID)
	if err != nil && !platform.IsNoRows(err) {
		return nil, err
	}
	if err == nil {
		out["profile"] = onboardingView(prof)
	}
	tasks, err := h.Q.ListOnboardingTasks(ctx, appID)
	if err != nil {
		return nil, err
	}
	ts := make([]candidateTaskDTO, 0, len(tasks))
	for _, t := range tasks {
		ts = append(ts, candidateTaskDTO{Label: t.Label, Required: t.Required, Done: t.DoneAt != nil})
	}
	out["tasks"] = ts
	return out, nil
}

// PUT /me/applications/:id/onboarding: kandidat mengisi data karyawan (setelah menerima offer, lamaran aktif).
func (h *Handler) SaveMyOnboarding(c *gin.Context) {
	p := auth.Current(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound("Lamaran tidak ditemukan."))
		return
	}
	var req onboardingReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	ctx := c.Request.Context()
	var out sqlc.OnboardingProfile
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		app, err := q.LockApplication(ctx, id)
		if platform.IsNoRows(err) || (err == nil && app.CandidateUserID != p.UserID) {
			return platform.ErrNotFound("Lamaran tidak ditemukan.")
		}
		if err != nil {
			return err
		}
		if app.Status != "active" {
			return platform.ErrConflict("application_inactive", "Lamaran sudah tidak aktif.")
		}
		st, err := q.OpenOfferStatus(ctx, id)
		if err != nil {
			return err
		}
		if st != "accepted" && st != "signed" {
			return platform.ErrConflict("offer_not_accepted", "Data karyawan diisi setelah Anda menerima offer.")
		}
		cur, err := q.LockOnboardingProfile(ctx, id)
		exists := err == nil
		if err != nil && !platform.IsNoRows(err) {
			return err
		}
		if (exists && cur.Version != req.Version) || (!exists && req.Version != 0) {
			return platform.ErrConflict("stale_version", "Data sudah diubah di tempat lain. Muat ulang.")
		}
		if f := validateOnboarding(&req, exists && cur.BankAccountLast4 != ""); len(f) > 0 {
			return platform.ErrValidation(f)
		}
		sec := onboardingSecrets{}
		if exists && cur.SensitiveCiphertext != nil {
			pt, err := h.Keys.OpenValue(onboardingPurpose, cur.SensitiveCiphertext, cur.SensitiveNonce, int(*cur.KeyVersion), h.OrgID[:])
			if err != nil {
				return err
			}
			if err := json.Unmarshal(pt, &sec); err != nil {
				return err
			}
		}
		// Nilai kosong = tetap; nilai baru menggantikan.
		for _, kv := range []struct {
			in  string
			dst *string
		}{{req.BankAccount, &sec.BankAccount}, {req.BpjsTk, &sec.BpjsTk}, {req.BpjsKes, &sec.BpjsKes}, {req.Npwp, &sec.Npwp}} {
			if kv.in != "" {
				*kv.dst = kv.in
			}
		}
		pt, err := json.Marshal(sec)
		if err != nil {
			return err
		}
		ct, nonce, kv, err := h.Keys.SealValue(onboardingPurpose, pt, h.OrgID[:])
		if err != nil {
			return err
		}
		ver := int32(kv)
		out, err = q.UpsertOnboardingProfile(ctx, sqlc.UpsertOnboardingProfileParams{ApplicationID: id, OrgID: h.OrgID, BankName: req.BankName,
			BankAccountHolder: req.BankAccountHolder, BankAccountLast4: last4(sec.BankAccount), BpjsTkLast4: last4(sec.BpjsTk),
			BpjsKesLast4: last4(sec.BpjsKes), NpwpLast4: last4(sec.Npwp), SensitiveCiphertext: ct, SensitiveNonce: nonce, KeyVersion: &ver,
			UniformSize: req.UniformSize, ShoeSize: req.ShoeSize, EmergencyName: req.EmergencyName, EmergencyRelation: req.EmergencyRelation,
			EmergencyPhone: req.EmergencyPhone})
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "candidate", Action: "onboarding.profile_save",
			TargetType: "application", TargetID: id.String(), ScopeUnit: &app.UnitID, RequestID: platform.RequestID(c),
			Detail: map[string]any{"version": out.Version}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusOK, onboardingView(out))
}

func canOnboarding(p *auth.Principal, app sqlc.GetApplicationRow) (manage, reveal bool) {
	res := offerRes(app)
	return p.Can(auth.PermOnboardingManage, res), p.Can(auth.PermOnboardingReveal, res)
}

// GET /applications/:id/onboarding (onboarding.manage/reveal): data tersamar + tugas.
func (h *Handler) GetOnboarding(c *gin.Context) {
	app, p, ok := h.loadScopedApplication(c, auth.PermApplicationsRead)
	if !ok {
		return
	}
	manage, reveal := canOnboarding(p, app)
	if !manage && !reveal {
		platform.Fail(c, platform.ErrForbidden())
		return
	}
	ctx := c.Request.Context()
	var prof *onboardingProfileDTO
	row, err := h.Q.GetOnboardingProfile(ctx, app.ID)
	if err != nil && !platform.IsNoRows(err) {
		platform.Fail(c, err)
		return
	}
	if err == nil {
		d := onboardingView(row)
		prof = &d
	}
	tasks, err := h.Q.ListOnboardingTasks(ctx, app.ID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	st, err := h.Q.OpenOfferStatus(ctx, app.ID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusOK, gin.H{"profile": prof, "tasks": tasks, "offerStatus": st, "canManage": manage && app.Status == "active",
		"canReveal": reveal && prof != nil && prof.BankAccountLast4 != ""})
}

// POST /applications/:id/onboarding/reveal (onboarding.reveal): nomor lengkap untuk Payroll; alasan wajib + audit.
func (h *Handler) RevealOnboarding(c *gin.Context) {
	app, p, ok := h.loadScopedApplication(c, auth.PermOnboardingReveal)
	if !ok {
		return
	}
	var req revealReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if runeLen(reason) < 10 {
		platform.Fail(c, platform.ErrValidation(map[string]string{"reason": "Tuliskan alasan minimal 10 karakter."}))
		return
	}
	ctx := c.Request.Context()
	var sec onboardingSecrets
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		row, err := q.GetOnboardingProfile(ctx, app.ID)
		if platform.IsNoRows(err) || (err == nil && row.SensitiveCiphertext == nil) {
			return platform.ErrNotFound("Data karyawan belum diisi kandidat.")
		}
		if err != nil {
			return err
		}
		pt, err := h.Keys.OpenValue(onboardingPurpose, row.SensitiveCiphertext, row.SensitiveNonce, int(*row.KeyVersion), h.OrgID[:])
		if err != nil {
			return err
		}
		if err := json.Unmarshal(pt, &sec); err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "onboarding.reveal",
			TargetType: "application", TargetID: app.ID.String(), ScopeUnit: &app.UnitID, Reason: reason, RequestID: platform.RequestID(c)})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusOK, sec)
}

// POST /onboarding/tasks/:id (onboarding.manage): tandai tugas selesai/belum, catatan opsional.
func (h *Handler) SetOnboardingTask(c *gin.Context) {
	p := auth.Current(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound("Tugas tidak ditemukan."))
		return
	}
	var req struct {
		Done    bool   `json:"done"`
		Note    string `json:"note"`
		Version int32  `json:"version"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	note := strings.TrimSpace(req.Note)
	ctx := c.Request.Context()
	var out sqlc.OnboardingTask
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		t, err := q.LockOnboardingTask(ctx, id)
		if platform.IsNoRows(err) || (err == nil && t.OrgID != h.OrgID) {
			return platform.ErrNotFound("Tugas tidak ditemukan.")
		}
		if err != nil {
			return err
		}
		app, err := q.GetApplication(ctx, t.ApplicationID)
		if err != nil {
			return err
		}
		if !p.Can(auth.PermApplicationsRead, offerRes(app)) {
			return platform.ErrNotFound("Tugas tidak ditemukan.")
		}
		if !p.Can(auth.PermOnboardingManage, offerRes(app)) {
			return platform.ErrForbidden()
		}
		if app.Status != "active" {
			return platform.ErrConflict("application_inactive", "Lamaran sudah tidak aktif.")
		}
		if runeLen(note) > 500 {
			return platform.ErrValidation(map[string]string{"note": "Catatan maksimal 500 karakter."})
		}
		out, err = q.SetOnboardingTask(ctx, sqlc.SetOnboardingTaskParams{Done: req.Done, Actor: &p.UserID, Note: note, ID: id, ExpectedVersion: req.Version})
		if platform.IsNoRows(err) {
			return platform.ErrConflict("stale_version", "Tugas sudah diubah orang lain. Muat ulang.")
		}
		if err != nil {
			return err
		}
		action := "onboarding.task_done"
		if !req.Done {
			action = "onboarding.task_undone"
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: action,
			TargetType: "application", TargetID: app.ID.String(), ScopeUnit: &app.UnitID, RequestID: platform.RequestID(c),
			Detail: map[string]any{"taskId": id, "label": t.Label}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// ---- Master tugas onboarding

type taskTemplateReq struct {
	Track           string `json:"track"`
	Label           string `json:"label"`
	Description     string `json:"description"`
	Required        bool   `json:"required"`
	Active          *bool  `json:"active"`
	SortOrder       int32  `json:"sortOrder"`
	ExpectedVersion int32  `json:"expectedVersion"`
}

func (r *taskTemplateReq) normalize() map[string]string {
	r.Label, r.Description = strings.TrimSpace(r.Label), strings.TrimSpace(r.Description)
	f := map[string]string{}
	if r.Track != "" && !trackCodeRe.MatchString(r.Track) {
		f["track"] = "Track tidak dikenal (kosongkan untuk semua track)."
	}
	if n := runeLen(r.Label); n < 3 || n > 200 {
		f["label"] = "Nama tugas 3 sampai 200 karakter."
	}
	if runeLen(r.Description) > 500 {
		f["description"] = "Keterangan maksimal 500 karakter."
	}
	if r.SortOrder < 0 || r.SortOrder > 1000 {
		f["sortOrder"] = "Urutan 0 sampai 1000."
	}
	return f
}

// GET /onboarding/task-templates
func (h *Handler) ListTaskTemplates(c *gin.Context) {
	if p := auth.Current(c); !p.CanAny(auth.PermOffersTemplates) && !p.CanAny(auth.PermOnboardingManage) {
		platform.Fail(c, platform.ErrForbidden())
		return
	}
	rows, err := h.Q.ListOnboardingTaskTemplates(c.Request.Context(), h.OrgID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	tracks, err := platform.TrackCodes(c.Request.Context(), h.Q, h.OrgID, true)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": rows, "tracks": tracks, "canEdit": auth.Current(c).CanAny(auth.PermOffersTemplates)})
}

// POST /onboarding/task-templates (offers.templates). Track tidak dapat diubah sesudah dibuat.
func (h *Handler) CreateTaskTemplate(c *gin.Context) {
	p := auth.Current(c)
	var req taskTemplateReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	f := req.normalize()
	if req.Track != "" && f["track"] == "" {
		if ok, err := trackOK(c.Request.Context(), h.Q, h.OrgID, req.Track, true); err != nil {
			platform.Fail(c, err)
			return
		} else if !ok {
			f["track"] = "Pilih track yang aktif (kosongkan untuk semua track)."
		}
	}
	if len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	ctx := c.Request.Context()
	var out sqlc.OnboardingTaskTemplate
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		var err error
		out, err = q.InsertOnboardingTaskTemplate(ctx, sqlc.InsertOnboardingTaskTemplateParams{OrgID: h.OrgID, Track: req.Track, Label: req.Label,
			Description: req.Description, Required: req.Required, SortOrder: req.SortOrder, Actor: p.UserID})
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "onboarding.template_create",
			TargetType: "onboarding_task_template", TargetID: out.ID.String(), RequestID: platform.RequestID(c),
			Detail: map[string]any{"label": out.Label, "track": out.Track, "required": out.Required}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, out)
}

// PUT /onboarding/task-templates/:id (offers.templates): ubah atau nonaktifkan; tidak dihapus.
func (h *Handler) UpdateTaskTemplate(c *gin.Context) {
	p := auth.Current(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound("Tugas tidak ditemukan."))
		return
	}
	var req taskTemplateReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	ctx := c.Request.Context()
	var out sqlc.OnboardingTaskTemplate
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		cur, err := q.GetOnboardingTaskTemplate(ctx, sqlc.GetOnboardingTaskTemplateParams{ID: id, OrgID: h.OrgID})
		if platform.IsNoRows(err) {
			return platform.ErrNotFound("Tugas tidak ditemukan.")
		}
		if err != nil {
			return err
		}
		req.Track = cur.Track
		if f := req.normalize(); len(f) > 0 {
			return platform.ErrValidation(f)
		}
		active := cur.Active
		if req.Active != nil {
			active = *req.Active
		}
		out, err = q.UpdateOnboardingTaskTemplate(ctx, sqlc.UpdateOnboardingTaskTemplateParams{Label: req.Label, Description: req.Description,
			Required: req.Required, Active: active, SortOrder: req.SortOrder, Actor: p.UserID, ID: id, OrgID: h.OrgID, ExpectedVersion: req.ExpectedVersion})
		if platform.IsNoRows(err) {
			return platform.ErrConflict("stale_version", "Tugas sudah diubah orang lain. Muat ulang.")
		}
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "onboarding.template_update",
			TargetType: "onboarding_task_template", TargetID: id.String(), RequestID: platform.RequestID(c),
			Detail: map[string]any{"label": out.Label, "required": out.Required, "active": out.Active}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}
