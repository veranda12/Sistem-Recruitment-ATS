package auth

import (
	"slices"

	"github.com/google/uuid"
)

// Katalog permission. Seed menulis ke tabel permissions; service memeriksa via Principal.Can.
const (
	PermJobsRead            = "jobs.read"
	PermJobsManage          = "jobs.manage"
	PermJobsPublish         = "jobs.publish"
	PermRequisitionsRead    = "requisitions.read"
	PermRequisitionsManage  = "requisitions.manage"
	PermRequisitionsApprove = "requisitions.approve"
	PermApplicationsRead    = "applications.read"
	PermApplicationsMove    = "applications.transition"
	PermApplicationsAssign  = "applications.assign"
	PermApprovalsDecide     = "approvals.decide"
	PermIdentityReveal      = "identity.reveal"
	PermPIIExport           = "pii.export"
	PermWorkflowsRead       = "workflows.read"
	PermWorkflowsManage     = "workflows.manage"
	PermWorkflowsPublish    = "workflows.publish"
	PermExamsManage         = "exams.manage"
	PermExamsGrade          = "exams.grade"
	PermExamsProctor        = "exams.proctor"
	PermResultsRelease      = "results.release"
	PermUsersManage         = "users.manage"
	PermRolesManage         = "roles.manage"
	PermSettingsManage      = "settings.manage"
	PermAuditRead           = "audit.read"
	PermCredentialsManage   = "credentials.manage"
	PermReportsRead         = "reports.read"
	PermReportsExport       = "reports.export"
	PermCVReplay            = "cv_parses.replay"
	PermPrivacyManage       = "privacy.manage"
	PermAnnouncementsManage = "announcements.manage"
	PermAIInterpretation    = "ai.interpretation"
	PermApprovalsEscalation = "approvals.escalation"
	PermDelegationsManage   = "approvals.delegate_manage"
	PermHistoryReview       = "history.review"
	PermHistoryRestricted   = "history.review_restricted"
	PermHistoryManage       = "history.manage"
	PermObjectionsHandle    = "objections.handle"
	PermRequisitionsMgmt    = "requisitions.approve_mgmt"
	PermMcuManage           = "mcu.manage"
	PermMcuRead             = "mcu.read"
	PermOffersManage        = "offers.manage"
	PermOffersApprove       = "offers.approve"
	PermOffersTemplates     = "offers.templates"
	PermOffersPublish       = "offers.templates_publish"
	PermOnboardingManage    = "onboarding.manage"
	PermOnboardingReveal    = "onboarding.reveal"
	PermHRISManage          = "hris.manage"
	PermHRISApprove         = "hris.approve"
	PermIdentityCorrect     = "identity.correct"
	PermIdentityApprove     = "identity.correct_approve"
	PermDeliveriesResend    = "deliveries.resend"
	PermTalentPoolUse       = "talentpool.use"
)

