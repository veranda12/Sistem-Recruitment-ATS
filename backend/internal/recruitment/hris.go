package recruitment

// Pekerjaan 2-7 (BRD 7.7, K-10, UAT-14, Lampiran D Onboarding/HRIS): migrasi kandidat hired ke HRIS/Payroll.
// Batch dibuat HR setelah semua field wajib mapping tervalidasi (semua atau tidak sama sekali), disetujui orang lain,
// lalu diambil HRIS lewat unduhan CSV atau API tarik. Hasil dicatat per item secara atomik (berhasil + employee ID atau
// gagal + pesan) lewat impor CSV hasil, API, atau isian manual; id item adalah referensi transaksi dan kunci idempotensi.

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"ats/db/sqlc"
	"ats/internal/auth"
	"ats/internal/identity"
	"ats/internal/platform"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	hrisMappingKey   = "hris.mapping"
	maxHRISBatchSize = 200
	maxHRISColumns   = 60
)

// hrisField: satu field sumber yang boleh dipetakan ke kolom HRIS. Free = teks bebas (dinetralkan dari formula
// spreadsheet di CSV); field terpola (angka, tanggal, kode) dibiarkan apa adanya agar tidak rusak di HRIS.
type hrisField struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Free  bool   `json:"-"`
}

var hrisFields = []hrisField{
	{"ref", "Referensi migrasi (kunci idempotensi)", false},
	{"batch_number", "Nomor batch", false},
	{"nik", "NIK", false},
	{"full_name", "Nama lengkap", true},
	{"email", "Email", false},
	{"phone", "Telepon", false},
	{"birth_date", "Tanggal lahir", false},
	{"address", "Alamat", true},
	{"city", "Kota", true},
	{"education_level", "Pendidikan terakhir", false},
	{"education_institution", "Institusi pendidikan", true},
	{"education_major", "Jurusan", true},
	{"job_title", "Jabatan", true},
	{"track", "Track", false},
	{"unit_code", "Kode unit", false},
	{"unit_name", "Nama unit", true},
	{"location", "Lokasi kerja", true},
	{"ptk_number", "Nomor PTK", false},
	{"contract_type", "Jenis perjanjian kerja (pkwt/pkwtt)", false},
	{"contract_months", "Lama kontrak (bulan)", false},
	{"join_date", "Tanggal mulai bekerja", false},
	{"end_date", "Tanggal berakhir kontrak", false},
	{"offer_number", "Nomor offer", false},
	{"contract_signed_on", "Tanggal tanda tangan kontrak", false},
	{"contract_archive_ref", "Nomor arsip kontrak", true},
	{"hired_on", "Tanggal hired", false},
	{"bank_name", "Nama bank", true},
	{"bank_account_holder", "Nama pemilik rekening", true},
	{"bank_account_number", "Nomor rekening", false},
	{"bpjs_tk", "Nomor BPJS Ketenagakerjaan", false},
	{"bpjs_kes", "Nomor BPJS Kesehatan", false},
	{"npwp", "NPWP", false},
	{"uniform_size", "Ukuran seragam", false},
	{"shoe_size", "Ukuran sepatu", false},
	{"emergency_name", "Nama kontak darurat", true},
	{"emergency_relation", "Hubungan kontak darurat", true},
	{"emergency_phone", "Telepon kontak darurat", false},
	{"previous_employee_no", "Nomor karyawan lama (rehire)", true},
}

func hrisFieldByKey(k string) (hrisField, bool) {
	i := slices.IndexFunc(hrisFields, func(f hrisField) bool { return f.Key == k })
	if i < 0 {
		return hrisField{}, false
	}
	return hrisFields[i], true
}

// hrisColumn: satu kolom berkas/API HRIS.
type hrisColumn struct {
	Field    string `json:"field"`
	Column   string `json:"column"`
	Required bool   `json:"required"`
}

var hrisDefaultRequired = []string{"ref", "nik", "full_name", "birth_date", "unit_code", "contract_type", "join_date",
	"bank_name", "bank_account_holder", "bank_account_number"}

// defaultHRISMapping: semua field dengan nama kolom = kunci field; dipakai sampai Admin menyimpan mapping sendiri.
func defaultHRISMapping() []hrisColumn {
	out := make([]hrisColumn, 0, len(hrisFields))
	for _, f := range hrisFields {
		out = append(out, hrisColumn{Field: f.Key, Column: f.Key, Required: slices.Contains(hrisDefaultRequired, f.Key)})
	}
	return out
}

