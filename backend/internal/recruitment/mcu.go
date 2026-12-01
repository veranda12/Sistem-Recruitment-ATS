package recruitment

// Pekerjaan 2-5 (BRD tahap 4, 7, 8.5, M-4, UAT-22): klinik MCU, rujukan MCU per lamaran (surat rujukan untuk
// kandidat), dan hasil berupa status kelayakan kerja + ringkasan pembatasan. Data kesehatan hanya untuk pemegang
// mcu.read/mcu.manage dan setiap pembacaan rinciannya diaudit; diagnosis dan berkas hasil lab tidak disimpan.

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"ats/db/sqlc"
	"ats/internal/auth"
	"ats/internal/platform"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	TopicMcuScheduled = "mcu.scheduled"
	TopicMcuCancelled = "mcu.cancelled"
)

var (
	mcuKinds      = []string{"awal", "ulang"}
	mcuFitStatus  = []string{"fit", "fit_restricted", "unfit"}
	mcuDateLayout = "2006-01-02"
)

// ---- Klinik

type clinicReq struct {
	Name            string `json:"name"`
	Address         string `json:"address"`
	City            string `json:"city"`
	Phone           string `json:"phone"`
	Instructions    string `json:"instructions"`
	Active          *bool  `json:"active"`
	ExpectedVersion int32  `json:"expectedVersion"`
}

func (r *clinicReq) normalize() map[string]string {
	r.Name, r.Address, r.City = strings.TrimSpace(r.Name), strings.TrimSpace(r.Address), strings.TrimSpace(r.City)
	r.Phone, r.Instructions = strings.TrimSpace(r.Phone), strings.TrimSpace(r.Instructions)
	f := map[string]string{}
	if n := runeLen(r.Name); n < 3 || n > 150 {
		f["name"] = "Nama klinik 3 sampai 150 karakter."
	}
	if n := runeLen(r.Address); n < 5 || n > 500 {
		f["address"] = "Alamat 5 sampai 500 karakter."
	}
	if n := runeLen(r.City); n < 2 || n > 100 {
		f["city"] = "Kota 2 sampai 100 karakter."
	}
	if runeLen(r.Phone) > 30 {
		f["phone"] = "Telepon maksimal 30 karakter."
	}
	if runeLen(r.Instructions) > 2000 {
		f["instructions"] = "Instruksi maksimal 2000 karakter."
	}
	return f
}

// GET /mcu/clinics (?all=true menyertakan nonaktif; mcu.manage)
func (h *Handler) ListMcuClinics(c *gin.Context) {
	rows, err := h.Q.ListMcuClinics(c.Request.Context(), sqlc.ListMcuClinicsParams{OrgID: h.OrgID, IncludeInactive: c.Query("all") == "true"})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": rows})
}

// POST /mcu/clinics
func (h *Handler) CreateMcuClinic(c *gin.Context) {
	p := auth.Current(c)
	var req clinicReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	if f := req.normalize(); len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	ctx := c.Request.Context()
	var out sqlc.McuClinic
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		var err error
		out, err = q.InsertMcuClinic(ctx, sqlc.InsertMcuClinicParams{OrgID: h.OrgID, Name: req.Name, Address: req.Address, City: req.City,
			Phone: req.Phone, Instructions: req.Instructions, Actor: p.UserID})
		if platform.IsUniqueViolation(err, "mcu_clinics_org_name") {
			return platform.ErrValidation(map[string]string{"name": "Nama klinik sudah dipakai."})
		}
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "mcu.clinic_create",
			TargetType: "mcu_clinic", TargetID: out.ID.String(), RequestID: platform.RequestID(c), Detail: map[string]any{"name": out.Name}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, out)
}