var PermissionCatalog = map[string]string{
	PermJobsRead: "Melihat lowongan internal", PermJobsManage: "Membuat dan mengubah lowongan",
	PermJobsPublish: "Menerbitkan dan menutup lowongan", PermRequisitionsRead: "Melihat permintaan tenaga kerja",
	PermRequisitionsManage: "Membuat permintaan tenaga kerja", PermRequisitionsApprove: "Menyetujui permintaan tenaga kerja",
	PermApplicationsRead: "Melihat lamaran", PermApplicationsMove: "Memindahkan tahap lamaran",
	PermApplicationsAssign: "Menugaskan recruiter", PermApprovalsDecide: "Memberi persetujuan keputusan",
	PermIdentityReveal: "Membuka NIK tersamar", PermPIIExport: "Mengekspor data pribadi",
	PermWorkflowsRead: "Melihat workflow", PermWorkflowsManage: "Mengubah draft workflow",
	PermWorkflowsPublish: "Menerbitkan workflow", PermExamsManage: "Mengelola bank soal dan jadwal",
	PermExamsGrade: "Menilai esai", PermExamsProctor: "Mengelola PIN sesi ujian", PermResultsRelease: "Merilis nilai",
	PermUsersManage: "Mengelola pengguna internal", PermRolesManage: "Mengelola peran",
	PermSettingsManage: "Mengubah pengaturan", PermAuditRead: "Membaca audit",
	PermCredentialsManage: "Mengelola kredensial integrasi", PermReportsRead: "Melihat laporan",
	PermReportsExport: "Mengekspor laporan", PermCVReplay: "Menjalankan ulang pembacaan CV yang gagal permanen",
	PermPrivacyManage:       "Mengekspor dan menganonimkan data kandidat, legal hold, retensi",
	PermAnnouncementsManage: "Mengelola pengumuman resmi",
	PermAIInterpretation:    "Meminta dan meninjau interpretasi AI hasil psikotes",
	PermApprovalsEscalation: "Menerima eskalasi persetujuan yang lewat SLA",
	PermDelegationsManage:   "Mengelola delegasi persetujuan atas nama pengguna lain",
	PermHistoryReview:       "Memutus kasus Need Review Kuning",
	PermHistoryRestricted:   "Memutus kasus Restricted Review Merah",
	PermHistoryManage:       "Mengelola data eks-karyawan untuk histori",
	PermObjectionsHandle:    "Menangani keberatan kandidat",
	PermRequisitionsMgmt:    "Menyetujui PTK dan amandemen di level Manajemen",
	PermMcuManage:           "Mengelola klinik MCU, membuat rujukan, dan mencatat hasil MCU",
	PermMcuRead:             "Melihat rincian hasil MCU (data kesehatan, setiap akses diaudit)",
	PermOffersManage:        "Membuat, menarik, dan mencatat tanda tangan offering/kontrak",
	PermOffersApprove:       "Menyetujui offering/kontrak sebelum terbit ke kandidat (empat mata)",
	PermOffersTemplates:     "Menyunting draf template Offering/PKWT/PKWTT dan checklist onboarding",
	PermOffersPublish:       "Menerbitkan versi template Offering/PKWT/PKWTT (HR Manager/Legal, empat mata)",
	PermOnboardingManage:    "Melihat data karyawan tersamar dan menyelesaikan tugas onboarding",
	PermOnboardingReveal:    "Membuka nomor rekening/BPJS/NPWP lengkap dengan alasan (diaudit)",
	PermHRISManage:          "Membuat batch migrasi HRIS, mengunduh berkas, dan mencatat hasil migrasi",
	PermHRISApprove:         "Menyetujui batch migrasi HRIS dan membatalkan migrasi yang sudah tercatat (HR Manager, empat mata)",
	PermIdentityCorrect:     "Mengajukan koreksi NIK kandidat dengan bukti dokumen (diputus orang lain)",
	PermIdentityApprove:     "Menyetujui atau menolak koreksi NIK kandidat (HR Manager, empat mata)",
	PermDeliveriesResend:    "Mengirim ulang email ke kandidat dalam scope",
	PermTalentPoolUse:       "Mencari kandidat talent pool dan mengundang melamar lowongan dalam scope",
}

// Grant adalah satu permission pada satu scope. Unit nil dan Job nil = seluruh organisasi.
// OnBehalfOf terisi bila grant berasal dari delegasi approval yang sedang aktif (milik pemberi delegasi itu).
type Grant struct {
	Perm         string
	Unit         *uuid.UUID
	Job          *uuid.UUID
	Role         string
	OnBehalfOf   *uuid.UUID
	OnBehalfName string
}

// Delegator: orang yang kewenangannya sedang dipegang principal lewat delegasi.
type Delegator struct {
	UserID uuid.UUID `json:"userId"`
	Name   string    `json:"name"`
}

// Resource yang diperiksa. Job opsional; bila grant terbatas pada job, resource harus menyebut job tsb.
type Resource struct {
	Unit uuid.UUID
	Job  *uuid.UUID
}

