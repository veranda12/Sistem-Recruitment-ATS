package recruitment

import (
	"testing"
	"time"

	"ats/db/sqlc"

	"github.com/google/uuid"
)

func TestEvaluateHistoryRules(t *testing.T) {
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	all := func(uuid.UUID, uuid.UUID) bool { return true }
	none := func(uuid.UUID, uuid.UUID) bool { return false }
	str := func(s string) *string { return &s }
	tm := func(t time.Time) *time.Time { return &t }
	rejected := func(track string, ago time.Duration) sqlc.ListOtherApplicationsOfCandidateRow {
		return sqlc.ListOtherApplicationsOfCandidateRow{ID: uuid.New(), Status: "rejected", JobTrack: track, StageEnteredAt: now.Add(-ago), JobTitle: "Lama"}
	}
	noShow := func(track, reason string, ago time.Duration) sqlc.ListCandidateNoShowsRow {
		return sqlc.ListCandidateNoShowsRow{ApplicationID: uuid.New(), Kind: "interview", Reason: reason, JobTrack: track, CreatedAt: now.Add(-ago), JobTitle: "Lama"}
	}
	former := func(rehire string, disc bool, track *string, valid *time.Time) *sqlc.FormerEmployee {
		return &sqlc.FormerEmployee{ID: uuid.New(), RehireStatus: rehire, DisciplinaryVerified: disc, DisciplinaryNote: "catatan rahasia",
			EvidenceRef: "SK-1", AffectedTrack: track, ValidUntil: valid, EndedOn: now.AddDate(-1, 0, 0), EndReason: "phk_disiplin"}
	}
	cases := []struct {
		name  string
		f     historyFacts
		cat   string
		rules []string
	}{
		{"bersih", historyFacts{}, CategoryGreen, nil},
		{"R-H1 dalam cooldown", historyFacts{Others: []sqlc.ListOtherApplicationsOfCandidateRow{rejected("OPERATOR", 30*day)}}, CategoryYellow, []string{"R-H1"}},
		{"ditolak track lain", historyFacts{Others: []sqlc.ListOtherApplicationsOfCandidateRow{rejected("STAFF", 30*day)}}, CategoryGreen, nil},
		{"ditolak lewat cooldown", historyFacts{Others: []sqlc.ListOtherApplicationsOfCandidateRow{rejected("OPERATOR", 200*day)}}, CategoryGreen, nil},
		{"R-H3 no-show tanpa konfirmasi", historyFacts{NoShows: []sqlc.ListCandidateNoShowsRow{noShow("OPERATOR", "tanpa_konfirmasi", 20*day)}}, CategoryYellow, []string{"R-H3"}},
		{"no-show sakit", historyFacts{NoShows: []sqlc.ListCandidateNoShowsRow{noShow("OPERATOR", "sakit", 20*day)}}, CategoryGreen, nil},
		{"no-show bounce email", historyFacts{NoShows: []sqlc.ListCandidateNoShowsRow{noShow("OPERATOR", "bounce_email", 2*day)}}, CategoryGreen, nil},
		{"no-show track lain", historyFacts{NoShows: []sqlc.ListCandidateNoShowsRow{noShow("MT_S1_D4", "tanpa_konfirmasi", 2*day)}}, CategoryGreen, nil},
		{"no-show lewat cooldown", historyFacts{NoShows: []sqlc.ListCandidateNoShowsRow{noShow("OPERATOR", "tanpa_konfirmasi", 200*day)}}, CategoryGreen, nil},
		{"R-H2 rehire perlu verifikasi", historyFacts{Former: former("perlu_verifikasi", false, nil, nil)}, CategoryYellow, []string{"R-H2"}},
		{"R-H2 rehire tidak", historyFacts{Former: former("tidak", false, nil, nil)}, CategoryYellow, []string{"R-H2"}},
		{"eks-karyawan eligible", historyFacts{Former: former("eligible", false, nil, nil)}, CategoryGreen, nil},
		{"R-H5 disiplin semua track", historyFacts{Former: former("tidak", true, nil, nil)}, CategoryRed, []string{"R-H5"}},
		{"R-H5 disiplin track sama", historyFacts{Former: former("tidak", true, str("OPERATOR"), nil)}, CategoryRed, []string{"R-H5"}},
		{"disiplin track lain -> R-H2", historyFacts{Former: former("tidak", true, str("STAFF"), nil)}, CategoryYellow, []string{"R-H2"}},
		{"disiplin kedaluwarsa + eligible", historyFacts{Former: former("eligible", true, nil, tm(now.AddDate(0, 0, -2)))}, CategoryGreen, nil},
		{"disiplin berlaku sampai hari ini (inklusif)", historyFacts{Former: former("tidak", true, nil, tm(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)))}, CategoryRed, []string{"R-H5"}},
		{"kombinasi Merah menang, semua alasan tampil", historyFacts{Former: former("tidak", true, nil, nil),
			Others: []sqlc.ListOtherApplicationsOfCandidateRow{rejected("OPERATOR", 10*day)}}, CategoryRed, []string{"R-H1", "R-H5"}},
		{"kombinasi dua Kuning", historyFacts{Former: former("perlu_verifikasi", false, nil, nil),
			NoShows: []sqlc.ListCandidateNoShowsRow{noShow("OPERATOR", "tanpa_konfirmasi", 5*day)}}, CategoryYellow, []string{"R-H3", "R-H2"}},
	}
	for _, c := range cases {
		c.f.Track, c.f.Months, c.f.Now = "OPERATOR", 6, now
		got := evaluateHistory(c.f, all)
		if got.Category != c.cat {
			t.Fatalf("%s: kategori %s, ingin %s", c.name, got.Category, c.cat)
		}
		rules := []string{}
		for _, r := range got.Reasons {
			rules = append(rules, r.BRDRule)
			if r.Category != CategoryYellow && r.Category != CategoryRed {
				t.Fatalf("%s: kategori alasan kosong: %+v", c.name, r)
			}
		}
		if len(rules) != len(c.rules) {
			t.Fatalf("%s: alasan %v, ingin %v", c.name, rules, c.rules)
		}
		for i := range rules {
			if rules[i] != c.rules[i] {
				t.Fatalf("%s: alasan %v, ingin %v", c.name, rules, c.rules)
			}
		}
	}
	// Rincian lamaran lain disembunyikan di luar scope; catatan disiplin disamarkan tanpa izin Merah.
	f := historyFacts{Track: "OPERATOR", Months: 6, Now: now, Former: former("tidak", true, nil, nil),
		NoShows: []sqlc.ListCandidateNoShowsRow{noShow("OPERATOR", "tanpa_konfirmasi", 5*day)}}
	h := evaluateHistory(f, none)
	for _, r := range h.Reasons {
		if r.Rule == RuleNoShowUnconfirmed && (r.Visible || r.ApplicationID != nil || r.JobTitle != "") {
			t.Fatalf("no-show di luar scope bocor: %+v", r)
		}
	}
	m := maskRestricted(h, false)
	for _, r := range m.Reasons {
		if r.Rule == RuleFormerRestricted && (r.DisciplinaryNote != "" || r.EvidenceRef != "" || !r.Masked) {
			t.Fatalf("catatan disiplin harus disamarkan: %+v", r)
		}
	}
	if u := maskRestricted(h, true); u.Reasons[len(u.Reasons)-1].DisciplinaryNote == "" {
		t.Fatal("pemegang izin Merah harus melihat catatan")
	}
	if h.Reasons[len(h.Reasons)-1].DisciplinaryNote == "" {
		t.Fatal("maskRestricted tidak boleh mengubah data asli")
	}
}

