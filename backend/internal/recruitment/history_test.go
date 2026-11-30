package recruitment

import (
	"testing"
	"time"

	"ats/db/sqlc"
)

func TestCategorize(t *testing.T) {
	now := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	ago := func(months int) time.Time { return now.AddDate(0, -months, 0) }
	row := func(status, track string, at time.Time) sqlc.ListOtherApplicationsOfCandidateRow {
		return sqlc.ListOtherApplicationsOfCandidateRow{Status: status, JobTrack: track, StageEnteredAt: at, JobTitle: "Lowongan lain", LastFromStage: "Tes Dasar"}
	}
	all := func(sqlc.ListOtherApplicationsOfCandidateRow) bool { return true }
	none := func(sqlc.ListOtherApplicationsOfCandidateRow) bool { return false }

	cases := []struct {
		name   string
		others []sqlc.ListOtherApplicationsOfCandidateRow
		months int
		want   string
	}{
		{"tanpa lamaran lain", nil, 6, "HIJAU"},
		{"ditolak 2 bulan lalu, track sama", []sqlc.ListOtherApplicationsOfCandidateRow{row("rejected", "OPERATOR", ago(2))}, 6, "KUNING"},
		{"ditolak 2 bulan lalu, track lain", []sqlc.ListOtherApplicationsOfCandidateRow{row("rejected", "MT_S1_D4", ago(2))}, 6, "HIJAU"},
		{"ditolak 7 bulan lalu, cooldown 6", []sqlc.ListOtherApplicationsOfCandidateRow{row("rejected", "OPERATOR", ago(7))}, 6, "HIJAU"},
		{"ditolak 7 bulan lalu, cooldown 12", []sqlc.ListOtherApplicationsOfCandidateRow{row("rejected", "OPERATOR", ago(7))}, 12, "KUNING"},
		{"tepat berakhir cooldown", []sqlc.ListOtherApplicationsOfCandidateRow{row("rejected", "OPERATOR", ago(6))}, 6, "HIJAU"},
		{"ditarik tidak memicu", []sqlc.ListOtherApplicationsOfCandidateRow{row("withdrawn", "OPERATOR", ago(1))}, 6, "HIJAU"},
		{"diterima tidak memicu", []sqlc.ListOtherApplicationsOfCandidateRow{row("hired", "OPERATOR", ago(1))}, 6, "HIJAU"},
		{"aktif tidak memicu", []sqlc.ListOtherApplicationsOfCandidateRow{row("active", "OPERATOR", ago(1))}, 6, "HIJAU"},
	}
	for _, c := range cases {
		got := categorize("OPERATOR", c.others, all, c.months, 3, now)
		if got.Category != c.want {
			t.Errorf("%s: %s, harap %s", c.name, got.Category, c.want)
		}
		if got.Note == "" {
			t.Errorf("%s: catatan peninjauan manusia wajib ada", c.name)
		}
	}

	two := []sqlc.ListOtherApplicationsOfCandidateRow{row("rejected", "OPERATOR", ago(1)), row("rejected", "OPERATOR", ago(3))}
	got := categorize("OPERATOR", two, all, 6, 3, now)
	if len(got.Reasons) != 2 || got.Reasons[0].SettingVersion != 3 || got.Reasons[0].CooldownMonths != 6 || got.Reasons[0].Stage != "Tes Dasar" || !got.Reasons[0].Visible {
		t.Fatalf("semua rule yang terpicu harus tampil dengan versi pengaturan dan tahap: %+v", got.Reasons)
	}
	hidden := categorize("OPERATOR", two[:1], none, 6, 0, now)
	r := hidden.Reasons[0]
	if hidden.Category != "KUNING" || r.Visible || r.ApplicationID != nil || r.JobTitle != "" || r.Stage != "" || r.Track != "OPERATOR" || r.RejectedAt.IsZero() {
		t.Fatalf("lamaran di luar scope: kategori tetap, detail hanya track dan tanggal: %+v", r)
	}
}