// PUT /mcu/clinics/:id (termasuk menonaktifkan; klinik tidak dihapus agar rujukan lama tetap utuh)
func (h *Handler) UpdateMcuClinic(c *gin.Context) {
	p := auth.Current(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound(""))
		return
	}
	var req clinicReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	if f := req.normalize(); len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	ctx := c.Request.Context()
	var out sqlc.McuClinic
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		cur, err := q.GetMcuClinic(ctx, sqlc.GetMcuClinicParams{ID: id, OrgID: h.OrgID})
		if platform.IsNoRows(err) {
			return platform.ErrNotFound("Klinik tidak ditemukan.")
		}
		if err != nil {
			return err
		}
		active := cur.Active
		if req.Active != nil {
			active = *req.Active
		}
		out, err = q.UpdateMcuClinic(ctx, sqlc.UpdateMcuClinicParams{ID: id, OrgID: h.OrgID, Name: req.Name, Address: req.Address, City: req.City,
			Phone: req.Phone, Instructions: req.Instructions, Active: active, Actor: p.UserID, ExpectedVersion: req.ExpectedVersion})
		if platform.IsUniqueViolation(err, "mcu_clinics_org_name") {
			return platform.ErrValidation(map[string]string{"name": "Nama klinik sudah dipakai."})
		}
		if platform.IsNoRows(err) {
			return platform.ErrConflict("stale_version", "Klinik sudah diubah orang lain. Muat ulang.")
		}
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "mcu.clinic_update",
			TargetType: "mcu_clinic", TargetID: id.String(), RequestID: platform.RequestID(c), Detail: map[string]any{"name": out.Name, "active": out.Active}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// ---- Rujukan dan hasil

type referralReq struct {
	ClinicID           uuid.UUID `json:"clinicId"`
	Kind               string    `json:"kind"`
	ScheduledAt        time.Time `json:"scheduledAt"`
	Timezone           string    `json:"timezone"`
	ReferralValidUntil string    `json:"referralValidUntil"`
	Instructions       *string   `json:"instructions"`
}

// validateReferral: aturan murni rujukan (tanpa DB). now = jam saat ini.
func validateReferral(r referralReq, now time.Time) (time.Time, map[string]string) {
	f := map[string]string{}
	if !slices.Contains(mcuKinds, r.Kind) {
		f["kind"] = "Pilih jenis rujukan: awal atau ulang."
	}
	loc, err := time.LoadLocation(r.Timezone)
	if err != nil || r.Timezone == "" {
		f["timezone"] = "Zona waktu tidak dikenal (contoh Asia/Jakarta)."
		loc = time.UTC
	}
	if r.ScheduledAt.IsZero() || r.ScheduledAt.Before(now.Add(-5*time.Minute)) {
		f["scheduledAt"] = "Jadwal MCU harus di masa depan."
	}
	valid, err := time.Parse(mcuDateLayout, strings.TrimSpace(r.ReferralValidUntil))
	if err != nil {
		f["referralValidUntil"] = "Masa berlaku rujukan memakai format YYYY-MM-DD."
	} else {
		local := r.ScheduledAt.In(loc)
		day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
		if valid.Before(day) {
			f["referralValidUntil"] = "Masa berlaku rujukan tidak boleh sebelum tanggal jadwal."
		} else if valid.After(day.AddDate(0, 0, 90)) {
			f["referralValidUntil"] = "Masa berlaku rujukan paling lama 90 hari sejak jadwal."
		}
	}
	if r.Instructions != nil && runeLen(strings.TrimSpace(*r.Instructions)) > 2000 {
		f["instructions"] = "Instruksi maksimal 2000 karakter."
	}
	return valid, f
}

type resultReq struct {
	FitStatus          string `json:"fitStatus"`
	RestrictionSummary string `json:"restrictionSummary"`
	ExaminedOn         string `json:"examinedOn"`
	ResultValidUntil   string `json:"resultValidUntil"`
	AuthorizedRef      string `json:"authorizedRef"`
	Version            int32  `json:"version"`
}

