package recruitment

import (
	"testing"

	"ats/internal/auth"
)

func TestApprovalLevels(t *testing.T) {
	cases := []struct {
		headcount int32
		min       int
		want      int16
	}{
		{1, 10, 1}, {9, 10, 1}, {10, 10, 2}, {1000, 10, 2},
		{1, 1, 2},       // ambang 1: semua PTK wajib Manajemen
		{1000, 0, 1},    // ambang 0: level Manajemen tidak dipakai
		{500, 1000, 1},  // di bawah ambang tertinggi
		{1000, 1000, 2}, // tepat di ambang
	}
	for _, c := range cases {
		if got := approvalLevelsFor(c.headcount, c.min); got != c.want {
			t.Errorf("approvalLevelsFor(%d, %d) = %d, ingin %d", c.headcount, c.min, got, c.want)
		}
	}
	if levelPerm(1) != auth.PermRequisitionsApprove || levelPerm(2) != auth.PermRequisitionsMgmt {
		t.Error("izin per level")
	}
	if got := levelStageName(1, 1); got != "Persetujuan PTK" {
		t.Errorf("satu level: %q", got)
	}
	if got := levelStageName(2, 2); got != "Persetujuan PTK level 2 dari 2 (Manajemen)" {
		t.Errorf("level 2: %q", got)
	}
}