// Can menerapkan deny-by-default: harus ada grant yang cocok dengan permission dan scope resource.
func (p *Principal) Can(perm string, r Resource) bool {
	if p == nil {
		return false
	}
	for _, g := range p.Grants {
		if g.Perm != perm {
			continue
		}
		if g.Job != nil {
			if r.Job != nil && *r.Job == *g.Job {
				return true
			}
			continue
		}
		if g.Unit == nil || *g.Unit == r.Unit {
			return true
		}
	}
	return false
}

// CanAny: punya permission pada scope apa pun (untuk menampilkan menu/daftar yang kemudian difilter di query).
func (p *Principal) CanAny(perm string) bool {
	if p == nil {
		return false
	}
	return slices.ContainsFunc(p.Grants, func(g Grant) bool { return g.Perm == perm })
}

// Scope untuk filter query daftar.
type Scope struct {
	OrgWide bool
	Units   []uuid.UUID
	Jobs    []uuid.UUID
}

func (p *Principal) Scope(perm string) Scope {
	s := Scope{Units: []uuid.UUID{}, Jobs: []uuid.UUID{}}
	if p == nil {
		return s
	}
	for _, g := range p.Grants {
		if g.Perm != perm {
			continue
		}
		switch {
		case g.Job != nil:
			s.Jobs = append(s.Jobs, *g.Job)
		case g.Unit != nil:
			s.Units = append(s.Units, *g.Unit)
		default:
			s.OrgWide = true
		}
	}
	return s
}

func (s Scope) Empty() bool { return !s.OrgWide && len(s.Units) == 0 && len(s.Jobs) == 0 }

// RolesFor: peran yang memberi permission perm pada resource r, termasuk lewat delegasi (dipakai guard approval).
func (p *Principal) RolesFor(perm string, r Resource) []string {
	var out []string
	for _, g := range p.Grants {
		if g.Perm != perm || slices.Contains(out, g.Role) {
			continue
		}
		single := Principal{Grants: []Grant{g}}
		if single.Can(perm, r) {
			out = append(out, g.Role)
		}
	}
	return out
}

// RolesForAs: seperti RolesFor, tetapi hanya grant milik sendiri (onBehalf nil) atau hanya grant hasil delegasi
// dari orang tersebut.
func (p *Principal) RolesForAs(perm string, r Resource, onBehalf *uuid.UUID) []string {
	if p == nil {
		return nil
	}
	sub := Principal{}
	for _, g := range p.Grants {
		if sameUser(g.OnBehalfOf, onBehalf) {
			sub.Grants = append(sub.Grants, g)
		}
	}
	return sub.RolesFor(perm, r)
}

// CanAs: Can terbatas pada grant milik sendiri (onBehalf nil) atau grant delegasi dari orang tersebut.
func (p *Principal) CanAs(perm string, r Resource, onBehalf *uuid.UUID) bool {
	return len(p.RolesForAs(perm, r, onBehalf)) > 0
}

// Delegators: pemberi delegasi yang grant-nya memberi perm pada r (urut sesuai grant, tanpa duplikat).
func (p *Principal) Delegators(perm string, r Resource) []Delegator {
	var out []Delegator
	if p == nil {
		return out
	}
	for _, g := range p.Grants {
		if g.OnBehalfOf == nil || g.Perm != perm || slices.ContainsFunc(out, func(d Delegator) bool { return d.UserID == *g.OnBehalfOf }) {
			continue
		}
		single := Principal{Grants: []Grant{g}}
		if single.Can(perm, r) {
			out = append(out, Delegator{UserID: *g.OnBehalfOf, Name: g.OnBehalfName})
		}
	}
	return out
}

func sameUser(a, b *uuid.UUID) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

// Roles: peran milik sendiri (tanpa delegasi). Dipakai untuk kewajiban MFA dan tampilan profil.
func (p *Principal) Roles() []string {
	var out []string
	for _, g := range p.Grants {
		if g.OnBehalfOf == nil && !slices.Contains(out, g.Role) {
			out = append(out, g.Role)
		}
	}
	return out
}

func (p *Principal) Permissions() []string {
	var out []string
	for _, g := range p.Grants {
		if !slices.Contains(out, g.Perm) {
			out = append(out, g.Perm)
		}
	}
	slices.Sort(out)
	return out
}
