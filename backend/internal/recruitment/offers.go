package recruitment

// Pekerjaan 2-6 (BRD 2.4, Bab 3 tahap 5, 3.5, 7.8/K-07, 8.5, UAT-07): template Offering Letter/PKWT/PKWTT berversi
// dan offer per lamaran. Dokumen offer dirender saat dibuat lalu dibekukan; NIK tidak ikut tersimpan (placeholder
// {{nik}} diisi saat dibuka: lengkap untuk kandidat sendiri, tersamar untuk staf kecuali reveal beralasan). Offer wajib
// disetujui orang lain sebelum terbit. Kandidat mengonfirmasi secara elektronik (bukan TTE); HR mencatat kontrak yang
// ditandatangani basah.

import (
	"context"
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
)

const (
	TopicOfferIssued    = "offer.issued"
	TopicOfferWithdrawn = "offer.withdrawn"
)

var (
	contractKinds        = []string{"offering_letter", "pkwt", "pkwtt"}
	contractPlaceholders = []string{"nomor", "tanggal", "organisasi", "nama", "nik", "alamat", "jabatan", "departemen", "lokasi",
		"program", "jenis_kontrak", "lama_kontrak", "tanggal_bergabung", "tanggal_berakhir", "ketentuan", "batas_jawaban"}
	// ContractPlaceholderLabels: penjelasan placeholder di editor template.
	ContractPlaceholderLabels = map[string]string{
		"nomor": "Nomor offer (OL/tahun/urut)", "tanggal": "Tanggal dokumen dibuat", "organisasi": "Nama perusahaan",
		"nama": "Nama lengkap kandidat", "nik": "NIK lengkap (diisi saat dokumen dibuka, tidak disimpan di dokumen)",
		"alamat": "Alamat kandidat dari profil", "jabatan": "Judul lowongan", "departemen": "Unit/departemen",
		"lokasi": "Lokasi kerja", "program": "Track/program (Operator, Staff, MT)", "jenis_kontrak": "PKWT atau PKWTT",
		"lama_kontrak": "Lama kontrak PKWT (bulan)", "tanggal_bergabung": "Tanggal mulai bekerja",
		"tanggal_berakhir": "Tanggal berakhir PKWT", "ketentuan": "Ketentuan yang disetujui (gaji, fasilitas, grade)",
		"batas_jawaban": "Batas waktu kandidat menjawab offer",
	}
	// contractRequired: placeholder wajib per jenis template (BRD 8.5: validasi placeholder).
	contractRequired = map[string][]string{
		"offering_letter": {"nama", "jabatan", "tanggal_bergabung", "ketentuan", "batas_jawaban"},
		"pkwt":            {"nama", "nik", "alamat", "jabatan", "departemen", "tanggal_bergabung", "lama_kontrak", "tanggal_berakhir", "ketentuan"},
		"pkwtt":           {"nama", "nik", "alamat", "jabatan", "departemen", "tanggal_bergabung", "ketentuan"},
	}
	// contractForbidden: placeholder yang tidak bermakna untuk jenis tertentu.
	contractForbidden = map[string][]string{"pkwtt": {"lama_kontrak", "tanggal_berakhir"}}
	contractKindLabel = map[string]string{"offering_letter": "Offering Letter", "pkwt": "PKWT", "pkwtt": "PKWTT"}
	contractTypeLabel = map[string]string{"pkwt": "PKWT (Perjanjian Kerja Waktu Tertentu)", "pkwtt": "PKWTT (Perjanjian Kerja Waktu Tidak Tertentu)"}
	contractPHRe      = regexp.MustCompile(`\{\{\s*([a-z_]+)\s*\}\}`)
	monthsID          = []string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
	// ContractSampleVars: data fiktif untuk pratinjau template.
	ContractSampleVars = map[string]string{
		"nomor": "OL/2027/0001", "tanggal": "4 Januari 2027", "organisasi": "PT Contoh Sejahtera", "nama": "Nadia Pratama",
		"nik": "3201************", "alamat": "Jl. Contoh Raya No. 1, Karawang", "jabatan": "Operator Produksi",
		"departemen": "Operasional Pabrik", "lokasi": "Pabrik Karawang (Karawang)", "program": "Operator / Umum",
		"jenis_kontrak": contractTypeLabel["pkwt"], "lama_kontrak": "12 bulan", "tanggal_bergabung": "1 Februari 2027",
		"tanggal_berakhir": "31 Januari 2028", "ketentuan": "Gaji pokok sesuai grade 2A; tunjangan transport; BPJS.",
		"batas_jawaban": "15 Januari 2027",
	}
)

const nikToken = "{{nik}}"

// dateID memformat tanggal (kolom date) sebagai "2 Januari 2027".
func dateID(t time.Time) string {
	return strconv.Itoa(t.Day()) + " " + monthsID[t.Month()-1] + " " + strconv.Itoa(t.Year())
}

func placeholdersOf(body string) []string {
	out := []string{}
	for _, m := range contractPHRe.FindAllStringSubmatch(body, -1) {
		if !slices.Contains(out, m[1]) {
			out = append(out, m[1])
		}
	}
	return out
}

