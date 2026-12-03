// Package recruitment: lowongan, akun dan profil kandidat, lamaran, snapshot, dan tindakan staf atas lamaran.
package recruitment

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"ats/db/sqlc"
	"ats/internal/auth"
	"ats/internal/identity"
	"ats/internal/platform"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	Pool  *pgxpool.Pool
	Q     *sqlc.Queries
	OrgID uuid.UUID
	Keys  identity.Keys
	Cache *PublicCache
	// Docs memuat daftar dokumen kandidat (diisi composition root agar recruitment tidak bergantung ke documents).
	Docs func(context.Context, uuid.UUID) ([]sqlc.ListOwnerDocumentsRow, error)
}

var employmentTypes = []string{"full_time", "contract", "internship", "part_time"}

type publicJobDTO struct {
	ID             uuid.UUID  `json:"id"`
	Slug           string     `json:"slug"`
	Title          string     `json:"title"`
	EmploymentType string     `json:"employmentType"`
	PublishedAt    *time.Time `json:"publishedAt"`
	Track          string     `json:"track"`
	ClosesAt       *time.Time `json:"closesAt"`
	Unit           codeName   `json:"unit"`
	Location       location   `json:"location"`
}

type codeName struct {
	Code string `json:"code"`
	Name string `json:"name"`
}
type location struct {
	Code string `json:"code"`
	Name string `json:"name"`
	City string `json:"city"`
}