var hrisColumnRe = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_ .\-]{0,63}$`)

// validateHRISMapping: aturan murni mapping. Nama kolom di-trim; ref wajib ada dan selalu wajib terisi.
func validateHRISMapping(cols []hrisColumn) map[string]string {
	f := map[string]string{}
	if len(cols) == 0 || len(cols) > maxHRISColumns {
		f["items"] = "Mapping berisi 1 sampai " + strconv.Itoa(maxHRISColumns) + " kolom."
		return f
	}
	fields, names := map[string]int{}, map[string]int{}
	for i := range cols {
		c := &cols[i]
		c.Field, c.Column = strings.TrimSpace(c.Field), strings.TrimSpace(c.Column)
		key := "items." + strconv.Itoa(i)
		if _, ok := hrisFieldByKey(c.Field); !ok {
			f[key+".field"] = "Field sumber tidak dikenal."
			continue
		}
		if prev, dup := fields[c.Field]; dup {
			f[key+".field"] = "Field sudah dipetakan di baris " + strconv.Itoa(prev+1) + "."
		}
		fields[c.Field] = i
		if !hrisColumnRe.MatchString(c.Column) {
			f[key+".column"] = "Nama kolom 1 sampai 64 karakter: huruf, angka, spasi, titik, garis bawah, atau strip; tidak diawali spasi/titik/strip."
		} else if prev, dup := names[strings.ToLower(c.Column)]; dup {
			f[key+".column"] = "Nama kolom sama dengan baris " + strconv.Itoa(prev+1) + "."
		}
		names[strings.ToLower(c.Column)] = i
		if c.Field == "ref" {
			c.Required = true
		}
	}
	if _, ok := fields["ref"]; !ok {
		f["items"] = "Field ref (referensi migrasi) wajib dipetakan: HRIS memakainya untuk mencegah data ganda dan untuk melaporkan hasil."
	}
	return f
}

// hrisRow: nilai semua field katalog untuk satu lamaran. Nilai rahasia (NIK, rekening, BPJS, NPWP) sudah dibuka.
func hrisRow(src sqlc.HRISSourceRow, nik string, sec onboardingSecrets, ref, batchNo string) map[string]string {
	return map[string]string{
		"ref": ref, "batch_number": batchNo, "nik": nik, "full_name": src.FullName, "email": src.CandidateEmail, "phone": src.Phone,
		"birth_date": src.BirthDate, "address": src.Address, "city": src.City, "education_level": src.EducationLevel,
		"education_institution": src.EducationInstitution, "education_major": src.EducationMajor, "job_title": src.JobTitle,
		"track": src.Track, "unit_code": src.UnitCode, "unit_name": src.UnitName, "location": src.LocationName, "ptk_number": src.PtkNumber,
		"contract_type": src.ContractType, "contract_months": src.ContractMonths, "join_date": src.JoinDate, "end_date": src.EndDate,
		"offer_number": src.OfferNumber, "contract_signed_on": src.SignedOn, "contract_archive_ref": src.SignedRef, "hired_on": src.HiredOn,
		"bank_name": src.BankName, "bank_account_holder": src.BankAccountHolder, "bank_account_number": sec.BankAccount,
		"bpjs_tk": sec.BpjsTk, "bpjs_kes": sec.BpjsKes, "npwp": sec.Npwp, "uniform_size": src.UniformSize, "shoe_size": src.ShoeSize,
		"emergency_name": src.EmergencyName, "emergency_relation": src.EmergencyRelation, "emergency_phone": src.EmergencyPhone,
		"previous_employee_no": src.PreviousEmployeeNo,
	}
}

// hrisProblems: alasan lamaran belum dapat dimigrasi (kosong = siap). ref/batch diisi saat batch dibuat, jadi tidak diperiksa.
func hrisProblems(cols []hrisColumn, vals map[string]string, appStatus string, openTasks int64) []string {
	out := []string{}
	if appStatus != "hired" {
		out = append(out, "Lamaran belum berstatus diterima (hired).")
	}
	if openTasks > 0 {
		out = append(out, "Masih ada "+strconv.FormatInt(openTasks, 10)+" tugas onboarding wajib yang belum selesai.")
	}
	for _, c := range cols {
		if !c.Required || c.Field == "ref" || c.Field == "batch_number" {
			continue
		}
		if strings.TrimSpace(vals[c.Field]) == "" {
			f, _ := hrisFieldByKey(c.Field)
			out = append(out, f.Label+" belum terisi.")
		}
	}
	return out
}

// safeCell menetralkan formula spreadsheet (=, +, -, @, tab, CR di awal sel), sama dengan laporan.
func safeCell(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

// hrisCSV: BOM UTF-8 (agar Excel membaca huruf non-ASCII) + baris judul kolom + satu baris per lamaran, akhiran CRLF.
func hrisCSV(cols []hrisColumn, rows []map[string]string) []byte {
	var b bytes.Buffer
	b.WriteString("\ufeff")
	w := csv.NewWriter(&b)
	w.UseCRLF = true
	head := make([]string, len(cols))
	for i, c := range cols {
		head[i] = c.Column
	}
	_ = w.Write(head)
	for _, r := range rows {
		rec := make([]string, len(cols))
		for i, c := range cols {
			v := r[c.Field]
			if f, _ := hrisFieldByKey(c.Field); f.Free {
				v = safeCell(v)
			}
			rec[i] = v
		}
		_ = w.Write(rec)
	}
	w.Flush()
	return b.Bytes()
}

// hrisRecord: baris untuk API (kolom -> nilai mentah, tanpa netralisasi spreadsheet).
func hrisRecord(cols []hrisColumn, r map[string]string) map[string]string {
	out := make(map[string]string, len(cols))
	for _, c := range cols {
		out[c.Column] = r[c.Field]
	}
	return out
}

// ---- Hasil migrasi

type hrisResultReq struct {
	Ref        string `json:"ref"`
	Status     string `json:"status"`
	EmployeeID string `json:"employeeId"`
	Message    string `json:"message"`
}

var employeeIDRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/\-]{0,49}$`)

// normalizeHRISResult: status berbahasa Indonesia/Inggris -> migrated|failed; employee ID wajib untuk berhasil,
// pesan wajib untuk gagal.
func normalizeHRISResult(r *hrisResultReq) map[string]string {
	f := map[string]string{}
	r.Ref, r.EmployeeID, r.Message = strings.TrimSpace(r.Ref), strings.TrimSpace(r.EmployeeID), strings.TrimSpace(r.Message)
	switch strings.ToLower(strings.TrimSpace(r.Status)) {
	case "migrated", "berhasil", "sukses", "success", "ok":
		r.Status = "migrated"
		if !employeeIDRe.MatchString(r.EmployeeID) {
			f["employeeId"] = "Employee ID wajib untuk hasil berhasil: 1 sampai 50 karakter huruf, angka, titik, garis miring, strip, atau garis bawah."
		}
	case "failed", "gagal", "error":
		r.Status, r.EmployeeID = "failed", ""
		if n := runeLen(r.Message); n < 3 {
			f["message"] = "Pesan galat dari HRIS wajib untuk hasil gagal (minimal 3 karakter)."
		}
	default:
		f["status"] = "Status hasil harus berhasil atau gagal."
	}
	if runeLen(r.Message) > 500 {
		f["message"] = "Pesan maksimal 500 karakter."
	}
	return f
}