// validateContractTemplate: aturan murni draf template.
func validateContractTemplate(kind, track, title, body, note string) map[string]string {
	f := map[string]string{}
	if !slices.Contains(contractKinds, kind) {
		f["kind"] = "Pilih jenis template: Offering Letter, PKWT, atau PKWTT."
	}
	if track != "" && !trackCodeRe.MatchString(track) {
		f["track"] = "Track tidak dikenal (kosongkan untuk semua track)."
	}
	if n := runeLen(title); n < 3 || n > 200 {
		f["title"] = "Judul 3 sampai 200 karakter."
	}
	if runeLen(note) > 500 {
		f["note"] = "Catatan perubahan maksimal 500 karakter."
	}
	switch n := runeLen(body); {
	case n == 0:
		f["body"] = "Isi template wajib diisi."
	case n > 20000:
		f["body"] = "Isi template maksimal 20000 karakter."
	}
	if f["body"] != "" || f["kind"] != "" {
		return f
	}
	used := placeholdersOf(body)
	for _, ph := range used {
		if !slices.Contains(contractPlaceholders, ph) {
			f["body"] = "Placeholder {{" + ph + "}} tidak dikenal. Gunakan salah satu yang tersedia."
			return f
		}
		if slices.Contains(contractForbidden[kind], ph) {
			f["body"] = "Placeholder {{" + ph + "}} tidak berlaku untuk " + contractKindLabel[kind] + "."
			return f
		}
	}
	for _, r := range contractRequired[kind] {
		if !slices.Contains(used, r) {
			f["body"] = "Placeholder {{" + r + "}} wajib ada pada " + contractKindLabel[kind] + " (" + ContractPlaceholderLabels[r] + ")."
			return f
		}
	}
	return f
}

// renderContract mengganti placeholder dengan nilai. {{nik}} sengaja dibiarkan (bentuk baku) agar NIK tidak tersimpan;
// nilai lain dibersihkan dari "{{" supaya isian kandidat/HR tidak dapat membentuk placeholder baru.
func renderContract(body string, vars map[string]string) string {
	return contractPHRe.ReplaceAllStringFunc(body, func(m string) string {
		key := contractPHRe.FindStringSubmatch(m)[1]
		if key == "nik" {
			return nikToken
		}
		return strings.ReplaceAll(vars[key], "{{", "{ {")
	})
}

// missingValues: placeholder yang dipakai template tetapi nilainya kosong (mis. alamat belum diisi di profil).
func missingValues(body string, vars map[string]string) []string {
	out := []string{}
	for _, ph := range placeholdersOf(body) {
		if ph != "nik" && strings.TrimSpace(vars[ph]) == "" {
			out = append(out, ph)
		}
	}
	return out
}

func fillNIK(body, nik string) string { return strings.ReplaceAll(body, nikToken, nik) }

// ---- Template kontrak

type contractDraftReq struct {
	Kind            string `json:"kind"`
	Track           string `json:"track"`
	Title           string `json:"title"`
	Body            string `json:"body"`
	Note            string `json:"note"`
	ExpectedVersion int32  `json:"expectedVersion"` // 0 = draf baru
}

// GET /offer-templates: draf, semua versi terbit, katalog placeholder.
func (h *Handler) ListContractTemplates(c *gin.Context) {
	p := auth.Current(c)
	if !p.CanAny(auth.PermOffersTemplates) && !p.CanAny(auth.PermOffersPublish) {
		platform.Fail(c, platform.ErrForbidden())
		return
	}
	ctx := c.Request.Context()
	drafts, err := h.Q.ListContractTemplateDrafts(ctx, h.OrgID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	versions, err := h.Q.ListContractTemplates(ctx, h.OrgID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	type ph struct {
		Key   string `json:"key"`
		Label string `json:"label"`
	}
	phs := make([]ph, 0, len(contractPlaceholders))
	for _, k := range contractPlaceholders {
		phs = append(phs, ph{k, ContractPlaceholderLabels[k]})
	}
	tracks, err := platform.TrackCodes(c.Request.Context(), h.Q, h.OrgID, true)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"drafts": drafts, "versions": versions, "placeholders": phs, "required": contractRequired,
		"tracks": tracks, "canEdit": p.CanAny(auth.PermOffersTemplates), "canPublish": p.CanAny(auth.PermOffersPublish), "me": p.UserID})
}

