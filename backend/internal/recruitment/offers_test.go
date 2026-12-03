package recruitment

import (
	"strings"
	"testing"
	"time"
)

const pkwtOK = `{{nomor}} {{nama}} {{nik}} {{alamat}} {{jabatan}} {{departemen}} {{tanggal_bergabung}} {{lama_kontrak}} {{tanggal_berakhir}} {{ketentuan}}`

func TestValidateContractTemplate(t *testing.T) {
	if f := validateContractTemplate("pkwt", "", "PKWT", pkwtOK, ""); len(f) > 0 {
		t.Fatalf("template sah ditolak: %v", f)
	}
	cases := []struct{ name, kind, track, body, field, want string }{
		{"jenis tak dikenal", "kontrak", "", pkwtOK, "kind", "Pilih jenis"},
		{"track tak dikenal", "pkwt", "direksi", pkwtOK, "track", "Track tidak dikenal"},
		{"placeholder tak dikenal", "pkwt", "", pkwtOK + " {{gaji}}", "body", "{{gaji}} tidak dikenal"},
		{"wajib hilang", "pkwt", "", strings.Replace(pkwtOK, "{{nik}}", "", 1), "body", "{{nik}} wajib"},
		{"pkwtt tanpa lama kontrak", "pkwtt", "", pkwtOK, "body", "tidak berlaku untuk PKWTT"},
		{"offering wajib batas jawaban", "offering_letter", "", "{{nama}} {{jabatan}} {{tanggal_bergabung}} {{ketentuan}}", "body", "{{batas_jawaban}} wajib"},
		{"kosong", "pkwt", "", "  ", "body", "wajib diisi"},
	}
	for _, c := range cases {
		f := validateContractTemplate(c.kind, c.track, "Judul", c.body, "")
		if !strings.Contains(f[c.field], c.want) {
			t.Errorf("%s: %s = %q, ingin memuat %q", c.name, c.field, f[c.field], c.want)
		}
	}
	// Spasi di dalam kurung kurawal tetap dikenali.
	if got := placeholdersOf("{{ nama }} {{nama}}"); len(got) != 1 || got[0] != "nama" {
		t.Fatalf("placeholdersOf = %v", got)
	}
}

func TestRenderContractKeepsNIKAndBlocksInjection(t *testing.T) {
	out := renderContract("Nama {{nama}}, NIK {{ nik }}, ketentuan {{ketentuan}}", map[string]string{
		"nama": "Nadia", "nik": "3201234567890123", "ketentuan": "Gaji {{nik}}",
	})
	if strings.Contains(out, "3201234567890123") {
		t.Fatal("NIK tidak boleh dirender ke dokumen beku")
	}
	if strings.Count(out, nikToken) != 1 {
		t.Fatalf("token NIK harus tepat satu (isian tidak boleh membentuk placeholder): %q", out)
	}
	if got := fillNIK(out, "3201********0123"); !strings.Contains(got, "NIK 3201********0123,") {
		t.Fatalf("fillNIK = %q", got)
	}
	if miss := missingValues("{{nama}} {{alamat}} {{nik}}", map[string]string{"nama": "A", "alamat": " "}); len(miss) != 1 || miss[0] != "alamat" {
		t.Fatalf("missingValues = %v", miss)
	}
	if dateID(time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)) != "1 Februari 2027" {
		t.Fatal("format tanggal Indonesia salah")
	}
}