// parseHRISResults: CSV hasil dari HRIS. Kolom: ref, status, employee_id (alias no_karyawan), pesan (alias keterangan,
// message). Pemisah koma atau titik koma; BOM diabaikan.
func parseHRISResults(text string) ([]hrisResultReq, error) {
	text = strings.TrimPrefix(text, "\ufeff")
	first, _, _ := strings.Cut(text, "\n")
	r := csv.NewReader(strings.NewReader(text))
	if strings.Count(first, ";") > strings.Count(first, ",") {
		r.Comma = ';'
	}
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true
	header, err := r.Read()
	if err != nil {
		return nil, platform.ErrValidation(map[string]string{"csv": "Berkas CSV kosong atau tidak terbaca."})
	}
	idx := map[string]int{}
	for i, h := range header {
		idx[strings.ToLower(strings.TrimSpace(h))] = i
	}
	col := func(names ...string) int {
		for _, n := range names {
			if i, ok := idx[n]; ok {
				return i
			}
		}
		return -1
	}
	iRef, iSt, iEmp, iMsg := col("ref", "referensi"), col("status"), col("employee_id", "no_karyawan", "employee_no"), col("pesan", "keterangan", "message")
	if iRef < 0 || iSt < 0 {
		return nil, platform.ErrValidation(map[string]string{"csv": "Kolom wajib: ref dan status (opsional: employee_id, pesan)."})
	}
	get := func(rec []string, i int) string {
		if i >= 0 && i < len(rec) {
			return strings.TrimSpace(rec[i])
		}
		return ""
	}
	out := []hrisResultReq{}
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, platform.ErrValidation(map[string]string{"csv": "Baris CSV rusak: " + err.Error()})
		}
		if len(out) >= 2000 {
			return nil, platform.ErrValidation(map[string]string{"csv": "Maksimal 2000 baris per impor."})
		}
		out = append(out, hrisResultReq{Ref: get(rec, iRef), Status: get(rec, iSt), EmployeeID: get(rec, iEmp), Message: get(rec, iMsg)})
	}
	return out, nil
}

// hrisActor: siapa yang mencatat hasil (staf atau klien integrasi).
type hrisActor struct {
	User      *uuid.UUID
	Client    *uuid.UUID
	Source    string // csv | api | manual
	RequestID string
}

// applyHRISResult menerapkan hasil ke item yang sudah dikunci. Mengembalikan item terbaru dan hasil:
// migrated | failed | unchanged. Aturan: hasil sama = unchanged (idempoten); item batal tidak menerima hasil; item
// berhasil tidak dapat diganti (batalkan dulu); gagal boleh menjadi berhasil (HRIS mencoba ulang dengan ref yang sama).
func (h *Handler) applyHRISResult(ctx context.Context, q *sqlc.Queries, it sqlc.HrisItem, batch sqlc.HrisBatch, r hrisResultReq, a hrisActor) (sqlc.HrisItem, string, error) {
	if batch.Status != "approved" && batch.Status != "closed" {
		return it, "", platform.ErrConflict("batch_not_approved", "Batch belum disetujui; hasil belum dapat dicatat.")
	}
	switch it.Status {
	case "cancelled":
		return it, "", platform.ErrConflict("item_cancelled", "Item ini sudah dibatalkan.")
	case "migrated":
		if r.Status == "migrated" && r.EmployeeID == it.EmployeeID {
			return it, "unchanged", nil
		}
		return it, "", platform.ErrConflict("already_migrated", "Item sudah tercatat pindah dengan employee ID "+it.EmployeeID+". Bila salah, batalkan dulu lewat persetujuan HR Manager.")
	case "failed":
		if r.Status == "failed" && r.Message == it.Message {
			return it, "unchanged", nil
		}
	}
	if r.Status == "migrated" {
		taken, err := q.EmployeeIDTaken(ctx, sqlc.EmployeeIDTakenParams{OrgID: it.OrgID, EmployeeID: r.EmployeeID, ItemID: it.ID})
		if err != nil {
			return it, "", err
		}
		if taken {
			return it, "", platform.ErrConflict("duplicate_employee_id", "Employee ID "+r.EmployeeID+" sudah dipakai karyawan lain hasil migrasi.")
		}
	}
	out, err := q.SetHRISItemResult(ctx, sqlc.SetHRISItemResultParams{ID: it.ID, Status: r.Status, EmployeeID: r.EmployeeID, Message: r.Message,
		ResultSource: a.Source, ResultBy: a.User, ResultClient: a.Client})
	if platform.IsUniqueViolation(err, "hris_items_employee_unique") {
		return it, "", platform.ErrConflict("duplicate_employee_id", "Employee ID "+r.EmployeeID+" sudah dipakai karyawan lain hasil migrasi.")
	}
	if platform.IsUniqueViolation(err, "hris_items_one_active") {
		return it, "", platform.ErrConflict("application_rebatched", "Lamaran ini sudah dimasukkan ke batch lain; hasil untuk referensi lama tidak dapat dicatat berhasil.")
	}
	if err != nil {
		return it, "", err
	}
	if err := q.CloseHRISBatchIfDone(ctx, batch.ID); err != nil {
		return it, "", err
	}
	kind := "staff"
	detail := map[string]any{"batch": batch.Number, "status": r.Status, "source": a.Source}
	if a.Client != nil {
		kind, detail["integrationClient"] = "system", a.Client.String()
	}
	if err := platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: it.OrgID, ActorID: a.User, ActorKind: kind, Action: "hris.result",
		TargetType: "hris_item", TargetID: it.ID.String(), RequestID: a.RequestID, Detail: detail}); err != nil {
		return it, "", err
	}
	return out, r.Status, nil
}

// ---- Data sumber

// hrisValues membuka NIK dan data karyawan terenkripsi lalu merakit nilai semua field.
func (h *Handler) hrisValues(ctx context.Context, q *sqlc.Queries, appID uuid.UUID, ref, batchNo string) (map[string]string, sqlc.HRISSourceRow, error) {
	src, err := q.HRISSource(ctx, appID)
	if err != nil {
		return nil, src, err
	}
	nik := ""
	if src.NikCiphertext != nil && src.NikKeyVersion != nil {
		if nik, err = h.Keys.Open(src.NikCiphertext, src.NikNonce, int(*src.NikKeyVersion), h.OrgID[:]); err != nil {
			return nil, src, err
		}
	}
	sec := onboardingSecrets{}
	if src.SensitiveCiphertext != nil && src.SensitiveKeyVersion != nil {
		pt, err := h.Keys.OpenValue(onboardingPurpose, src.SensitiveCiphertext, src.SensitiveNonce, int(*src.SensitiveKeyVersion), h.OrgID[:])
		if err != nil {
			return nil, src, err
		}
		if err := json.Unmarshal(pt, &sec); err != nil {
			return nil, src, err
		}
	}
	return hrisRow(src, nik, sec, ref, batchNo), src, nil
}