// PUT /offer-templates/draft (offers.templates)
func (h *Handler) SaveContractDraft(c *gin.Context) {
	p := auth.Current(c)
	var req contractDraftReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	req.Title, req.Note = strings.TrimSpace(req.Title), strings.TrimSpace(req.Note)
	f := validateContractTemplate(req.Kind, req.Track, req.Title, req.Body, req.Note)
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
	var out sqlc.ContractTemplateDraft
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		var err error
		if req.ExpectedVersion == 0 {
			out, err = q.InsertContractTemplateDraft(ctx, sqlc.InsertContractTemplateDraftParams{OrgID: h.OrgID, Kind: req.Kind, Track: req.Track,
				Title: req.Title, Body: req.Body, Note: req.Note, UpdatedBy: p.UserID})
			if platform.IsUniqueViolation(err, "contract_template_drafts_pkey") {
				return platform.ErrConflict("stale_version", "Draf ini sudah dibuat orang lain. Muat ulang.")
			}
		} else {
			out, err = q.UpdateContractTemplateDraft(ctx, sqlc.UpdateContractTemplateDraftParams{OrgID: h.OrgID, Kind: req.Kind, Track: req.Track,
				Title: req.Title, Body: req.Body, Note: req.Note, UpdatedBy: p.UserID, ExpectedVersion: req.ExpectedVersion})
			if platform.IsNoRows(err) {
				return platform.ErrConflict("stale_version", "Draf sudah diubah orang lain. Muat ulang.")
			}
		}
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "offer.template_draft",
			TargetType: "contract_template", TargetID: req.Kind + ":" + req.Track, RequestID: platform.RequestID(c),
			Detail: map[string]any{"kind": req.Kind, "track": req.Track, "draftVersion": out.Version}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// POST /offer-templates/publish (offers.templates_publish): salin draf menjadi versi immutable. Penerbit wajib berbeda
// dari penyunting draf terakhir (empat mata; juga dijaga CHECK database).
func (h *Handler) PublishContractTemplate(c *gin.Context) {
	p := auth.Current(c)
	var req struct {
		Kind         string `json:"kind"`
		Track        string `json:"track"`
		DraftVersion int32  `json:"draftVersion"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	ctx := c.Request.Context()
	var out sqlc.ContractTemplate
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		d, err := q.LockContractTemplateDraft(ctx, sqlc.LockContractTemplateDraftParams{OrgID: h.OrgID, Kind: req.Kind, Track: req.Track})
		if platform.IsNoRows(err) {
			return platform.ErrNotFound("Draf template tidak ditemukan.")
		}
		if err != nil {
			return err
		}
		if d.Version != req.DraftVersion {
			return platform.ErrConflict("stale_version", "Draf sudah diubah sejak Anda membukanya. Periksa ulang sebelum menerbitkan.")
		}
		if d.UpdatedBy == p.UserID {
			return platform.ErrConflict("same_author", "Template harus diterbitkan oleh orang lain selain penyunting draf terakhir.")
		}
		if f := validateContractTemplate(d.Kind, d.Track, d.Title, d.Body, d.Note); len(f) > 0 {
			return platform.ErrValidation(f)
		}
		latest, err := q.LatestContractTemplateVersion(ctx, sqlc.LatestContractTemplateVersionParams{OrgID: h.OrgID, Kind: d.Kind, Track: d.Track})
		if err != nil {
			return err
		}
		out, err = q.InsertContractTemplate(ctx, sqlc.InsertContractTemplateParams{OrgID: h.OrgID, Kind: d.Kind, Track: d.Track, Version: latest + 1,
			Title: d.Title, Body: d.Body, Note: d.Note, DraftedBy: d.UpdatedBy, PublishedBy: p.UserID})
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "offer.template_publish",
			TargetType: "contract_template", TargetID: out.ID.String(), RequestID: platform.RequestID(c),
			Detail: map[string]any{"kind": d.Kind, "track": d.Track, "version": out.Version, "draftedBy": d.UpdatedBy.String()}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, out)
}

// POST /offer-templates/preview: render dengan data fiktif + hasil validasi (tanpa menyimpan).
func (h *Handler) PreviewContractTemplate(c *gin.Context) {
	if p := auth.Current(c); !p.CanAny(auth.PermOffersTemplates) && !p.CanAny(auth.PermOffersPublish) {
		platform.Fail(c, platform.ErrForbidden())
		return
	}
	var req contractDraftReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	title := req.Title
	if strings.TrimSpace(title) == "" {
		title = "Pratinjau"
	}
	f := validateContractTemplate(req.Kind, req.Track, title, req.Body, "")
	c.JSON(http.StatusOK, gin.H{"rendered": fillNIK(renderContract(req.Body, ContractSampleVars), ContractSampleVars["nik"]), "fieldErrors": f})
}

// ---- Offer

type offerReq struct {
	ContractType   string `json:"contractType"`
	ContractMonths *int32 `json:"contractMonths"`
	JoinDate       string `json:"joinDate"`
	RespondBy      string `json:"respondBy"`
	Terms          string `json:"terms"`
}

// validateOffer: aturan murni isian offer. today = tanggal organisasi (00:00 UTC seperti kolom date).
func validateOffer(r *offerReq, today time.Time) (join, respond time.Time, end *time.Time, f map[string]string) {
	f = map[string]string{}
	r.Terms = strings.TrimSpace(r.Terms)
	switch r.ContractType {
	case "pkwt":
		if r.ContractMonths == nil || *r.ContractMonths < 1 || *r.ContractMonths > 60 {
			f["contractMonths"] = "Lama kontrak PKWT 1 sampai 60 bulan."
		}
	case "pkwtt":
		if r.ContractMonths != nil {
			f["contractMonths"] = "PKWTT tidak memiliki lama kontrak."
		}
	default:
		f["contractType"] = "Pilih jenis kontrak: PKWT atau PKWTT."
	}
	if n := runeLen(r.Terms); n < 5 || n > 2000 {
		f["terms"] = "Ketentuan yang disetujui 5 sampai 2000 karakter."
	}
	join, err := time.Parse(mcuDateLayout, strings.TrimSpace(r.JoinDate))
	switch {
	case err != nil:
		f["joinDate"] = "Tanggal bergabung memakai format YYYY-MM-DD."
	case join.Before(today):
		f["joinDate"] = "Tanggal bergabung tidak boleh di masa lalu."
	case join.After(today.AddDate(1, 0, 0)):
		f["joinDate"] = "Tanggal bergabung paling lama satu tahun dari hari ini."
	}
	respond, err = time.Parse(mcuDateLayout, strings.TrimSpace(r.RespondBy))
	switch {
	case err != nil:
		f["respondBy"] = "Batas jawaban memakai format YYYY-MM-DD."
	case respond.Before(today):
		f["respondBy"] = "Batas jawaban tidak boleh di masa lalu."
	case f["joinDate"] == "" && respond.After(join):
		f["respondBy"] = "Batas jawaban paling lambat tanggal bergabung."
	}
	if len(f) == 0 && r.ContractType == "pkwt" {
		e := join.AddDate(0, int(*r.ContractMonths), -1)
		end = &e
	}
	return join, respond, end, f
}

func offerRes(app sqlc.GetApplicationRow) auth.Resource {
	return auth.Resource{Unit: app.UnitID, Job: &app.JobID}
}

func canManageOffer(p *auth.Principal, app sqlc.GetApplicationRow) bool {
	return p.Can(auth.PermOffersManage, offerRes(app))
}

func canApproveOffer(p *auth.Principal, app sqlc.GetApplicationRow) bool {
	return p.Can(auth.PermOffersApprove, offerRes(app))
}

// offerVars menyusun nilai placeholder dari konteks lamaran dan isian offer.
func offerVars(x sqlc.OfferContextRow, number string, today time.Time, req offerReq, join, respond time.Time, end *time.Time) map[string]string {
	name := strings.TrimSpace(x.CandidateFullName)
	if name == "" {
		name = x.CandidateDisplayName
	}
	addr := strings.TrimSpace(x.CandidateAddress)
	if addr != "" && strings.TrimSpace(x.CandidateCity) != "" {
		addr += ", " + strings.TrimSpace(x.CandidateCity)
	}
	v := map[string]string{
		"nomor": number, "tanggal": dateID(today), "organisasi": x.OrgName, "nama": name, "alamat": addr,
		"jabatan": x.JobTitle, "departemen": x.UnitName, "lokasi": x.LocationName + " (" + x.LocationCity + ")",
		"program": x.TrackProgramLabel, "jenis_kontrak": contractTypeLabel[req.ContractType],
		"tanggal_bergabung": dateID(join), "ketentuan": req.Terms, "batas_jawaban": dateID(respond),
	}
	if req.ContractMonths != nil {
		v["lama_kontrak"] = strconv.Itoa(int(*req.ContractMonths)) + " bulan"
	}
	if end != nil {
		v["tanggal_berakhir"] = dateID(*end)
	}
	return v
}

var placeholderHuman = map[string]string{"alamat": "alamat kandidat di profil", "nama": "nama kandidat"}

// POST /applications/:id/offers (offers.manage): render dokumen dari template terbit, status menunggu persetujuan.
func (h *Handler) CreateOffer(c *gin.Context) {
	app, p, ok := h.loadScopedApplication(c, auth.PermOffersManage)
	if !ok {
		return
	}
	var req offerReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	ctx := c.Request.Context()
	var out sqlc.Offer
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		a, err := q.LockApplication(ctx, app.ID)
		if err != nil {
			return err
		}
		if a.Status != "active" {
			return platform.ErrConflict("application_inactive", "Lamaran sudah tidak aktif.")
		}
		today, err := hariIniOrganisasi(ctx, q, h.OrgID)
		if err != nil {
			return err
		}
		join, respond, end, f := validateOffer(&req, today)
		if len(f) > 0 {
			return platform.ErrValidation(f)
		}
		x, err := q.OfferContext(ctx, app.ID)
		if err != nil {
			return err
		}
		letter, err := q.ResolveContractTemplate(ctx, sqlc.ResolveContractTemplateParams{OrgID: h.OrgID, Kind: "offering_letter", Track: x.Track})
		if platform.IsNoRows(err) {
			return platform.ErrConflict("template_missing", "Belum ada template Offering Letter yang terbit. Terbitkan di menu Template kontrak.")
		}
		if err != nil {
			return err
		}
		contract, err := q.ResolveContractTemplate(ctx, sqlc.ResolveContractTemplateParams{OrgID: h.OrgID, Kind: req.ContractType, Track: x.Track})
		if platform.IsNoRows(err) {
			return platform.ErrConflict("template_missing", "Belum ada template "+contractKindLabel[req.ContractType]+" yang terbit. Terbitkan di menu Template kontrak.")
		}
		if err != nil {
			return err
		}
		number, err := q.NextOfferNumber(ctx, h.OrgID)
		if err != nil {
			return err
		}
		vars := offerVars(x, number, today, req, join, respond, end)
		if miss := missingValues(letter.Body+"\n"+contract.Body, vars); len(miss) > 0 {
			names := []string{}
			for _, m := range miss {
				if n, ok := placeholderHuman[m]; ok {
					names = append(names, n)
				} else {
					names = append(names, ContractPlaceholderLabels[m])
				}
			}
			return platform.ErrConflict("profile_incomplete", "Data untuk dokumen belum lengkap: "+strings.Join(names, ", ")+".")
		}
		out, err = q.InsertOffer(ctx, sqlc.InsertOfferParams{OrgID: h.OrgID, ApplicationID: app.ID, Number: number, ContractType: req.ContractType,
			ContractMonths: req.ContractMonths, JoinDate: join, EndDate: end, RespondBy: respond, Terms: req.Terms,
			LetterTemplateID: letter.ID, ContractTemplateID: contract.ID, LetterBody: renderContract(letter.Body, vars),
			ContractBody: renderContract(contract.Body, vars), CreatedBy: p.UserID})
		if platform.IsUniqueViolation(err, "offers_one_open") {
			return platform.ErrConflict("offer_open", "Lamaran ini masih punya offer yang berjalan. Tarik dulu untuk membuat offer baru.")
		}
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "offer.create",
			TargetType: "application", TargetID: app.ID.String(), ScopeUnit: &app.UnitID, RequestID: platform.RequestID(c),
			Detail: map[string]any{"offerId": out.ID, "number": out.Number, "contractType": out.ContractType,
				"letterTemplate": letter.Version, "contractTemplate": contract.Version}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": out.ID, "number": out.Number, "status": out.Status, "version": out.Version})
}

type offerDTO struct {
	sqlc.ListOffersRow
	Expired    bool `json:"expired"`
	CanApprove bool `json:"canApprove"`
	CanManage  bool `json:"canManage"`
}

// nikFor membuka NIK kandidat; kosong bila identitas belum ada.
func (h *Handler) nikFor(ctx context.Context, q *sqlc.Queries, candidate uuid.UUID) (nik, last4 string, err error) {
	id, err := q.GetCandidateIdentity(ctx, candidate)
	if platform.IsNoRows(err) {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	nik, err = h.Keys.Open(id.NikCiphertext, id.NikNonce, int(id.KeyVersion), h.OrgID[:])
	return nik, id.NikLast4, err
}

// maskedNIKFor: NIK tersamar untuk tampilan staf tanpa membuka ciphertext.
func maskedNIKFor(ctx context.Context, q *sqlc.Queries, candidate uuid.UUID) (string, error) {
	id, err := q.GetCandidateIdentity(ctx, candidate)
	if platform.IsNoRows(err) {
		return "(NIK belum tercatat)", nil
	}
	if err != nil {
		return "", err
	}
	return identity.Mask(id.NikLast4), nil
}

// GET /applications/:id/offers: rincian offer (ketentuan + dokumen dengan NIK tersamar) untuk offers.manage/approve.
func (h *Handler) ListOffers(c *gin.Context) {
	app, p, ok := h.loadScopedApplication(c, auth.PermApplicationsRead)
	if !ok {
		return
	}
	if !canManageOffer(p, app) && !canApproveOffer(p, app) {
		platform.Fail(c, platform.ErrForbidden())
		return
	}
	ctx := c.Request.Context()
	rows, err := h.Q.ListOffers(ctx, app.ID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	masked, err := maskedNIKFor(ctx, h.Q, app.CandidateUserID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	today, err := hariIniOrganisasi(ctx, h.Q, h.OrgID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	items := make([]offerDTO, 0, len(rows))
	for _, r := range rows {
		r.LetterBody, r.ContractBody = fillNIK(r.LetterBody, masked), fillNIK(r.ContractBody, masked)
		items = append(items, offerDTO{ListOffersRow: r, Expired: r.Status == "issued" && r.RespondBy.Before(today),
			CanApprove: r.Status == "pending_approval" && canApproveOffer(p, app) && r.CreatedBy != p.UserID,
			CanManage:  canManageOffer(p, app)})
	}
	x, err := h.Q.OfferContext(ctx, app.ID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusOK, gin.H{"items": items, "canManage": canManageOffer(p, app), "canRevealNik": p.Can(auth.PermIdentityReveal, offerRes(app)),
		"defaults": offerDefaults(x)})
}

// offerDefaults: isian awal form offer dari PTK lowongan (BRD 2.4: jenis dan lama kontrak mengikuti PTK).
func offerDefaults(x sqlc.OfferContextRow) gin.H {
	ctype := map[string]string{"contract": "pkwt", "full_time": "pkwtt"}[x.PtkEmploymentType]
	if ctype == "" {
		ctype = map[string]string{"contract": "pkwt", "full_time": "pkwtt"}[x.EmploymentType]
	}
	d := gin.H{"contractType": ctype, "contractMonths": nil, "joinDate": "", "ptkNumber": x.PtkNumber}
	if ctype == "pkwt" {
		d["contractMonths"] = x.PtkContractMonths
	}
	if x.PtkTargetJoinDate != nil {
		d["joinDate"] = x.PtkTargetJoinDate.Format(mcuDateLayout)
	}
	return d
}

// lockScopedOffer: offer dalam scope lamaran principal. need = izin yang wajib (403 bila tidak punya).
func (h *Handler) lockScopedOffer(c *gin.Context, q *sqlc.Queries, need ...string) (sqlc.Offer, sqlc.GetApplicationRow, error) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return sqlc.Offer{}, sqlc.GetApplicationRow{}, platform.ErrNotFound("Offer tidak ditemukan.")
	}
	ctx := c.Request.Context()
	o, err := q.LockOffer(ctx, id)
	if platform.IsNoRows(err) || (err == nil && o.OrgID != h.OrgID) {
		return o, sqlc.GetApplicationRow{}, platform.ErrNotFound("Offer tidak ditemukan.")
	}
	if err != nil {
		return o, sqlc.GetApplicationRow{}, err
	}
	app, err := q.GetApplication(ctx, o.ApplicationID)
	if err != nil {
		return o, app, err
	}
	p := auth.Current(c)
	if !p.Can(auth.PermApplicationsRead, offerRes(app)) {
		return o, app, platform.ErrNotFound("Offer tidak ditemukan.")
	}
	for _, perm := range need {
		if p.Can(perm, offerRes(app)) {
			return o, app, nil
		}
	}
	return o, app, platform.ErrForbidden()
}

func staleOffer() error {
	return platform.ErrConflict("stale_version", "Offer sudah diubah orang lain. Muat ulang.")
}

// POST /offers/:id/decision (offers.approve): setujui = terbit ke kandidat (email), tolak = catatan wajib.
func (h *Handler) DecideOffer(c *gin.Context) {
	p := auth.Current(c)
	var req struct {
		Decision string `json:"decision"` // approve | reject
		Note     string `json:"note"`
		Version  int32  `json:"version"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	note := strings.TrimSpace(req.Note)
	ctx := c.Request.Context()
	var out sqlc.Offer
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		o, app, err := h.lockScopedOffer(c, q, auth.PermOffersApprove)
		if err != nil {
			return err
		}
		if o.Status != "pending_approval" {
			return platform.ErrConflict("invalid_status", "Offer ini sudah diputus atau ditarik.")
		}
		if o.Version != req.Version {
			return staleOffer()
		}
		if o.CreatedBy == p.UserID {
			return platform.ErrConflict("same_approver", "Offer harus disetujui orang lain selain pembuatnya.")
		}
		status := ""
		switch req.Decision {
		case "approve":
			status = "issued"
			if runeLen(note) > 500 {
				return platform.ErrValidation(map[string]string{"note": "Catatan maksimal 500 karakter."})
			}
			if app.Status != "active" {
				return platform.ErrConflict("application_inactive", "Lamaran sudah tidak aktif.")
			}
		case "reject":
			status = "rejected"
			if n := runeLen(note); n < 5 || n > 500 {
				return platform.ErrValidation(map[string]string{"note": "Alasan menolak offer 5 sampai 500 karakter."})
			}
		default:
			return platform.ErrValidation(map[string]string{"decision": "Pilih setujui atau tolak."})
		}
		out, err = q.DecideOffer(ctx, sqlc.DecideOfferParams{Status: status, DecidedBy: &p.UserID, Note: note, ID: o.ID, ExpectedVersion: req.Version})
		if platform.IsNoRows(err) {
			return staleOffer()
		}
		if err != nil {
			return err
		}
		if status == "issued" {
			if _, err := platform.Enqueue(ctx, q, h.OrgID, TopicOfferIssued, "offer", o.ID.String(), gin.H{"applicationId": app.ID,
				"when": dateID(o.RespondBy)}); err != nil {
				return err
			}
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "offer." + req.Decision,
			TargetType: "application", TargetID: app.ID.String(), ScopeUnit: &app.UnitID, Reason: note, RequestID: platform.RequestID(c),
			Detail: map[string]any{"offerId": o.ID, "number": o.Number}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": out.ID, "status": out.Status, "version": out.Version})
}

// POST /offers/:id/withdraw (offers.manage): tarik offer yang belum ditandatangani; kandidat diberi tahu bila sudah terbit.
func (h *Handler) WithdrawOffer(c *gin.Context) {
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
	var out sqlc.Offer
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		o, app, err := h.lockScopedOffer(c, q, auth.PermOffersManage)
		if err != nil {
			return err
		}
		if !slices.Contains([]string{"pending_approval", "issued", "accepted"}, o.Status) {
			return platform.ErrConflict("invalid_status", "Offer yang sudah ditandatangani, ditolak, atau ditarik tidak dapat ditarik.")
		}
		if n := runeLen(reason); n < 5 || n > 500 {
			return platform.ErrValidation(map[string]string{"reason": "Alasan menarik offer 5 sampai 500 karakter."})
		}
		out, err = q.WithdrawOffer(ctx, sqlc.WithdrawOfferParams{ID: o.ID, Reason: reason, WithdrawnBy: &p.UserID, ExpectedVersion: req.Version})
		if platform.IsNoRows(err) {
			return staleOffer()
		}
		if err != nil {
			return err
		}
		if o.Status != "pending_approval" {
			if _, err := platform.Enqueue(ctx, q, h.OrgID, TopicOfferWithdrawn, "offer", o.ID.String(), gin.H{"applicationId": app.ID}); err != nil {
				return err
			}
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "offer.withdraw",
			TargetType: "application", TargetID: app.ID.String(), ScopeUnit: &app.UnitID, Reason: reason, RequestID: platform.RequestID(c),
			Detail: map[string]any{"offerId": o.ID, "number": o.Number, "from": o.Status}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": out.ID, "status": out.Status, "version": out.Version})
}

// POST /offers/:id/signature (offers.manage): catat kontrak bertanda tangan basah yang diterima HR (K-07).
func (h *Handler) SignOffer(c *gin.Context) {
	p := auth.Current(c)
	var req struct {
		SignedOn  string `json:"signedOn"`
		SignedRef string `json:"signedRef"`
		Version   int32  `json:"version"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	ref := strings.TrimSpace(req.SignedRef)
	ctx := c.Request.Context()
	var out sqlc.Offer
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		o, app, err := h.lockScopedOffer(c, q, auth.PermOffersManage)
		if err != nil {
			return err
		}
		if o.Status != "accepted" {
			return platform.ErrConflict("invalid_status", "Tanda tangan hanya dicatat untuk offer yang sudah diterima kandidat.")
		}
		today, err := hariIniOrganisasi(ctx, q, h.OrgID)
		if err != nil {
			return err
		}
		f := map[string]string{}
		on, err := time.Parse(mcuDateLayout, strings.TrimSpace(req.SignedOn))
		switch {
		case err != nil:
			f["signedOn"] = "Tanggal tanda tangan memakai format YYYY-MM-DD."
		case on.After(today):
			f["signedOn"] = "Tanggal tanda tangan tidak boleh di masa depan."
		}
		if n := runeLen(ref); n < 3 || n > 100 {
			f["signedRef"] = "Nomor arsip kontrak 3 sampai 100 karakter."
		}
		if len(f) > 0 {
			return platform.ErrValidation(f)
		}
		out, err = q.SignOffer(ctx, sqlc.SignOfferParams{ID: o.ID, SignedOn: &on, SignedRef: ref, RecordedBy: &p.UserID, ExpectedVersion: req.Version})
		if platform.IsNoRows(err) {
			return staleOffer()
		}
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "offer.sign",
			TargetType: "application", TargetID: app.ID.String(), ScopeUnit: &app.UnitID, RequestID: platform.RequestID(c),
			Detail: map[string]any{"offerId": o.ID, "number": o.Number, "signedOn": req.SignedOn}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": out.ID, "status": out.Status, "version": out.Version})
}

// POST /offers/:id/reveal (identity.reveal + offers.manage/approve): dokumen dengan NIK lengkap untuk dicetak HR;
// alasan wajib dan tercatat sebagai identity.reveal.
func (h *Handler) RevealOfferDocuments(c *gin.Context) {
	p := auth.Current(c)
	var req revealReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	reason := strings.TrimSpace(req.Reason)
	ctx := c.Request.Context()
	var letter, contract string
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		o, app, err := h.lockScopedOffer(c, q, auth.PermOffersManage, auth.PermOffersApprove)
		if err != nil {
			return err
		}
		if !p.Can(auth.PermIdentityReveal, offerRes(app)) {
			return platform.ErrForbidden()
		}
		if runeLen(reason) < 10 {
			return platform.ErrValidation(map[string]string{"reason": "Tuliskan alasan minimal 10 karakter."})
		}
		nik, _, err := h.nikFor(ctx, q, app.CandidateUserID)
		if err != nil {
			return err
		}
		if nik == "" {
			return platform.ErrNotFound("Identitas kandidat belum tersedia.")
		}
		letter, contract = fillNIK(o.LetterBody, nik), fillNIK(o.ContractBody, nik)
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff",
			Action: "identity.reveal", TargetType: "candidate", TargetID: app.CandidateUserID.String(), ScopeUnit: &app.UnitID,
			Reason: reason, RequestID: platform.RequestID(c), Detail: map[string]any{"application_id": app.ID, "offerId": o.ID}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusOK, gin.H{"letterBody": letter, "contractBody": contract})
}

// ---- Kandidat

// POST /me/offers/:id/respond: kandidat menerima (konfirmasi elektronik, bukan TTE) atau menolak offer. Menolak tidak
// menolak lamaran; keputusan lanjutan tetap di HR. Menerima menyalin checklist onboarding sesuai track.
func (h *Handler) RespondOffer(c *gin.Context) {
	p := auth.Current(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		platform.Fail(c, platform.ErrNotFound("Offer tidak ditemukan."))
		return
	}
	var req struct {
		Decision string `json:"decision"` // accept | decline
		Confirm  bool   `json:"confirm"`
		Reason   string `json:"reason"`
		Version  int32  `json:"version"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	reason := strings.TrimSpace(req.Reason)
	idem, err := platform.IdemFromRequest(c, p.UserID, "offer_respond", id.String(), req)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	ctx := c.Request.Context()
	var resp gin.H
	var replay []byte
	var replayStatus int
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		if st, body, found, err := platform.IdemLookup(ctx, q, idem); err != nil || found {
			replay, replayStatus = body, st
			return err
		}
		o, err := q.LockOffer(ctx, id)
		if platform.IsNoRows(err) || (err == nil && o.OrgID != h.OrgID) {
			return platform.ErrNotFound("Offer tidak ditemukan.")
		}
		if err != nil {
			return err
		}
		app, err := q.LockApplication(ctx, o.ApplicationID)
		if err != nil {
			return err
		}
		if app.CandidateUserID != p.UserID || o.IssuedAt == nil {
			return platform.ErrNotFound("Offer tidak ditemukan.")
		}
		if o.Status != "issued" {
			return platform.ErrConflict("invalid_status", "Offer ini sudah dijawab atau ditarik.")
		}
		if o.Version != req.Version {
			return staleOffer()
		}
		if app.Status != "active" {
			return platform.ErrConflict("application_inactive", "Lamaran sudah tidak aktif.")
		}
		today, err := hariIniOrganisasi(ctx, q, h.OrgID)
		if err != nil {
			return err
		}
		if o.RespondBy.Before(today) {
			return platform.ErrConflict("offer_expired", "Batas waktu menjawab offer sudah lewat. Hubungi tim rekrutmen.")
		}
		status := ""
		switch req.Decision {
		case "accept":
			if !req.Confirm {
				return platform.ErrValidation(map[string]string{"confirm": "Centang pernyataan bahwa Anda telah membaca dan menyetujui dokumen."})
			}
			status, reason = "accepted", ""
		case "decline":
			if runeLen(reason) > 500 {
				return platform.ErrValidation(map[string]string{"reason": "Alasan maksimal 500 karakter."})
			}
			status = "declined"
		default:
			return platform.ErrValidation(map[string]string{"decision": "Pilih terima atau tolak."})
		}
		out, err := q.RespondOffer(ctx, sqlc.RespondOfferParams{Status: status, DeclineReason: reason, ID: o.ID, ExpectedVersion: req.Version})
		if platform.IsNoRows(err) {
			return staleOffer()
		}
		if err != nil {
			return err
		}
		if status == "accepted" {
			track, err := q.JobTrackForApplication(ctx, app.ID)
			if err != nil {
				return err
			}
			if _, err := q.CopyOnboardingTasks(ctx, sqlc.CopyOnboardingTasksParams{ApplicationID: app.ID, OrgID: h.OrgID, Track: track}); err != nil {
				return err
			}
		}
		if err := platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "candidate", Action: "offer." + req.Decision,
			TargetType: "application", TargetID: app.ID.String(), ScopeUnit: &app.UnitID, Reason: reason, RequestID: platform.RequestID(c),
			Detail: map[string]any{"offerId": o.ID, "number": o.Number, "method": "konfirmasi_elektronik"}}); err != nil {
			return err
		}
		resp = gin.H{"id": out.ID, "status": out.Status, "version": out.Version}
		return platform.IdemStore(ctx, q, idem, http.StatusOK, resp)
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	if replay != nil {
		platform.WriteRaw(c, replayStatus, replay)
		return
	}
	c.JSON(http.StatusOK, resp)
}

type candidateOfferDTO struct {
	sqlc.CandidateOffersRow
	Expired bool `json:"expired"`
}

// candidateOffers: offer yang sudah terbit untuk kandidat sendiri, NIK lengkap (miliknya) diisi di dokumen.
func (h *Handler) candidateOffers(ctx context.Context, appID, candidate uuid.UUID) ([]candidateOfferDTO, error) {
	rows, err := h.Q.CandidateOffers(ctx, appID)
	if err != nil || len(rows) == 0 {
		return []candidateOfferDTO{}, err
	}
	nik, _, err := h.nikFor(ctx, h.Q, candidate)
	if err != nil {
		return nil, err
	}
	if nik == "" {
		nik = "(NIK belum tercatat)"
	}
	today, err := hariIniOrganisasi(ctx, h.Q, h.OrgID)
	if err != nil {
		return nil, err
	}
	out := make([]candidateOfferDTO, 0, len(rows))
	for _, r := range rows {
		r.LetterBody, r.ContractBody = fillNIK(r.LetterBody, nik), fillNIK(r.ContractBody, nik)
		if r.Status == "withdrawn" || r.Status == "declined" {
			r.LetterBody, r.ContractBody = "", ""
		}
		out = append(out, candidateOfferDTO{CandidateOffersRow: r, Expired: r.Status == "issued" && r.RespondBy.Before(today)})
	}
	return out, nil
}

// offerSummaryDTO: ringkasan offer + gerbang HIRED di detail lamaran staf, tanpa ketentuan/gaji.
type offerSummaryDTO struct {
	sqlc.OfferSummaryRow
	GateOK        bool `json:"gateOk"`
	AtStage       bool `json:"atStage"`
	CanManage     bool `json:"canManage"`
	CanApprove    bool `json:"canApprove"`
	CanOnboarding bool `json:"canOnboarding"`
}

func offerSummary(ctx context.Context, q *sqlc.Queries, p *auth.Principal, app sqlc.GetApplicationRow) (offerSummaryDTO, error) {
	s, err := q.OfferSummary(ctx, app.ID)
	if err != nil {
		return offerSummaryDTO{}, err
	}
	res := offerRes(app)
	return offerSummaryDTO{OfferSummaryRow: s, GateOK: s.Signed && s.ProfileComplete && s.RequiredDone == s.RequiredTasks,
		AtStage: app.StageType == "offering", CanManage: canManageOffer(p, app), CanApprove: canApproveOffer(p, app),
		CanOnboarding: p.Can(auth.PermOnboardingManage, res) || p.Can(auth.PermOnboardingReveal, res)}, nil
}

// offerQueueItems: offer menunggu persetujuan dalam scope offers.approve; pembuat offer tidak mendapat kapasitas.
func (h *Handler) offerQueueItems(ctx context.Context, p *auth.Principal, s auth.Scope, hours int, onlyActionable, onlyBreached bool) ([]queueItem, error) {
	out := []queueItem{}
	if s.Empty() {
		return out, nil
	}
	rows, err := h.Q.ListPendingOffers(ctx, sqlc.ListPendingOffersParams{SlaHours: int32(hours), OrgID: h.OrgID, OrgWide: s.OrgWide, UnitIds: s.Units, JobIds: s.Jobs})
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if onlyBreached && !r.Breached {
			continue
		}
		caps := []capacityDTO{}
		job := r.JobID
		if r.CreatedBy != p.UserID && p.Can(auth.PermOffersApprove, auth.Resource{Unit: r.UnitID, Job: &job}) {
			caps = append(caps, capacityDTO{Name: p.Name})
		}
		if onlyActionable && len(caps) == 0 {
			continue
		}
		due := r.CreatedAt.Add(time.Duration(hours) * time.Hour)
		hrs, appID := hours, r.ApplicationID
		out = append(out, queueItem{Kind: "offer", ID: r.ID, ApplicationID: &appID, Version: r.Version, Title: r.Number + " " + r.JobTitle,
			Subtitle: r.CandidateName, UnitName: r.UnitName, StageName: "Persetujuan offering", EnteredAt: r.CreatedAt, DueAt: &due,
			SLAHours: &hrs, Breached: r.Breached, Capacities: caps})
	}
	return out, nil
}
