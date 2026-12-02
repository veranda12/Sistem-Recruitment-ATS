package recruitment

import (
	"testing"
	"time"

	"ats/internal/workflow"
)

func day(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestAgeOn(t *testing.T) {
	cases := []struct {
		bd, now string
		want    int
	}{
		{"2000-12-02", "2026-12-02", 26},
		{"2000-12-03", "2026-12-02", 25},
		{"2000-02-29", "2026-02-28", 25},
		{"2000-02-29", "2026-03-01", 26},
		{"1996-01-01", "2026-12-31", 30},
	}
	for _, c := range cases {
		if got := ageOn(day(c.bd), day(c.now)); got != c.want {
			t.Errorf("ageOn(%s, %s) = %d, mau %d", c.bd, c.now, got, c.want)
		}
	}
}

func TestExperienceMonthsMergesOverlap(t *testing.T) {
	now := day("2026-12-02")
	end := func(s string) *string { return &s }
	xs := []experienceDTO{
		{StartDate: "2020-01-01", EndDate: end("2021-01-01")},
		{StartDate: "2020-07-01", EndDate: end("2021-07-01")}, // tumpang tindih 6 bulan dengan yang pertama
		{StartDate: "2025-12-02", IsCurrent: true},
		{StartDate: "2019-01-01"},                  // tanpa tanggal selesai, bukan saat ini: tidak dihitung
		{StartDate: "2030-01-01", IsCurrent: true}, // mulai di masa depan: tidak dihitung
	}
	m, ok := experienceMonths(xs, now)
	if !ok || m != 29 { // 2020-01..2021-07 = 18 bulan + 12 bulan, dibulatkan ke bawah atas hari
		t.Fatalf("experienceMonths = %d (ok=%v), mau 29", m, ok)
	}
	if _, ok := experienceMonths(nil, now); ok {
		t.Error("tanpa pengalaman harus ok=false (fakta kosong)")
	}
}

func TestProfileFacts(t *testing.T) {
	gpa := func(v float64) *float64 { return &v }
	year := func(v int32) *int32 { return &v }
	bd := "1999-06-15"
	p := &profileDTO{BirthDate: &bd, City: " Kota Bekasi ", Education: []educationDTO{
		{Level: "SMK", Major: "Teknik Mesin"},
		{Level: "D4", Major: "Teknik Elektro", GPA: gpa(3.1), EndYear: year(2020)},
		{Level: "S1", Major: "Teknik Industri", GPA: gpa(3.4), EndYear: year(2019)},
		{Level: "Lainnya", Major: "Kursus"},
	}}
	minEdu := "S1_D4"
	f := workflow.Facts{}
	profileFacts(f, p, &minEdu, gpa(3.5), day("2026-12-02"))
	want := map[string]any{"candidate.age": float64(27), "candidate.city": " Kota Bekasi ", "education.level": "S1_D4",
		"education.gpa": 3.4, "education.major": "Teknik Industri", "education.meets_job_minimum": false}
	for k, v := range want {
		if f[k] != v {
			t.Errorf("%s = %v, mau %v", k, f[k], v)
		}
	}
	if _, ok := f["candidate.experience_months"]; ok {
		t.Error("tanpa pengalaman, fakta lama pengalaman harus kosong")
	}

	// Profil kosong: hanya syarat pendidikan lowongan (tanpa syarat = terpenuhi) yang menjadi fakta.
	f = workflow.Facts{}
	profileFacts(f, &profileDTO{}, nil, nil, day("2026-12-02"))
	if len(f) != 1 || f["education.meets_job_minimum"] != true {
		t.Fatalf("profil kosong menghasilkan %v", f)
	}
	for k := range want {
		if _, ok := workflow.Fields[k]; !ok {
			t.Errorf("fakta %s tidak ada di allowlist workflow", k)
		}
	}
}