// validateResult: aturan murni hasil MCU. today = tanggal hari ini (zona organisasi, 00:00 UTC seperti kolom date).
func validateResult(r *resultReq, today time.Time) (time.Time, *time.Time, map[string]string) {
	f := map[string]string{}
	r.RestrictionSummary, r.AuthorizedRef = strings.TrimSpace(r.RestrictionSummary), strings.TrimSpace(r.AuthorizedRef)
	if !slices.Contains(mcuFitStatus, r.FitStatus) {
		f["fitStatus"] = "Pilih status kelayakan: fit, fit dengan pembatasan, atau tidak fit."
	}
	n := runeLen(r.RestrictionSummary)
	switch {
	case n > 500:
		f["restrictionSummary"] = "Ringkasan pembatasan maksimal 500 karakter."
	case r.FitStatus == "fit_restricted" && n < 5:
		f["restrictionSummary"] = "Fit dengan pembatasan wajib menyebut pembatasannya (tanpa diagnosis)."
	case r.FitStatus == "fit" && n > 0:
		f["restrictionSummary"] = "Hasil fit tidak memuat pembatasan; pilih fit dengan pembatasan bila ada."
	}
	if n := runeLen(r.AuthorizedRef); n < 3 || n > 100 {
		f["authorizedRef"] = "Nomor surat hasil dari klinik 3 sampai 100 karakter."
	}
	exam, err := time.Parse(mcuDateLayout, strings.TrimSpace(r.ExaminedOn))
	if err != nil {
		f["examinedOn"] = "Tanggal pemeriksaan memakai format YYYY-MM-DD."
	} else if exam.After(today) {
		f["examinedOn"] = "Tanggal pemeriksaan tidak boleh di masa depan."
	}
	var until *time.Time
	if s := strings.TrimSpace(r.ResultValidUntil); s != "" {
		u, err := time.Parse(mcuDateLayout, s)
		switch {
		case err != nil:
			f["resultValidUntil"] = "Masa berlaku hasil memakai format YYYY-MM-DD."
		case f["examinedOn"] == "" && u.Before(exam):
			f["resultValidUntil"] = "Masa berlaku hasil tidak boleh sebelum tanggal pemeriksaan."
		default:
			until = &u
		}
	}
	return exam, until, f
}

func canManageMcu(p *auth.Principal, app sqlc.GetApplicationRow) bool {
	return p.Can(auth.PermMcuManage, auth.Resource{Unit: app.UnitID, Job: &app.JobID})
}

func canReadMcu(p *auth.Principal, app sqlc.GetApplicationRow) bool {
	res := auth.Resource{Unit: app.UnitID, Job: &app.JobID}
	return p.Can(auth.PermMcuRead, res) || p.Can(auth.PermMcuManage, res)
}

// POST /applications/:id/mcu: buat rujukan MCU (mcu.manage). Satu rujukan terjadwal per lamaran.
func (h *Handler) CreateMcuReferral(c *gin.Context) {
	app, p, ok := h.loadScopedApplication(c, auth.PermMcuManage)
	if !ok {
		return
	}
	var req referralReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	valid, f := validateReferral(req, time.Now())
	if len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	ctx := c.Request.Context()
	var out sqlc.McuReferral
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		a, err := q.LockApplication(ctx, app.ID)
		if err != nil {
			return err
		}
		if a.Status != "active" {
			return platform.ErrConflict("application_inactive", "Lamaran sudah tidak aktif.")
		}
		cl, err := q.GetMcuClinic(ctx, sqlc.GetMcuClinicParams{ID: req.ClinicID, OrgID: h.OrgID})
		if platform.IsNoRows(err) || (err == nil && !cl.Active) {
			return platform.ErrValidation(map[string]string{"clinicId": "Pilih klinik MCU yang aktif."})
		}
		if err != nil {
			return err
		}
		instr := cl.Instructions
		if req.Instructions != nil {
			instr = strings.TrimSpace(*req.Instructions)
		}
		out, err = q.InsertMcuReferral(ctx, sqlc.InsertMcuReferralParams{OrgID: h.OrgID, ApplicationID: app.ID, ClinicID: cl.ID, ClinicName: cl.Name,
			ClinicAddress: cl.Address, ClinicCity: cl.City, ClinicPhone: cl.Phone, Kind: req.Kind, ScheduledAt: req.ScheduledAt, Timezone: req.Timezone,
			ReferralValidUntil: valid, Instructions: instr, CreatedBy: p.UserID})
		if platform.IsUniqueViolation(err, "mcu_referrals_one_scheduled") {
			return platform.ErrConflict("mcu_scheduled", "Lamaran ini masih punya rujukan MCU terjadwal. Batalkan dulu untuk menjadwalkan ulang.")
		}
		if err != nil {
			return err
		}
		if _, err := platform.Enqueue(ctx, q, h.OrgID, TopicMcuScheduled, "mcu_referral", out.ID.String(), gin.H{"applicationId": app.ID,
			"when": whenLabel(req.ScheduledAt, req.Timezone)}); err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "mcu.schedule",
			TargetType: "application", TargetID: app.ID.String(), ScopeUnit: &app.UnitID, RequestID: platform.RequestID(c),
			Detail: map[string]any{"referralId": out.ID, "clinic": cl.Name, "kind": req.Kind, "scheduledAt": req.ScheduledAt}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, out)
}

