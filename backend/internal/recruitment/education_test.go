package recruitment

import (
	"strings"
	"testing"
)

func TestEducationShortfall(t *testing.T) {
	s := func(v string) *string { return &v }
	f := func(v float64) *float64 { return &v }
	edu := func(level string, gpa *float64) educationDTO { return educationDTO{Level: level, GPA: gpa} }
	cases := []struct {
		name   string
		minEdu *string
		minGPA *float64
		edu    []educationDTO
		ok     bool
		want   string // potongan pesan bila tidak memenuhi
	}{
		{"tanpa syarat", nil, nil, nil, true, ""},
		{"S1 untuk S1_D4", s("S1_D4"), nil, []educationDTO{edu("S1", nil)}, true, ""},
		{"D4 setara S1", s("S1_D4"), nil, []educationDTO{edu("D4", nil)}, true, ""},
		{"S3 di atas S2", s("S2"), nil, []educationDTO{edu("S3", nil)}, true, ""},
		{"D3 untuk S1_D4", s("S1_D4"), nil, []educationDTO{edu("SMA", nil), edu("D3", nil)}, false, "pendidikan tertinggi di profil Anda D3"},
		{"SMK untuk SMA_SMK", s("SMA_SMK"), nil, []educationDTO{edu("SMK", nil)}, true, ""},
		{"Lainnya tidak memenuhi", s("SMA_SMK"), nil, []educationDTO{edu("Lainnya", nil)}, false, "belum ada riwayat pendidikan yang diakui"},
		{"tanpa riwayat", s("D3"), nil, nil, false, "belum ada riwayat"},
		{"IPK cukup", s("S1_D4"), f(3), []educationDTO{edu("S1", f(3.25))}, true, ""},
		{"IPK tepat batas", s("S1_D4"), f(3), []educationDTO{edu("S1", f(3))}, true, ""},
		{"IPK kurang", s("S1_D4"), f(3), []educationDTO{edu("S1", f(2.75))}, false, "IPK tertinggi di profil Anda 2,75"},
		{"IPK kosong", s("S1_D4"), f(3), []educationDTO{edu("S1", nil)}, false, "IPK belum diisi"},
		{"IPK dari jenjang yang memenuhi saja", s("S1_D4"), f(3), []educationDTO{edu("D3", f(3.9)), edu("S1", f(2.5))}, false, "2,50"},
		{"IPK terbaik dari beberapa jenjang memenuhi", s("S1_D4"), f(3), []educationDTO{edu("S1", f(2.5)), edu("S2", f(3.6))}, true, ""},
	}
	for _, c := range cases {
		got := educationShortfall(c.minEdu, c.minGPA, c.edu)
		if c.ok && got != "" {
			t.Errorf("%s: harap memenuhi, dapat %q", c.name, got)
		}
		if !c.ok && (got == "" || !strings.Contains(got, c.want)) {
			t.Errorf("%s: harap pesan memuat %q, dapat %q", c.name, c.want, got)
		}
	}
}
