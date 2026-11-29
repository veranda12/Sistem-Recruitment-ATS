package recruitment

import (
	"time"

	"ats/db/sqlc"

	"github.com/google/uuid"
)

// Kategori histori lamaran (BRD 4.2, Lampiran B.4 R-H1). Hanya informasi untuk peninjau: tidak memblokir, tidak
// menolak otomatis, dan tidak mengubah status lamaran. Kategori Merah tidak tersedia (butuh data disiplin eks-karyawan).

// DefaultCooldownMonths dipakai bila history.cooldown_months.<TRACK> belum diatur.
const DefaultCooldownMonths = 6

type historyReason struct {
	Rule           string     `json:"rule"` // rejected_in_cooldown
	Track          string     `json:"track"`
	RejectedAt     time.Time  `json:"rejectedAt"`
	CooldownUntil  time.Time  `json:"cooldownUntil"`
	CooldownMonths int        `json:"cooldownMonths"`
	SettingVersion int32      `json:"settingVersion"` // 0 = nilai bawaan, belum pernah diatur
	Visible        bool       `json:"visible"`        // false = lamaran di luar scope staf: hanya track dan tanggal
	ApplicationID  *uuid.UUID `json:"applicationId,omitempty"`
	JobTitle       string     `json:"jobTitle,omitempty"`
	Stage          string     `json:"stage,omitempty"`
}

type historyCategory struct {
	Category string          `json:"category"` // HIJAU | KUNING
	Reasons  []historyReason `json:"reasons"`
	Note     string          `json:"note"`
}

// categorize menghitung kategori dari SEMUA lamaran lain kandidat (scope staf tidak mengubah kategori). Pemicu Kuning:
// lamaran ditolak di track yang sama dan waktu ditolak (stage_entered_at tahap akhir) masih dalam masa cooldown.
// Lamaran ditarik, diterima, atau masih aktif tidak memicu Kuning. canSee menentukan detail yang boleh ditampilkan.
func categorize(track string, others []sqlc.ListOtherApplicationsOfCandidateRow, canSee func(sqlc.ListOtherApplicationsOfCandidateRow) bool,
	months int, settingVersion int32, now time.Time) historyCategory {
	out := historyCategory{Category: "HIJAU", Reasons: []historyReason{},
		Note: "Perlu ditinjau manusia; bukan penolakan otomatis."}
	for _, o := range others {
		if o.Status != "rejected" || o.JobTrack != track {
			continue
		}
		until := o.StageEnteredAt.AddDate(0, months, 0)
		if !until.After(now) {
			continue
		}
		r := historyReason{Rule: "rejected_in_cooldown", Track: o.JobTrack, RejectedAt: o.StageEnteredAt, CooldownUntil: until,
			CooldownMonths: months, SettingVersion: settingVersion}
		if canSee(o) {
			id := o.ID
			r.Visible, r.ApplicationID, r.JobTitle, r.Stage = true, &id, o.JobTitle, o.LastFromStage
		}
		out.Reasons = append(out.Reasons, r)
	}
	if len(out.Reasons) > 0 {
		out.Category = "KUNING"
	}
	return out
}