// GET /applications/:id/mcu: rincian rujukan + hasil (data kesehatan). mcu.read/mcu.manage dalam scope; setiap akses
// dicatat di audit (BRD 7, UAT-22). Tanpa izin = 403, di luar scope lamaran = 404.
func (h *Handler) ListMcu(c *gin.Context) {
	app, p, ok := h.loadScopedApplication(c, auth.PermApplicationsRead)
	if !ok {
		return
	}
	if !canReadMcu(p, app) {
		platform.Fail(c, platform.ErrForbidden())
		return
	}
	ctx := c.Request.Context()
	rows, err := h.Q.ListMcuReferrals(ctx, app.ID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	if err := platform.WriteAudit(ctx, h.Q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "mcu.view",
		TargetType: "application", TargetID: app.ID.String(), ScopeUnit: &app.UnitID, RequestID: platform.RequestID(c),
		Detail: map[string]any{"records": len(rows)}}); err != nil {
		platform.Fail(c, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusOK, gin.H{"items": rows, "canManage": canManageMcu(p, app)})
}

// lockScopedReferral: rujukan dalam scope lamaran principal dengan izin mcu.manage.
func (h *Handler) lockScopedReferral(c *gin.Context, q *sqlc.Queries) (sqlc.McuReferral, sqlc.GetApplicationRow, error) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return sqlc.McuReferral{}, sqlc.GetApplicationRow{}, platform.ErrNotFound("Rujukan MCU tidak ditemukan.")
	}
	ctx := c.Request.Context()
	m, err := q.LockMcuReferral(ctx, id)
	if platform.IsNoRows(err) || (err == nil && m.OrgID != h.OrgID) {
		return m, sqlc.GetApplicationRow{}, platform.ErrNotFound("Rujukan MCU tidak ditemukan.")
	}
	if err != nil {
		return m, sqlc.GetApplicationRow{}, err
	}
	app, err := q.GetApplication(ctx, m.ApplicationID)
	if err != nil {
		return m, app, err
	}
	p := auth.Current(c)
	if !p.Can(auth.PermApplicationsRead, auth.Resource{Unit: app.UnitID, Job: &app.JobID}) {
		return m, app, platform.ErrNotFound("Rujukan MCU tidak ditemukan.")
	}
	if !canManageMcu(p, app) {
		return m, app, platform.ErrForbidden()
	}
	return m, app, nil
}