// GET /org: profil perusahaan, brand, master filter untuk portal publik.
func (h *Handler) PublicOrg(c *gin.Context) {
	ctx := c.Request.Context()
	if b, ok := h.Cache.Get(ctx, "org"); ok {
		c.Header("Cache-Control", "public, max-age=30")
		c.Data(http.StatusOK, "application/json; charset=utf-8", b)
		return
	}
	org, err := h.Q.GetOrganization(ctx, h.OrgID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	units, err := h.Q.ListUnits(ctx, h.OrgID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	locs, err := h.Q.ListLocations(ctx, h.OrgID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	us := []codeName{}
	for _, u := range units {
		if u.Active {
			us = append(us, codeName{u.Code, u.Name})
		}
	}
	ls := []location{}
	for _, l := range locs {
		if l.Active {
			ls = append(ls, location{l.Code, l.Name, l.City})
		}
	}
	body, _ := json.Marshal(gin.H{"name": org.Name, "timezone": org.Timezone, "profile": json.RawMessage(org.Profile),
		"brand": json.RawMessage(org.Brand), "units": us, "locations": ls})
	h.Cache.Set(ctx, "org", body)
	c.Header("Cache-Control", "public, max-age=30")
	c.Data(http.StatusOK, "application/json; charset=utf-8", body)
}

type cursor struct {
	T  time.Time `json:"t"`
	ID uuid.UUID `json:"i"`
}

func encodeCursor(t time.Time, id uuid.UUID) string {
	b, _ := json.Marshal(cursor{t, id})
	return base64.RawURLEncoding.EncodeToString(b)
}

func decodeCursor(s string) (*cursor, error) {
	if s == "" {
		return nil, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, platform.ErrBadRequest("Parameter halaman tidak valid.")
	}
	var c cursor
	if err := json.Unmarshal(b, &c); err != nil || c.ID == uuid.Nil {
		return nil, platform.ErrBadRequest("Parameter halaman tidak valid.")
	}
	return &c, nil
}

func pageSize(c *gin.Context, def, max int) (int32, error) {
	s := c.Query("limit")
	if s == "" {
		return int32(def), nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > max {
		return 0, platform.ErrValidation(map[string]string{"limit": "Jumlah per halaman 1 sampai " + strconv.Itoa(max) + "."})
	}
	return int32(n), nil
}

func optStr(c *gin.Context, k string) *string {
	v := strings.TrimSpace(c.Query(k))
	if v == "" {
		return nil
	}
	return &v
}

// GET /jobs: hanya status published. Filter allowlist: unit, location, type, q. Keyset pagination.
func (h *Handler) ListPublicJobs(c *gin.Context) {
	ctx := c.Request.Context()
	size, err := pageSize(c, 20, 50)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	cur, err := decodeCursor(c.Query("cursor"))
	if err != nil {
		platform.Fail(c, err)
		return
	}
	et := optStr(c, "type")
	if et != nil && !slices.Contains(employmentTypes, *et) {
		platform.Fail(c, platform.ErrValidation(map[string]string{"type": "Jenis kerja tidak dikenal."}))
		return
	}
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
	q := optStr(c, "q")
	if q != nil && len(*q) > 100 {
		platform.Fail(c, platform.ErrValidation(map[string]string{"q": "Kata kunci maksimal 100 karakter."}))
		return
	}
	cacheKey := "jobs:" + c.Request.URL.RawQuery
	if b, ok := h.Cache.Get(ctx, cacheKey); ok {
		c.Data(http.StatusOK, "application/json; charset=utf-8", b)
		return
	}
	p := sqlc.ListPublicJobsParams{OrgID: h.OrgID, UnitCode: optStr(c, "unit"), LocationCode: optStr(c, "location"),
		EmploymentType: et, Track: track, Q: q, PageSize: size + 1}
	if cur != nil {
		p.CursorPublishedAt, p.CursorID = &cur.T, &cur.ID
	}
	rows, err := h.Q.ListPublicJobs(ctx, p)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	items := make([]publicJobDTO, 0, len(rows))
	var next *string
	for i, r := range rows {
		if i == int(size) {
			last := rows[i-1]
			s := encodeCursor(*last.PublishedAt, last.ID)
			next = &s
			break
		}
		items = append(items, publicJobDTO{ID: r.ID, Slug: r.Slug, Title: r.Title, EmploymentType: r.EmploymentType, Track: r.Track,
			PublishedAt: r.PublishedAt, ClosesAt: r.ClosesAt, Unit: codeName{r.UnitCode, r.UnitName},
			Location: location{r.LocationCode, r.LocationName, r.City}})
	}
	body, _ := json.Marshal(gin.H{"items": items, "nextCursor": next})
	h.Cache.Set(ctx, cacheKey, body)
	c.Data(http.StatusOK, "application/json; charset=utf-8", body)
}

// GET /jobs/:slug. Draft = 404. Lowongan tutup tetap tampil dengan status jelas agar tautan lama tidak membingungkan.
func (h *Handler) GetPublicJob(c *gin.Context) {
	j, err := h.Q.GetJobBySlug(c.Request.Context(), sqlc.GetJobBySlugParams{OrgID: h.OrgID, Slug: c.Param("slug")})
	if platform.IsNoRows(err) || (err == nil && j.Status == "draft") {
		platform.Fail(c, platform.ErrNotFound("Lowongan tidak ditemukan."))
		return
	}
	if err != nil {
		platform.Fail(c, err)
		return
	}
	open := j.Status == "published" && (j.ClosesAt == nil || j.ClosesAt.After(time.Now()))
	ann, err := h.Q.ListJobAnnouncements(c.Request.Context(), sqlc.ListJobAnnouncementsParams{OrgID: h.OrgID, TargetJobID: &j.ID})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"id": j.ID, "slug": j.Slug, "title": j.Title, "employmentType": j.EmploymentType, "track": j.Track,
		"description": j.Description, "requirements": j.Requirements, "publishedAt": j.PublishedAt, "closesAt": j.ClosesAt,
		"status": j.Status, "acceptingApplications": open, "minEducation": j.MinEducation, "minGpa": j.MinGpa,
		"unit": codeName{j.UnitCode, j.UnitName}, "location": location{j.LocationCode, j.LocationName, j.City}, "announcements": ann,
	})
}

// ---- Staf: lowongan ----

func (h *Handler) ListStaffJobs(c *gin.Context) {
	p := auth.Current(c)
	s := p.Scope(auth.PermJobsRead)
	rows, err := h.Q.ListStaffJobs(c.Request.Context(), sqlc.ListStaffJobsParams{OrgID: h.OrgID, OrgWide: s.OrgWide, UnitIds: s.Units, JobIds: s.Jobs})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": rows})
}

type jobReq struct {
	UnitCode       string     `json:"unitCode"`
	LocationCode   string     `json:"locationCode"`
	WorkflowKey    string     `json:"workflowKey"`
	Title          string     `json:"title"`
	Slug           string     `json:"slug"`
	EmploymentType string     `json:"employmentType"`
	Description    string     `json:"description"`
	Requirements   string     `json:"requirements"`
	ClosesAt       *time.Time `json:"closesAt"`
	Version        int32      `json:"version"`
	RequisitionID  *uuid.UUID `json:"requisitionId"`
	Track          string     `json:"track"`
	Quota          int32      `json:"quota"`
	MinEducation   *string    `json:"minEducation"`
	MinGPA         *float64   `json:"minGpa"`
}

var slugRe = regexp.MustCompile(`^[a-z0-9-]{3,120}$`)

func (r jobReq) validate(create bool) map[string]string {
	f := map[string]string{}
	if l := len(strings.TrimSpace(r.Title)); l < 3 || l > 200 {
		f["title"] = "Judul wajib 3 sampai 200 karakter."
	}
	if create && !slugRe.MatchString(r.Slug) {
		f["slug"] = "Slug hanya huruf kecil, angka, dan tanda hubung (3 sampai 120)."
	}
	if !slices.Contains(employmentTypes, r.EmploymentType) {
		f["employmentType"] = "Pilih jenis kerja."
	}
	if len(r.Description) > 20000 || len(r.Requirements) > 20000 {
		f["description"] = "Deskripsi terlalu panjang."
	}
	if r.ClosesAt != nil && r.ClosesAt.Before(time.Now()) {
		f["closesAt"] = "Batas lamaran harus di masa depan."
	}
	if r.Quota < 1 {
		f["quota"] = "Kuota minimal 1."
	}
	if r.Track != "" && !trackCodeRe.MatchString(r.Track) {
		f["track"] = msgTrackPick
	}
	if r.MinEducation != nil && !slices.Contains(minEducations, *r.MinEducation) {
		f["minEducation"] = "Pilih jenjang minimum: SMA_SMK, D3, S1_D4, atau S2."
	}
	if r.MinGPA != nil {
		if *r.MinGPA < 0 || *r.MinGPA > 4 {
			f["minGpa"] = "IPK minimum 0 sampai 4."
		} else if r.MinEducation == nil {
			f["minGpa"] = "Isi jenjang minimum bila IPK minimum diisi."
		}
	}
	return f
}

func (h *Handler) unitByCode(c *gin.Context, code string) (*sqlc.Unit, error) {
	units, err := h.Q.ListUnits(c.Request.Context(), h.OrgID)
	if err != nil {
		return nil, err
	}
	for _, u := range units {
		if u.Code == code && u.Active {
			return &u, nil
		}
	}
	return nil, nil
}

func (h *Handler) locationByCode(c *gin.Context, code string) (*sqlc.Location, error) {
	locs, err := h.Q.ListLocations(c.Request.Context(), h.OrgID)
	if err != nil {
		return nil, err
	}
	for _, l := range locs {
		if l.Code == code && l.Active {
			return &l, nil
		}
	}
	return nil, nil
}

// POST /staff/jobs
func (h *Handler) CreateJob(c *gin.Context) {
	p := auth.Current(c)
	var req jobReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	f := req.validate(true)
	unit, err := h.unitByCode(c, req.UnitCode)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	if unit == nil {
		f["unitCode"] = "Pilih unit."
	}
	loc, err := h.locationByCode(c, req.LocationCode)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	if loc == nil {
		f["locationCode"] = "Pilih lokasi."
	}
	ctx := c.Request.Context()
	wf, err := h.Q.GetWorkflowByKey(ctx, sqlc.GetWorkflowByKeyParams{OrgID: h.OrgID, Key: req.WorkflowKey})
	if platform.IsNoRows(err) || (err == nil && wf.ActiveVersionID == nil) {
		f["workflowKey"] = "Pilih workflow yang sudah diterbitkan."
	} else if err != nil {
		platform.Fail(c, err)
		return
	}
	if req.RequisitionID == nil && req.Track == "" {
		f["track"] = "Pilih track lowongan."
	}
	if len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	if !p.Can(auth.PermJobsManage, auth.Resource{Unit: unit.ID}) {
		platform.Fail(c, platform.ErrForbidden())
		return
	}
	var job sqlc.JobOpening
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		var err error
		// Track: lowongan dari requisition mewarisi track-nya bila kosong dan wajib sama bila diisi. Kuota dihitung di transaksi
		// yang mengunci requisition, sehingga pembuatan lowongan paralel pada satu requisition berurutan.
		track := req.Track
		if req.RequisitionID != nil {
			r, err := kunciRequisition(ctx, q, h.OrgID, unit.ID, *req.RequisitionID)
			if err != nil {
				return err
			}
			if track == "" {
				track = r.Track
			} else if track != r.Track {
				return platform.ErrValidation(map[string]string{"track": "Track lowongan harus sama dengan track permintaan tenaga kerja (" + r.Track + ")."})
			}
			if err := cekKuotaRequisition(ctx, q, h.OrgID, r, req.Quota, nil); err != nil {
				return err
			}
		}
		// Aturan track dari master (2-9): track aktif, workflow sesuai, dan pendidikan minimal track (MT: S1/D4, BRD 3.3),
		// juga bila track diwarisi dari requisition.
		tr, err := q.GetTrack(ctx, sqlc.GetTrackParams{OrgID: h.OrgID, Code: track})
		if platform.IsNoRows(err) || (err == nil && !tr.Active) {
			return platform.ErrValidation(map[string]string{"track": msgTrackPick})
		}
		if err != nil {
			return err
		}
		if msg := workflowTidakCocok(wf, tr); msg != "" {
			return platform.ErrValidation(map[string]string{"workflowKey": msg})
		}
		if tr.MinEducation != nil && (req.MinEducation == nil || minEducationRank[*req.MinEducation] < minEducationRank[*tr.MinEducation]) {
			return platform.ErrValidation(map[string]string{"minEducation": fmt.Sprintf("Lowongan track %s wajib syarat pendidikan minimal %s.", tr.Code, minEducationLabel[*tr.MinEducation])})
		}
		job, err = q.CreateJob(ctx, sqlc.CreateJobParams{OrgID: h.OrgID, RequisitionID: req.RequisitionID, UnitID: unit.ID, LocationID: loc.ID, WorkflowID: wf.ID,
			Slug: req.Slug, Title: strings.TrimSpace(req.Title), EmploymentType: req.EmploymentType, Description: req.Description,
			Requirements: req.Requirements, ClosesAt: req.ClosesAt, CreatedBy: p.UserID, Track: track, Quota: req.Quota,
			MinEducation: req.MinEducation, MinGpa: req.MinGPA})
		if platform.IsUniqueViolation(err, "job_openings_org_id_slug_key") {
			return platform.ErrValidation(map[string]string{"slug": "Slug sudah dipakai lowongan lain."})
		}
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff",
			Action: "job.create", TargetType: "job", TargetID: job.ID.String(), ScopeUnit: &unit.ID, RequestID: platform.RequestID(c),
			Detail: map[string]any{"track": track, "quota": req.Quota, "requisitionId": req.RequisitionID, "minEducation": req.MinEducation, "minGpa": req.MinGPA}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, job)
}

// kunciRequisition mengunci requisition lowongan dan memeriksa organisasi, status disetujui, dan unit yang sama.
// Dipakai pembuatan lowongan dan ubah kuota agar aturannya sama. Harus dipanggil di dalam transaksi.
func kunciRequisition(ctx context.Context, q *sqlc.Queries, orgID, unitID, reqID uuid.UUID) (sqlc.Requisition, error) {
	r, err := q.LockRequisition(ctx, reqID)
	if platform.IsNoRows(err) || (err == nil && (r.OrgID != orgID || r.Status != "approved" || r.UnitID != unitID)) {
		return r, platform.ErrValidation(map[string]string{"requisitionId": "Permintaan tenaga kerja harus sudah disetujui dan berada di unit yang sama."})
	}
	return r, err
}

// workflowTidakCocok mengembalikan alasan bila workflow tidak boleh dipakai lowongan ber-track itu, atau "" bila boleh.
// Workflow ber-track hanya untuk track yang sama; track dengan requires_track_workflow (MT_S1_D4: tes PC dan tiga
// interview, BRD 3.3, 8.3) wajib memakai workflow ber-track itu. Workflow umum (track NULL) boleh untuk track lain.
func workflowTidakCocok(wf sqlc.Workflow, t sqlc.Track) string {
	if wf.Track != nil && *wf.Track != t.Code {
		return fmt.Sprintf("Workflow %q khusus track %s, sedangkan track lowongan %s.", wf.Key, *wf.Track, t.Code)
	}
	if wf.Track == nil && t.RequiresTrackWorkflow {
		return fmt.Sprintf("Lowongan track %s wajib memakai workflow khusus track %s.", t.Code, t.Code)
	}
	return ""
}

// syaratTerbit: lowongan hanya terbit bila terhubung ke permintaan tenaga kerja yang disetujui di unit yang sama
// (BRD 3.1) dan workflow-nya sesuai track. Lowongan lama yang dibuat sebelum aturan ini juga diperiksa.
// Urutan kunci sama dengan ubah kuota: lowongan lalu requisition.
func syaratTerbit(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID, j sqlc.JobOpening) error {
	if j.RequisitionID == nil {
		return platform.ErrConflict("requisition_required", "Lowongan harus terhubung ke permintaan tenaga kerja yang disetujui sebelum diterbitkan.")
	}
	if _, err := kunciRequisition(ctx, q, orgID, j.UnitID, *j.RequisitionID); err != nil {
		var ae *platform.APIError
		if errors.As(err, &ae) {
			return platform.ErrConflict("requisition_required", "Permintaan tenaga kerja lowongan ini belum disetujui atau berada di unit lain.")
		}
		return err
	}
	wf, err := q.GetWorkflow(ctx, j.WorkflowID)
	if err != nil {
		return err
	}
	tr, err := q.GetTrack(ctx, sqlc.GetTrackParams{OrgID: orgID, Code: j.Track})
	if err != nil {
		return err
	}
	if !tr.Active {
		return platform.ErrConflict("track_inactive", "Track lowongan ini sudah dinonaktifkan. Pilih track yang aktif sebelum menerbitkan.")
	}
	if msg := workflowTidakCocok(wf, tr); msg != "" {
		return platform.ErrConflict("workflow_track_mismatch", msg)
	}
	return nil
}

// cekKuotaRequisition memastikan total kuota lowongan draft dan published dalam requisition, ditambah kuota baru,
// tidak melebihi headcount. excludeID dilewati saat kuota lowongan itu sendiri diubah. Dipanggil setelah kunciRequisition.
func cekKuotaRequisition(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID, r sqlc.Requisition, kuota int32, excludeID *uuid.UUID) error {
	total, err := q.SumActiveJobQuota(ctx, sqlc.SumActiveJobQuotaParams{OrgID: orgID, RequisitionID: &r.ID, ExcludeID: excludeID})
	if err != nil {
		return err
	}
	if total+int64(kuota) > int64(r.Headcount) {
		return platform.ErrValidation(map[string]string{"quota": fmt.Sprintf("Total kuota lowongan aktif %d ditambah %d melebihi kebutuhan %d.", total, kuota, r.Headcount)})
	}
	return nil
}

// PATCH /staff/jobs/:id: hanya kuota, dengan expectedVersion. Lowongan closed ditolak. Total kuota lowongan aktif
// dalam satu requisition tidak boleh melebihi headcount; pengecekan di transaksi yang mengunci requisition.
func (h *Handler) UpdateJobQuota(c *gin.Context) {
	p := auth.Current(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound(""))
		return
	}
	var req struct {
		ExpectedVersion int32 `json:"expectedVersion"`
		Quota           int32 `json:"quota"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	if req.Quota < 1 {
		platform.Fail(c, platform.ErrValidation(map[string]string{"quota": "Kuota minimal 1."}))
		return
	}
	ctx := c.Request.Context()
	var out sqlc.JobOpening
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
			return platform.ErrValidation(map[string]string{"status": "Lowongan yang sudah ditutup tidak dapat diubah kuotanya."})
		}
		if j.Quota == req.Quota {
			// Kuota tidak berubah: tidak menaikkan versi dan tidak menulis audit.
			out = j
			return nil
		}
		if j.RequisitionID != nil {
			r, err := kunciRequisition(ctx, q, h.OrgID, j.UnitID, *j.RequisitionID)
			if err != nil {
				return err
			}
			if err := cekKuotaRequisition(ctx, q, h.OrgID, r, req.Quota, &j.ID); err != nil {
				return err
			}
		}
		out, err = q.UpdateJobQuota(ctx, sqlc.UpdateJobQuotaParams{ID: id, Quota: req.Quota, ExpectedVersion: req.ExpectedVersion})
		if platform.IsNoRows(err) {
			return platform.ErrConflict("stale_version", "Lowongan sudah diubah orang lain. Muat ulang.")
		}
		if err != nil {
			return err
		}
		if j.Status == "published" {
			// Pekerjaan 2-4: perubahan kuota lowongan tayang berversi dan dikabarkan ke hiring manager PTK.
			if err := recordJobVersion(ctx, q, h.OrgID, out, "quota", map[string]fieldChange{"quota": {j.Quota, req.Quota}}, "", 0, p.UserID); err != nil {
				return err
			}
			if err := notifyQuotaChange(ctx, q, h.OrgID, out, j.Quota, req.Quota, p.UserID); err != nil {
				return err
			}
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "job.quota_update",
			TargetType: "job", TargetID: id.String(), ScopeUnit: &j.UnitID, RequestID: platform.RequestID(c),
			Detail: map[string]any{"track": j.Track, "quotaFrom": j.Quota, "quotaTo": req.Quota}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

type statusReq struct {
	Version int32  `json:"version"`
	Reason  string `json:"reason"`
}

// POST /staff/jobs/:id/publish dan /close. FOR UPDATE membuat close menunggu apply yang sedang memegang FOR SHARE.
func (h *Handler) SetJobStatus(status string) gin.HandlerFunc {
	return func(c *gin.Context) {
		p := auth.Current(c)
		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			platform.Fail(c, platform.ErrNotFound(""))
			return
		}
		var req statusReq
		if err := platform.BindJSON(c, &req); err != nil {
			platform.Fail(c, err)
			return
		}
		ctx := c.Request.Context()
		var out sqlc.JobOpening
		err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
			q := h.Q.WithTx(tx)
			j, err := q.LockJobForUpdate(ctx, id)
			if platform.IsNoRows(err) {
				return platform.ErrNotFound("Lowongan tidak ditemukan.")
			}
			if err != nil {
				return err
			}
			if !p.Can(auth.PermJobsPublish, auth.Resource{Unit: j.UnitID, Job: &j.ID}) {
				return platform.ErrForbidden()
			}
			if (status == "published" && j.Status == "closed") || j.Status == status {
				return platform.ErrConflict("invalid_status", "Status lowongan tidak dapat diubah ke status tersebut.")
			}
			if status == "published" {
				if err := syaratTerbit(ctx, q, h.OrgID, j); err != nil {
					return err
				}
			}
			out, err = q.SetJobStatus(ctx, sqlc.SetJobStatusParams{ID: id, Status: status, ExpectedVersion: req.Version})
			if platform.IsNoRows(err) {
				return platform.ErrConflict("stale_version", "Lowongan sudah diubah orang lain. Muat ulang.")
			}
			if err != nil {
				return err
			}
			return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff",
				Action: "job." + status, TargetType: "job", TargetID: id.String(), ScopeUnit: &j.UnitID, Reason: req.Reason, RequestID: platform.RequestID(c)})
		})
		if err != nil {
			platform.Fail(c, err)
			return
		}
		h.Cache.Invalidate(ctx)
		c.JSON(http.StatusOK, out)
	}
}