func TestValidateFormer(t *testing.T) {
	ok := formerReq{NIK: "3201-0145.0799 0001", FullName: "Budi", EndedOn: "2025-06-30", EndReason: "kontrak_habis", RehireStatus: "eligible"}
	if v, f := validateFormer(ok, true); len(f) != 0 || v.nik != "3201014507990001" {
		t.Fatalf("data sah ditolak: %v %q", f, v.nik)
	}
	str := func(s string) *string { return &s }
	cases := []struct {
		name  string
		edit  func(r *formerReq)
		field string
	}{
		{"NIK 15 digit", func(r *formerReq) { r.NIK = "320101450799000" }, "nik"},
		{"NIK huruf", func(r *formerReq) { r.NIK = "32010145079900AB" }, "nik"},
		{"nama kosong", func(r *formerReq) { r.FullName = " " }, "fullName"},
		{"tanggal salah", func(r *formerReq) { r.EndedOn = "30/06/2025" }, "endedOn"},
		{"alasan tidak dikenal", func(r *formerReq) { r.EndReason = "dipecat" }, "endReason"},
		{"rehire tidak dikenal", func(r *formerReq) { r.RehireStatus = "mungkin" }, "rehireStatus"},
		{"track tidak dikenal", func(r *formerReq) { r.AffectedTrack = str("SUPERVISOR") }, "affectedTrack"},
		{"berlaku sebelum berakhir", func(r *formerReq) { r.ValidUntil = str("2025-01-01") }, "validUntil"},
		{"disiplin tanpa bukti", func(r *formerReq) { r.DisciplinaryVerified, r.DisciplinaryNote = true, "Pelanggaran berat" }, "disciplinaryNote"},
		{"disiplin tanpa catatan", func(r *formerReq) { r.DisciplinaryVerified, r.EvidenceRef = true, "SK-1" }, "disciplinaryNote"},
	}
	for _, c := range cases {
		r := ok
		c.edit(&r)
		if _, f := validateFormer(r, true); f[c.field] == "" {
			t.Fatalf("%s: field %s harus ditolak, dapat %v", c.name, c.field, f)
		}
	}
	r := ok
	r.DisciplinaryVerified, r.DisciplinaryNote, r.EvidenceRef = true, "Pelanggaran K3 berat", "SK-12"
	if _, f := validateFormer(r, true); len(f) != 0 {
		t.Fatalf("disiplin berdasar harus diterima: %v", f)
	}
	if _, f := validateFormer(formerReq{FullName: "x", EndedOn: "2025-06-30", EndReason: "resign", RehireStatus: "tidak"}, false); len(f) != 0 {
		t.Fatalf("ubah tanpa NIK harus diterima: %v", f)
	}
}