// POST /mcu/:id/result: catat hasil (mcu.manage). Detail audit tanpa status kelayakan (data kesehatan).
func (h *Handler) RecordMcuResult(c *gin.Context) {
	p := auth.Current(c)
	var req resultReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	ctx := c.Request.Context()
	var out sqlc.McuReferral
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		m, app, err := h.lockScopedReferral(c, q)
		if err != nil {
			return err
		}
		if m.Status != "scheduled" {
			return platform.ErrConflict("invalid_status", "Hasil hanya dapat dicatat untuk rujukan yang masih terjadwal.")
		}
		if m.Version != req.Version {
			return platform.ErrConflict("stale_version", "Rujukan sudah diubah orang lain. Muat ulang.")
		}
		today, err := hariIniOrganisasi(ctx, q, h.OrgID)
		if err != nil {
			return err
		}
		exam, until, f := validateResult(&req, today)
		if len(f) > 0 {
			return platform.ErrValidation(f)
		}
		out, err = q.RecordMcuResult(ctx, sqlc.RecordMcuResultParams{ID: m.ID, FitStatus: &req.FitStatus, RestrictionSummary: req.RestrictionSummary,
			ExaminedOn: &exam, ResultValidUntil: until, AuthorizedRef: req.AuthorizedRef, RecordedBy: &p.UserID, ExpectedVersion: req.Version})
		if platform.IsNoRows(err) {
			return platform.ErrConflict("stale_version", "Rujukan sudah diubah orang lain. Muat ulang.")
		}
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "mcu.result_record",
			TargetType: "application", TargetID: app.ID.String(), ScopeUnit: &app.UnitID, RequestID: platform.RequestID(c),
			Detail: map[string]any{"referralId": m.ID}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusOK, out)
}

// POST /mcu/:id/cancel: batalkan rujukan terjadwal (mcu.manage), alasan wajib; kandidat diberi tahu.
func (h *Handler) CancelMcuReferral(c *gin.Context) {
	p := auth.Current(c)
	var req struct {
		Reason  string `json:"reason"`
		Version int32  `json:"version"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	reason := strings.TrimSpace(req.Reason)
	ctx := c.Request.Context()
	var out sqlc.McuReferral
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		m, app, err := h.lockScopedReferral(c, q)
		if err != nil {
			return err
		}
		if m.Status != "scheduled" {
			return platform.ErrConflict("invalid_status", "Rujukan ini sudah selesai atau dibatalkan.")
		}
		if n := runeLen(reason); n < 5 || n > 500 {
			return platform.ErrValidation(map[string]string{"reason": "Alasan pembatalan 5 sampai 500 karakter."})
		}
		out, err = q.CancelMcuReferral(ctx, sqlc.CancelMcuReferralParams{ID: m.ID, Reason: reason, ExpectedVersion: req.Version})
		if platform.IsNoRows(err) {
			return platform.ErrConflict("stale_version", "Rujukan sudah diubah orang lain. Muat ulang.")
		}
		if err != nil {
			return err
		}
		if _, err := platform.Enqueue(ctx, q, h.OrgID, TopicMcuCancelled, "mcu_referral", m.ID.String(), gin.H{"applicationId": app.ID,
			"when": whenLabel(m.ScheduledAt, m.Timezone)}); err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "mcu.cancel",
			TargetType: "application", TargetID: app.ID.String(), ScopeUnit: &app.UnitID, Reason: reason, RequestID: platform.RequestID(c),
			Detail: map[string]any{"referralId": m.ID}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// mcuSummaryDTO: ringkasan MCU di detail lamaran staf, tanpa data kesehatan.
type mcuSummaryDTO struct {
	Scheduled int        `json:"scheduled"`
	Completed int        `json:"completed"`
	NextAt    *time.Time `json:"nextAt"`
	GateOK    bool       `json:"gateOk"`
	AtStage   bool       `json:"atStage"`
	CanManage bool       `json:"canManage"`
	CanRead   bool       `json:"canRead"`
}

func mcuSummary(ctx context.Context, q *sqlc.Queries, p *auth.Principal, app sqlc.GetApplicationRow) (mcuSummaryDTO, error) {
	s, err := q.McuSummary(ctx, app.ID)
	if err != nil {
		return mcuSummaryDTO{}, err
	}
	d := mcuSummaryDTO{Scheduled: int(s.Scheduled), Completed: int(s.Completed), GateOK: s.GateOk, AtStage: app.StageType == "mcu",
		CanManage: canManageMcu(p, app), CanRead: canReadMcu(p, app)}
	if t, ok := s.NextAt.(time.Time); ok {
		d.NextAt = &t
	}
	return d, nil
}