func TestValidateOffer(t *testing.T) {
	today := time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC)
	m := int32(12)
	r := offerReq{ContractType: "pkwt", ContractMonths: &m, JoinDate: "2027-02-01", RespondBy: "2027-01-15", Terms: "Gaji pokok grade 2A"}
	_, _, end, f := validateOffer(&r, today)
	if len(f) > 0 || end == nil || end.Format("2006-01-02") != "2028-01-31" {
		t.Fatalf("offer sah: f=%v end=%v", f, end)
	}
	zero, big := int32(0), int32(61)
	cases := []struct {
		name  string
		mod   func(*offerReq)
		field string
	}{
		{"pkwt tanpa bulan", func(o *offerReq) { o.ContractMonths = nil }, "contractMonths"},
		{"pkwt 0 bulan", func(o *offerReq) { o.ContractMonths = &zero }, "contractMonths"},
		{"pkwt 61 bulan", func(o *offerReq) { o.ContractMonths = &big }, "contractMonths"},
		{"pkwtt dengan bulan", func(o *offerReq) { o.ContractType = "pkwtt" }, "contractMonths"},
		{"jenis salah", func(o *offerReq) { o.ContractType = "harian" }, "contractType"},
		{"bergabung lampau", func(o *offerReq) { o.JoinDate = "2027-01-03" }, "joinDate"},
		{"bergabung > 1 tahun", func(o *offerReq) { o.JoinDate = "2028-01-05" }, "joinDate"},
		{"batas jawaban lampau", func(o *offerReq) { o.RespondBy = "2027-01-03" }, "respondBy"},
		{"batas jawaban sesudah bergabung", func(o *offerReq) { o.RespondBy = "2027-02-02" }, "respondBy"},
		{"ketentuan pendek", func(o *offerReq) { o.Terms = " ab " }, "terms"},
	}
	for _, c := range cases {
		x := r
		c.mod(&x)
		if _, _, _, f := validateOffer(&x, today); f[c.field] == "" {
			t.Errorf("%s: field %s tidak ditolak (%v)", c.name, c.field, f)
		}
	}
	pkwtt := offerReq{ContractType: "pkwtt", JoinDate: "2027-01-04", RespondBy: "2027-01-04", Terms: "Gaji pokok grade 3"}
	if _, _, end, f := validateOffer(&pkwtt, today); len(f) > 0 || end != nil {
		t.Fatalf("pkwtt hari ini sah: f=%v end=%v", f, end)
	}
}

func TestValidateOnboarding(t *testing.T) {
	shoe := int16(42)
	ok := onboardingReq{BankName: "Bank Contoh", BankAccountHolder: "Nadia", BankAccount: "123-456 7890", BpjsTk: "12345678901",
		BpjsKes: "1234567890123", Npwp: "12.345.678.9-012.345", UniformSize: "L", ShoeSize: &shoe, EmergencyName: "Ibu",
		EmergencyPhone: "+6281234567890"}
	x := ok
	if f := validateOnboarding(&x, false); len(f) > 0 {
		t.Fatalf("data sah ditolak: %v", f)
	}
	if x.BankAccount != "1234567890" || x.Npwp != "123456789012345" || last4(x.BankAccount) != "7890" {
		t.Fatalf("normalisasi gagal: %+v", x)
	}
	small := int16(20)
	cases := []struct {
		name       string
		mod        func(*onboardingReq)
		hasAccount bool
		field      string
	}{
		{"rekening wajib pertama kali", func(o *onboardingReq) { o.BankAccount = "" }, false, "bankAccount"},
		{"rekening huruf", func(o *onboardingReq) { o.BankAccount = "12345A" }, false, "bankAccount"},
		{"bpjs tk 10 digit", func(o *onboardingReq) { o.BpjsTk = "1234567890" }, false, "bpjsTk"},
		{"bpjs kes 12 digit", func(o *onboardingReq) { o.BpjsKes = "123456789012" }, false, "bpjsKes"},
		{"npwp 14 digit", func(o *onboardingReq) { o.Npwp = "12345678901234" }, false, "npwp"},
		{"seragam salah", func(o *onboardingReq) { o.UniformSize = "XXXXL" }, false, "uniformSize"},
		{"sepatu 20", func(o *onboardingReq) { o.ShoeSize = &small }, false, "shoeSize"},
		{"telepon darurat", func(o *onboardingReq) { o.EmergencyPhone = "0812" }, false, "emergencyPhone"},
		{"nama bank", func(o *onboardingReq) { o.BankName = "" }, false, "bankName"},
	}
	for _, c := range cases {
		y := ok
		c.mod(&y)
		if f := validateOnboarding(&y, c.hasAccount); f[c.field] == "" {
			t.Errorf("%s: field %s tidak ditolak (%v)", c.name, c.field, f)
		}
	}
	// Rekening kosong boleh bila sudah tersimpan (nilai lama dipertahankan); nomor opsional boleh kosong.
	y := ok
	y.BankAccount, y.BpjsTk, y.BpjsKes, y.Npwp = "", "", "", ""
	if f := validateOnboarding(&y, true); len(f) > 0 {
		t.Fatalf("pembaruan tanpa mengetik ulang rekening ditolak: %v", f)
	}
}