// currentHRISMapping: mapping tersimpan (versi > 0) atau bawaan (versi 0).
func currentHRISMapping(ctx context.Context, q *sqlc.Queries, org uuid.UUID) ([]hrisColumn, int32, error) {
	s, err := q.GetSetting(ctx, sqlc.GetSettingParams{OrgID: org, Key: hrisMappingKey})
	if platform.IsNoRows(err) {
		return defaultHRISMapping(), 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	var cols []hrisColumn
	if err := json.Unmarshal(s.Value, &cols); err != nil {
		return nil, 0, err
	}
	return cols, s.Version, nil
}

func batchMapping(b sqlc.HrisBatch) ([]hrisColumn, error) {
	var cols []hrisColumn
	return cols, json.Unmarshal(b.Mapping, &cols)
}

// ---- Akses

// unitsInScope: principal memegang perm pada setiap unit (batch hanya terlihat utuh bila seluruh isinya dalam scope).
func unitsInScope(p *auth.Principal, perm string, units []uuid.UUID) bool {
	for _, u := range units {
		if !p.Can(perm, auth.Resource{Unit: u}) {
			return false
		}
	}
	return true
}

func (h *Handler) requireAnyPerm(c *gin.Context, perms ...string) (*auth.Principal, bool) {
	p := auth.Current(c)
	if slices.ContainsFunc(perms, p.CanAny) {
		return p, true
	}
	platform.Fail(c, platform.ErrForbidden())
	return p, false
}

// ---- Handler staf

// GET /hris/ready: lamaran hired yang belum punya item aktif, beserta kekurangan datanya menurut mapping saat ini.
func (h *Handler) ListHRISReady(c *gin.Context) {
	p, ok := h.requireAnyPerm(c, auth.PermHRISManage)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	cols, ver, err := currentHRISMapping(ctx, h.Q, h.OrgID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	s := p.Scope(auth.PermHRISManage)
	rows, err := h.Q.ListHRISReady(ctx, sqlc.ListHRISReadyParams{OrgID: h.OrgID, OrgWide: s.OrgWide, UnitIds: s.Units, JobIds: s.Jobs})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	type item struct {
		sqlc.ListHRISReadyRow
		NikMasked string   `json:"nikMasked"`
		Problems  []string `json:"problems"`
		Rehire    bool     `json:"rehire"`
	}
	out := make([]item, 0, len(rows))
	for _, r := range rows {
		vals, src, err := h.hrisValues(ctx, h.Q, r.ApplicationID, "", "")
		if err != nil {
			platform.Fail(c, err)
			return
		}
		r.NikLast4 = ""
		out = append(out, item{ListHRISReadyRow: r, NikMasked: maskLast4(src.NikLast4), Problems: hrisProblems(cols, vals, src.ApplicationStatus, src.OpenRequiredTasks),
			Rehire: src.PreviousEmployeeNo != ""})
	}
	c.JSON(http.StatusOK, gin.H{"items": out, "mappingVersion": ver})
}

func maskLast4(l4 string) string {
	if l4 == "" {
		return "(NIK belum tercatat)"
	}
	return identity.Mask(l4)
}

type hrisBatchReq struct {
	ApplicationIDs []uuid.UUID `json:"applicationIds"`
	Note           string      `json:"note"`
}

type hrisBatchProblem struct {
	ApplicationID uuid.UUID `json:"applicationId"`
	FullName      string    `json:"fullName"`
	Problems      []string  `json:"problems"`
}

// POST /hris/batches: validasi semua lamaran sebelum commit; satu saja bermasalah = batch tidak dibuat (422 dengan daftar).
func (h *Handler) CreateHRISBatch(c *gin.Context) {
	p, ok := h.requireAnyPerm(c, auth.PermHRISManage)
	if !ok {
		return
	}
	var req hrisBatchReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	req.Note = strings.TrimSpace(req.Note)
	ids := slices.Clone(req.ApplicationIDs)
	slices.SortFunc(ids, func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
	ids = slices.Compact(ids)
	switch {
	case len(ids) == 0 || len(ids) > maxHRISBatchSize:
		platform.Fail(c, platform.ErrValidation(map[string]string{"applicationIds": "Pilih 1 sampai " + strconv.Itoa(maxHRISBatchSize) + " lamaran."}))
		return
	case runeLen(req.Note) > 500:
		platform.Fail(c, platform.ErrValidation(map[string]string{"note": "Catatan maksimal 500 karakter."}))
		return
	}
	ctx := c.Request.Context()
	var batch sqlc.HrisBatch
	var problems []hrisBatchProblem
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		cols, ver, err := currentHRISMapping(ctx, q, h.OrgID)
		if err != nil {
			return err
		}
		candidates := map[uuid.UUID]uuid.UUID{}
		for _, id := range ids {
			app, err := q.LockApplication(ctx, id)
			if platform.IsNoRows(err) || (err == nil && (app.OrgID != h.OrgID || !p.Can(auth.PermHRISManage, auth.Resource{Unit: app.UnitID, Job: &app.JobID}))) {
				problems = append(problems, hrisBatchProblem{ApplicationID: id, Problems: []string{"Lamaran tidak ditemukan."}})
				continue
			}
			if err != nil {
				return err
			}
			vals, src, err := h.hrisValues(ctx, q, id, "", "")
			if err != nil {
				return err
			}
			list := hrisProblems(cols, vals, app.Status, src.OpenRequiredTasks)
			if active, err := q.HRISActiveForApplication(ctx, id); err != nil {
				return err
			} else if active {
				list = append(list, "Lamaran sudah ada di batch lain yang aktif atau sudah dipindahkan.")
			}
			if other, err := q.CandidateMigratedElsewhere(ctx, sqlc.CandidateMigratedElsewhereParams{CandidateUserID: app.CandidateUserID, ApplicationID: id}); err != nil {
				return err
			} else if other != "" {
				list = append(list, "Kandidat dengan NIK yang sama sudah dimigrasi lewat lamaran lain (batch "+other+").")
			}
			if prev, dup := candidates[app.CandidateUserID]; dup {
				list = append(list, "Kandidat yang sama juga dipilih lewat lamaran "+prev.String()+".")
			}
			candidates[app.CandidateUserID] = id
			if len(list) > 0 {
				problems = append(problems, hrisBatchProblem{ApplicationID: id, FullName: src.FullName, Problems: list})
			}
		}
		if len(problems) > 0 {
			return &platform.APIError{Status: http.StatusUnprocessableEntity, Code: "hris_validation_failed",
				Message: "Batch tidak dibuat: ada lamaran yang belum memenuhi syarat migrasi.", Details: gin.H{"items": problems}}
		}
		number, err := q.NextHRISBatchNumber(ctx, h.OrgID)
		if err != nil {
			return err
		}
		mapping, err := json.Marshal(cols)
		if err != nil {
			return err
		}
		batch, err = q.InsertHRISBatch(ctx, sqlc.InsertHRISBatchParams{OrgID: h.OrgID, Number: number, Mapping: mapping, MappingVersion: ver,
			Note: req.Note, CreatedBy: p.UserID})
		if err != nil {
			return err
		}
		for _, id := range ids {
			if _, err := q.InsertHRISItem(ctx, sqlc.InsertHRISItemParams{OrgID: h.OrgID, BatchID: batch.ID, ApplicationID: id}); err != nil {
				if platform.IsUniqueViolation(err, "hris_items_one_active") {
					return platform.ErrConflict("already_batched", "Salah satu lamaran baru saja dimasukkan ke batch lain. Muat ulang.")
				}
				return err
			}
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "hris.batch_create",
			TargetType: "hris_batch", TargetID: batch.ID.String(), RequestID: platform.RequestID(c),
			Detail: map[string]any{"number": batch.Number, "items": len(ids), "mappingVersion": ver}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": batch.ID, "number": batch.Number, "status": batch.Status})
}

// GET /hris/batches: batch yang seluruh isinya dalam scope hris.manage atau hris.approve.
func (h *Handler) ListHRISBatches(c *gin.Context) {
	p, ok := h.requireAnyPerm(c, auth.PermHRISManage, auth.PermHRISApprove)
	if !ok {
		return
	}
	rows, err := h.Q.ListHRISBatches(c.Request.Context(), h.OrgID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	type item struct {
		sqlc.ListHRISBatchesRow
		CanApprove bool `json:"canApprove"`
	}
	out := []item{}
	for _, r := range rows {
		if !unitsInScope(p, auth.PermHRISManage, r.UnitIds) && !unitsInScope(p, auth.PermHRISApprove, r.UnitIds) {
			continue
		}
		out = append(out, item{ListHRISBatchesRow: r, CanApprove: r.Status == "pending_approval" && r.CreatedBy != p.UserID &&
			unitsInScope(p, auth.PermHRISApprove, r.UnitIds)})
	}
	c.JSON(http.StatusOK, gin.H{"items": out})
}

// loadScopedBatch: batch + item; di luar scope = 404, tanpa izin perm atas seluruh unit = 403 (perm kosong = cukup terlihat).
func (h *Handler) loadScopedBatch(c *gin.Context, q *sqlc.Queries, perm string) (sqlc.GetHRISBatchRow, []sqlc.ListHRISBatchItemsRow, *auth.Principal, error) {
	p := auth.Current(c)
	notFound := platform.ErrNotFound("Batch migrasi tidak ditemukan.")
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return sqlc.GetHRISBatchRow{}, nil, p, notFound
	}
	ctx := c.Request.Context()
	b, err := q.GetHRISBatch(ctx, id)
	if platform.IsNoRows(err) || (err == nil && b.OrgID != h.OrgID) {
		return b, nil, p, notFound
	}
	if err != nil {
		return b, nil, p, err
	}
	items, err := q.ListHRISBatchItems(ctx, id)
	if err != nil {
		return b, nil, p, err
	}
	units := batchUnits(items)
	if !unitsInScope(p, auth.PermHRISManage, units) && !unitsInScope(p, auth.PermHRISApprove, units) {
		return b, nil, p, notFound
	}
	if perm != "" && !unitsInScope(p, perm, units) {
		return b, nil, p, platform.ErrForbidden()
	}
	return b, items, p, nil
}

func batchUnits(items []sqlc.ListHRISBatchItemsRow) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(items))
	for _, it := range items {
		out = append(out, it.UnitID)
	}
	return out
}

// GET /hris/batches/:id
func (h *Handler) GetHRISBatch(c *gin.Context) {
	b, items, p, err := h.loadScopedBatch(c, h.Q, "")
	if err != nil {
		platform.Fail(c, err)
		return
	}
	units := batchUnits(items)
	canManage := unitsInScope(p, auth.PermHRISManage, units)
	canApprovePerm := unitsInScope(p, auth.PermHRISApprove, units)
	cols, err := batchMapping(sqlc.HrisBatch{Mapping: b.Mapping})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	type itemDTO struct {
		ID               uuid.UUID `json:"id"`
		ApplicationID    uuid.UUID `json:"applicationId"`
		FullName         string    `json:"fullName"`
		NikMasked        string    `json:"nikMasked"`
		JobTitle         string    `json:"jobTitle"`
		Status           string    `json:"status"`
		EmployeeID       string    `json:"employeeId"`
		Message          string    `json:"message"`
		ResultSource     string    `json:"resultSource"`
		ResultAt         any       `json:"resultAt"`
		ResultByName     *string   `json:"resultByName"`
		ResultClientName *string   `json:"resultClientName"`
		CancelReason     string    `json:"cancelReason"`
		Version          int32     `json:"version"`
		CanCancel        bool      `json:"canCancel"`
		CancelledAt      any       `json:"cancelledAt"`
		CreatedAt        any       `json:"createdAt"`
	}
	out := make([]itemDTO, 0, len(items))
	for _, it := range items {
		out = append(out, itemDTO{ID: it.ID, ApplicationID: it.ApplicationID, FullName: it.FullName, NikMasked: maskLast4(it.NikLast4),
			JobTitle: it.JobTitle, Status: it.Status, EmployeeID: it.EmployeeID, Message: it.Message, ResultSource: it.ResultSource,
			ResultAt: it.ResultAt, ResultByName: it.ResultByName, ResultClientName: it.ResultClientName, CancelReason: it.CancelReason,
			Version: it.Version, CanCancel: it.Status == "migrated" && canApprovePerm, CancelledAt: it.CancelledAt, CreatedAt: it.CreatedAt})
	}
	columns := make([]string, 0, len(cols))
	for _, col := range cols {
		columns = append(columns, col.Column)
	}
	resultable := b.Status == "approved" || b.Status == "closed"
	c.JSON(http.StatusOK, gin.H{
		"id": b.ID, "number": b.Number, "status": b.Status, "note": b.Note, "mappingVersion": b.MappingVersion, "columns": columns,
		"createdByName": b.CreatedByName, "createdAt": b.CreatedAt, "decidedByName": b.DecidedByName, "decidedAt": b.DecidedAt,
		"decisionNote": b.DecisionNote, "closedAt": b.ClosedAt, "version": b.Version, "items": out,
		"canApprove":  b.Status == "pending_approval" && canApprovePerm && b.CreatedBy != p.UserID,
		"canDownload": resultable && canManage && slices.ContainsFunc(items, func(it sqlc.ListHRISBatchItemsRow) bool { return it.Status == "queued" }),
		"canRecord":   resultable && canManage,
	})
}

type hrisDecisionReq struct {
	Decision string `json:"decision"`
	Note     string `json:"note"`
	Version  int32  `json:"version"`
}

// POST /hris/batches/:id/decision: empat mata; ditolak = item antre dibatalkan.
func (h *Handler) DecideHRISBatch(c *gin.Context) {
	var req hrisDecisionReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	req.Note = strings.TrimSpace(req.Note)
	if req.Decision != "approve" && req.Decision != "reject" {
		platform.Fail(c, platform.ErrValidation(map[string]string{"decision": "Keputusan harus approve atau reject."}))
		return
	}
	if (req.Decision == "reject" && runeLen(req.Note) < 5) || runeLen(req.Note) > 500 {
		platform.Fail(c, platform.ErrValidation(map[string]string{"note": "Alasan menolak 5 sampai 500 karakter."}))
		return
	}
	ctx := c.Request.Context()
	var out sqlc.HrisBatch
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		b, _, p, err := h.loadScopedBatch(c, q, auth.PermHRISApprove)
		if err != nil {
			return err
		}
		if b.CreatedBy == p.UserID {
			return platform.ErrConflict("same_approver", "Batch harus disetujui orang lain daripada pembuatnya.")
		}
		status := map[string]string{"approve": "approved", "reject": "rejected"}[req.Decision]
		out, err = q.DecideHRISBatch(ctx, sqlc.DecideHRISBatchParams{ID: b.ID, Status: status, DecidedBy: &p.UserID, DecisionNote: req.Note, ExpectedVersion: req.Version})
		if platform.IsNoRows(err) {
			return platform.ErrConflict("stale_version", "Batch sudah diputus atau diubah orang lain. Muat ulang.")
		}
		if err != nil {
			return err
		}
		if status == "rejected" {
			if err := q.CancelQueuedItemsOfBatch(ctx, sqlc.CancelQueuedItemsOfBatchParams{BatchID: b.ID, Reason: "Batch ditolak: " + req.Note, CancelledBy: &p.UserID}); err != nil {
				return err
			}
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "hris.batch_decide",
			TargetType: "hris_batch", TargetID: b.ID.String(), RequestID: platform.RequestID(c), Reason: req.Note,
			Detail: map[string]any{"number": b.Number, "decision": status}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": out.ID, "status": out.Status, "version": out.Version})
}

// GET /hris/batches/:id/csv: berkas untuk HRIS, dibuat saat diunduh (tidak disimpan), berisi item yang masih antre.
// Memuat data pribadi lengkap: hanya batch yang sudah disetujui, setiap unduhan diaudit, dan dibatasi laju.
func (h *Handler) DownloadHRISBatch(c *gin.Context) {
	ctx := c.Request.Context()
	b, items, p, err := h.loadScopedBatch(c, h.Q, auth.PermHRISManage)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	if b.Status != "approved" && b.Status != "closed" {
		platform.Fail(c, platform.ErrConflict("batch_not_approved", "Berkas tersedia setelah batch disetujui."))
		return
	}
	cols, err := batchMapping(sqlc.HrisBatch{Mapping: b.Mapping})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	rows := []map[string]string{}
	for _, it := range items {
		if it.Status != "queued" {
			continue
		}
		vals, _, err := h.hrisValues(ctx, h.Q, it.ApplicationID, it.ID.String(), b.Number)
		if err != nil {
			platform.Fail(c, err)
			return
		}
		rows = append(rows, vals)
	}
	if len(rows) == 0 {
		platform.Fail(c, platform.ErrConflict("nothing_queued", "Tidak ada item yang menunggu migrasi di batch ini."))
		return
	}
	if err := platform.WriteAudit(ctx, h.Q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "hris.csv_download",
		TargetType: "hris_batch", TargetID: b.ID.String(), RequestID: platform.RequestID(c), Detail: map[string]any{"number": b.Number, "rows": len(rows)}}); err != nil {
		platform.Fail(c, err)
		return
	}
	name := strings.ReplaceAll(b.Number, "/", "-") + ".csv"
	c.Header("Content-Disposition", `attachment; filename="`+name+`"`)
	c.Header("Cache-Control", "private, no-store")
	c.Data(http.StatusOK, "text/csv; charset=utf-8", hrisCSV(cols, rows))
}

type hrisImportRow struct {
	Row        int    `json:"row"`
	Ref        string `json:"ref"`
	Outcome    string `json:"outcome"` // migrated | failed | unchanged | error
	EmployeeID string `json:"employeeId,omitempty"`
	Message    string `json:"message,omitempty"`
}

// POST /hris/batches/:id/results/import: pratinjau (commit=false) lalu terapkan. Baris bermasalah dilewati; baris
// lain diterapkan dalam satu transaksi. Impor ulang berkas yang sama = unchanged.
func (h *Handler) ImportHRISResults(c *gin.Context) {
	var req struct {
		CSV    string `json:"csv"`
		Commit bool   `json:"commit"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	rows, err := parseHRISResults(req.CSV)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	ctx := c.Request.Context()
	results := make([]hrisImportRow, 0, len(rows))
	counts := map[string]int{}
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		b, items, p, err := h.loadScopedBatch(c, q, auth.PermHRISManage)
		if err != nil {
			return err
		}
		batch, err := q.LockHRISBatch(ctx, b.ID)
		if err != nil {
			return err
		}
		inBatch := map[string]bool{}
		for _, it := range items {
			inBatch[it.ID.String()] = true
		}
		seenRef, seenEmp := map[string]int{}, map[string]int{}
		for i, r := range rows {
			line := i + 2
			res := hrisImportRow{Row: line, Ref: strings.TrimSpace(r.Ref)}
			fail := func(msg string) {
				res.Outcome, res.Message = "error", msg
				counts["error"]++
				results = append(results, res)
			}
			f := normalizeHRISResult(&r)
			if len(f) > 0 {
				msgs := []string{}
				for _, k := range []string{"status", "employeeId", "message"} {
					if m, ok := f[k]; ok {
						msgs = append(msgs, m)
					}
				}
				fail(strings.Join(msgs, " "))
				continue
			}
			id, perr := uuid.Parse(r.Ref)
			if perr != nil || !inBatch[id.String()] {
				fail("Referensi tidak ada di batch ini.")
				continue
			}
			if prev, dup := seenRef[id.String()]; dup {
				fail("Referensi ganda di berkas (baris " + strconv.Itoa(prev) + ").")
				continue
			}
			seenRef[id.String()] = line
			if r.Status == "migrated" {
				if prev, dup := seenEmp[strings.ToLower(r.EmployeeID)]; dup {
					fail("Employee ID ganda di berkas (baris " + strconv.Itoa(prev) + ").")
					continue
				}
				seenEmp[strings.ToLower(r.EmployeeID)] = line
			}
			it, err := q.LockHRISItem(ctx, id)
			if err != nil {
				return err
			}
			// Pratinjau memakai savepoint agar aturan yang sama (termasuk cek duplikat di database) dijalankan tanpa menyimpan.
			sp, err := tx.Begin(ctx)
			if err != nil {
				return err
			}
			_, outcome, aerr := h.applyHRISResult(ctx, q.WithTx(sp), it, batch, r, hrisActor{User: &p.UserID, Source: "csv", RequestID: platform.RequestID(c)})
			if aerr != nil {
				_ = sp.Rollback(ctx)
				var apiErr *platform.APIError
				if !errors.As(aerr, &apiErr) {
					return aerr
				}
				fail(apiErr.Message)
				continue
			}
			if req.Commit {
				if err := sp.Commit(ctx); err != nil {
					return err
				}
			} else if err := sp.Rollback(ctx); err != nil {
				return err
			}
			res.Outcome, res.EmployeeID = outcome, r.EmployeeID
			if r.Status == "failed" {
				res.Message = r.Message
			}
			counts[outcome]++
			results = append(results, res)
		}
		if !req.Commit {
			return nil
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "hris.import",
			TargetType: "hris_batch", TargetID: b.ID.String(), RequestID: platform.RequestID(c),
			Detail: map[string]any{"number": b.Number, "migrated": counts["migrated"], "failed": counts["failed"], "unchanged": counts["unchanged"], "errors": counts["error"]}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"committed": req.Commit, "rows": results, "migrated": counts["migrated"], "failed": counts["failed"],
		"unchanged": counts["unchanged"], "errors": counts["error"]})
}

// lockScopedItem: item + batch terkunci; scope dari unit lamaran item.
func (h *Handler) lockScopedItem(c *gin.Context, q *sqlc.Queries, perm string) (sqlc.HrisItem, sqlc.HrisBatch, *auth.Principal, error) {
	p := auth.Current(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return sqlc.HrisItem{}, sqlc.HrisBatch{}, p, platform.ErrNotFound("Item migrasi tidak ditemukan.")
	}
	ctx := c.Request.Context()
	it, err := q.LockHRISItem(ctx, id)
	if platform.IsNoRows(err) || (err == nil && it.OrgID != h.OrgID) {
		return it, sqlc.HrisBatch{}, p, platform.ErrNotFound("Item migrasi tidak ditemukan.")
	}
	if err != nil {
		return it, sqlc.HrisBatch{}, p, err
	}
	app, err := q.GetApplication(ctx, it.ApplicationID)
	if err != nil {
		return it, sqlc.HrisBatch{}, p, err
	}
	res := auth.Resource{Unit: app.UnitID}
	if !p.Can(auth.PermHRISManage, res) && !p.Can(auth.PermHRISApprove, res) {
		return it, sqlc.HrisBatch{}, p, platform.ErrNotFound("Item migrasi tidak ditemukan.")
	}
	if !p.Can(perm, res) {
		return it, sqlc.HrisBatch{}, p, platform.ErrForbidden()
	}
	b, err := q.LockHRISBatch(ctx, it.BatchID)
	return it, b, p, err
}

// POST /hris/items/:id/result: catat hasil manual (mis. HRIS tanpa API dan tanpa berkas hasil).
func (h *Handler) RecordHRISResult(c *gin.Context) {
	var req hrisResultReq
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	if f := normalizeHRISResult(&req); len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	ctx := c.Request.Context()
	var out sqlc.HrisItem
	var outcome string
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		it, b, p, err := h.lockScopedItem(c, q, auth.PermHRISManage)
		if err != nil {
			return err
		}
		out, outcome, err = h.applyHRISResult(ctx, q, it, b, req, hrisActor{User: &p.UserID, Source: "manual", RequestID: platform.RequestID(c)})
		return err
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": out.ID, "status": out.Status, "employeeId": out.EmployeeID, "outcome": outcome, "version": out.Version})
}

// POST /hris/items/:id/cancel: kompensasi migrasi yang sudah tercatat (mis. karyawan dibatalkan/dihapus di HRIS).
// Butuh hris.approve + alasan; lamaran dapat dimigrasi ulang sesudahnya.
func (h *Handler) CancelHRISItem(c *gin.Context) {
	var req struct {
		Reason  string `json:"reason"`
		Version int32  `json:"version"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	req.Reason = strings.TrimSpace(req.Reason)
	if n := runeLen(req.Reason); n < 10 || n > 500 {
		platform.Fail(c, platform.ErrValidation(map[string]string{"reason": "Alasan pembatalan 10 sampai 500 karakter."}))
		return
	}
	ctx := c.Request.Context()
	var out sqlc.HrisItem
	err := platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		it, b, p, err := h.lockScopedItem(c, q, auth.PermHRISApprove)
		if err != nil {
			return err
		}
		if it.Status != "migrated" {
			return platform.ErrConflict("invalid_status", "Hanya migrasi yang sudah tercatat berhasil yang dapat dibatalkan.")
		}
		out, err = q.CancelHRISItem(ctx, sqlc.CancelHRISItemParams{ID: it.ID, Reason: req.Reason, CancelledBy: &p.UserID, ExpectedVersion: req.Version})
		if platform.IsNoRows(err) {
			return platform.ErrConflict("stale_version", "Item sudah diubah orang lain. Muat ulang.")
		}
		if err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "hris.item_cancel",
			TargetType: "hris_item", TargetID: it.ID.String(), RequestID: platform.RequestID(c), Reason: req.Reason,
			Detail: map[string]any{"batch": b.Number, "employeeId": it.EmployeeID}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": out.ID, "status": out.Status, "version": out.Version})
}

// ---- Mapping (settings.manage)

// GET /hris/mapping: katalog field + mapping yang berlaku. Dapat dibaca pemegang hris.manage dan settings.manage.
func (h *Handler) GetHRISMapping(c *gin.Context) {
	p, ok := h.requireAnyPerm(c, auth.PermHRISManage, auth.PermHRISApprove, auth.PermSettingsManage)
	if !ok {
		return
	}
	cols, ver, err := currentHRISMapping(c.Request.Context(), h.Q, h.OrgID)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"fields": hrisFields, "items": cols, "version": ver, "isDefault": ver == 0,
		"canEdit": p.CanAny(auth.PermSettingsManage)})
}

// PUT /hris/mapping: versi baru + riwayat (system_setting_history) + audit; batch yang sudah dibuat memakai salinannya.
func (h *Handler) PutHRISMapping(c *gin.Context) {
	p, ok := h.requireAnyPerm(c, auth.PermSettingsManage)
	if !ok {
		return
	}
	var req struct {
		Items           []hrisColumn `json:"items"`
		ExpectedVersion int32        `json:"expectedVersion"`
		Reason          string       `json:"reason"`
	}
	if err := platform.BindJSON(c, &req); err != nil {
		platform.Fail(c, err)
		return
	}
	f := validateHRISMapping(req.Items)
	if n := runeLen(req.Reason); n < 5 || n > 500 {
		f["reason"] = "Alasan perubahan 5 sampai 500 karakter."
	}
	if len(f) > 0 {
		platform.Fail(c, platform.ErrValidation(f))
		return
	}
	value, err := json.Marshal(req.Items)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	ctx := c.Request.Context()
	var out sqlc.SystemSetting
	err = platform.WithTx(ctx, h.Pool, func(tx pgx.Tx) error {
		q := h.Q.WithTx(tx)
		_, cur, err := currentHRISMapping(ctx, q, h.OrgID)
		if err != nil {
			return err
		}
		if cur != req.ExpectedVersion {
			return platform.ErrConflict("stale_version", "Mapping sudah diubah orang lain. Muat ulang.")
		}
		out, err = q.UpsertSetting(ctx, sqlc.UpsertSettingParams{OrgID: h.OrgID, Key: hrisMappingKey, Value: value, UpdatedBy: &p.UserID, ExpectedVersion: req.ExpectedVersion})
		if platform.IsNoRows(err) {
			return platform.ErrConflict("stale_version", "Mapping sudah diubah orang lain. Muat ulang.")
		}
		if err != nil {
			return err
		}
		if err := q.InsertSettingHistory(ctx, sqlc.InsertSettingHistoryParams{OrgID: h.OrgID, Key: hrisMappingKey, Version: out.Version, Value: value,
			EffectiveAt: out.EffectiveAt, ChangedBy: &p.UserID, Reason: strings.TrimSpace(req.Reason)}); err != nil {
			return err
		}
		return platform.WriteAudit(ctx, q, platform.AuditEntry{OrgID: h.OrgID, ActorID: &p.UserID, ActorKind: "staff", Action: "hris.mapping_update",
			TargetType: "setting", TargetID: hrisMappingKey, RequestID: platform.RequestID(c), Reason: strings.TrimSpace(req.Reason),
			Detail: map[string]any{"version": out.Version, "columns": len(req.Items)}})
	})
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": req.Items, "version": out.Version, "isDefault": false, "canEdit": true, "fields": hrisFields})
}

// hrisSummary untuk detail lamaran staf: status migrasi terakhir (tanpa data pribadi).
func hrisSummary(ctx context.Context, q *sqlc.Queries, appID uuid.UUID) (any, error) {
	s, err := q.HRISSummaryForApplication(ctx, appID)
	if platform.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return s, nil
}
