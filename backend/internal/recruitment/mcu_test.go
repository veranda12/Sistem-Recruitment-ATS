package recruitment

import (
	"testing"
	"time"
)

func TestValidateReferral(t *testing.T) {
	now := time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)
	ok := referralReq{Kind: "awal", ScheduledAt: now.Add(24 * time.Hour), Timezone: "Asia/Jakarta", ReferralValidUntil: "2026-12-09"}
	if _, f := validateReferral(ok, now); len(f) != 0 {
		t.Fatalf("rujukan sah ditolak: %v", f)
	}
	cases := map[string]func(r *referralReq){
		"kind":               func(r *referralReq) { r.Kind = "berkala" },
		"timezone":           func(r *referralReq) { r.Timezone = "Mars/Olympus" },
		"scheduledAt":        func(r *referralReq) { r.ScheduledAt = now.Add(-time.Hour) },
		"referralValidUntil": func(r *referralReq) { r.ReferralValidUntil = "2026-12-01" }, // sebelum tanggal jadwal (2 Des WIB)
	}
	for field, mut := range cases {
		r := ok
		mut(&r)
		if _, f := validateReferral(r, now); f[field] == "" {
			t.Errorf("%s harus ditolak: %v", field, f)
		}
	}
	far := ok
	far.ReferralValidUntil = "2027-03-03" // > 90 hari
	if _, f := validateReferral(far, now); f["referralValidUntil"] == "" {
		t.Error("masa berlaku lebih dari 90 hari harus ditolak")
	}
	// Tanggal jadwal dihitung di zona waktu rujukan: 2 Des 23.30 WIB = 2 Des 16.30 UTC, berlaku s.d. 2 Des sah.
	late := ok
	late.ScheduledAt = time.Date(2026, 12, 2, 16, 30, 0, 0, time.UTC)
	late.ReferralValidUntil = "2026-12-02"
	if _, f := validateReferral(late, now); len(f) != 0 {
		t.Errorf("tanggal lokal jadwal: %v", f)
	}
}

func TestValidateResult(t *testing.T) {
	today := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	base := resultReq{FitStatus: "fit", ExaminedOn: "2026-11-30", AuthorizedRef: "KSA/1/2026"}
	if _, until, f := validateResult(&base, today); len(f) != 0 || until != nil {
		t.Fatalf("hasil fit sah ditolak: %v", f)
	}
	cases := []struct {
		name  string
		mut   func(r *resultReq)
		field string
	}{
		{"status tak dikenal", func(r *resultReq) { r.FitStatus = "baik" }, "fitStatus"},
		{"fit dengan pembatasan tanpa isi", func(r *resultReq) { r.FitStatus = "fit_restricted"; r.RestrictionSummary = "  " }, "restrictionSummary"},
		{"fit memuat pembatasan", func(r *resultReq) { r.RestrictionSummary = "Tidak boleh shift malam" }, "restrictionSummary"},
		{"pembatasan terlalu panjang", func(r *resultReq) { r.FitStatus = "unfit"; r.RestrictionSummary = string(make([]rune, 501)) }, "restrictionSummary"},
		{"tanggal periksa masa depan", func(r *resultReq) { r.ExaminedOn = "2026-12-02" }, "examinedOn"},
		{"berlaku sebelum periksa", func(r *resultReq) { r.ResultValidUntil = "2026-11-01" }, "resultValidUntil"},
		{"nomor surat kosong", func(r *resultReq) { r.AuthorizedRef = "" }, "authorizedRef"},
	}
	for _, c := range cases {
		r := base
		c.mut(&r)
		if _, _, f := validateResult(&r, today); f[c.field] == "" {
			t.Errorf("%s: %s harus ditolak (%v)", c.name, c.field, f)
		}
	}
	r := resultReq{FitStatus: "fit_restricted", RestrictionSummary: " Tidak bekerja di ketinggian ", ExaminedOn: "2026-12-01", ResultValidUntil: "2027-12-01", AuthorizedRef: "KSA/2"}
	_, until, f := validateResult(&r, today)
	if len(f) != 0 || until == nil || r.RestrictionSummary != "Tidak bekerja di ketinggian" {
		t.Fatalf("fit dengan pembatasan sah: %v %v %q", f, until, r.RestrictionSummary)
	}
}