func TestParseImport(t *testing.T) {
	semi := "\ufeffnik;nama;tanggal_berakhir;alasan_berakhir;status_rehire;disiplin_terverifikasi\n3201014507990001;Budi;2025-06-30;kontrak_habis;eligible;tidak\n3201014507990002;Sari;2025-01-31;phk_disiplin;tidak;ya\n"
	rows, err := parseImport(semi)
	if err != nil || len(rows) != 2 || rows[1].DisciplinaryVerified != true || rows[0].FullName != "Budi" {
		t.Fatalf("CSV titik koma: %v %+v", err, rows)
	}
	comma := "NIK,Nama,Tanggal_Berakhir,Alasan_Berakhir,Status_Rehire\n\"3201014507990003\",\"Andi, S.T.\",2024-12-31,resign,perlu_verifikasi\n"
	rows, err = parseImport(comma)
	if err != nil || len(rows) != 1 || rows[0].FullName != "Andi, S.T." {
		t.Fatalf("CSV koma + kutip: %v %+v", err, rows)
	}
	if _, err := parseImport("nik;nama\n1;2\n"); err == nil {
		t.Fatal("kolom wajib hilang harus ditolak")
	}
	if _, err := parseImport(""); err == nil {
		t.Fatal("CSV kosong harus ditolak")
	}
}
