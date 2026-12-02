package recruitment

import (
	"strings"
	"testing"
)

func TestValidateHRISMapping(t *testing.T) {
	if f := validateHRISMapping(defaultHRISMapping()); len(f) != 0 {
		t.Fatalf("mapping bawaan harus sah: %v", f)
	}
	cases := []struct {
		name  string
		cols  []hrisColumn
		field string
	}{
		{"kosong", nil, "items"},
		{"tanpa ref", []hrisColumn{{Field: "nik", Column: "NIK"}}, "items"},
		{"field asing", []hrisColumn{{Field: "ref", Column: "ref"}, {Field: "gaji", Column: "GAJI"}}, "items.1.field"},
		{"field ganda", []hrisColumn{{Field: "ref", Column: "ref"}, {Field: "nik", Column: "A"}, {Field: "nik", Column: "B"}}, "items.2.field"},
		{"kolom ganda beda huruf", []hrisColumn{{Field: "ref", Column: "ref"}, {Field: "nik", Column: "REF"}}, "items.1.column"},
		{"kolom diawali strip", []hrisColumn{{Field: "ref", Column: "ref"}, {Field: "nik", Column: "-NIK"}}, "items.1.column"},
		{"kolom dengan koma", []hrisColumn{{Field: "ref", Column: "ref"}, {Field: "nik", Column: "NIK,KTP"}}, "items.1.column"},
		{"kolom formula", []hrisColumn{{Field: "ref", Column: "=ref"}}, "items.0.column"},
		{"kolom terlalu panjang", []hrisColumn{{Field: "ref", Column: strings.Repeat("a", 65)}}, "items.0.column"},
	}
	for _, c := range cases {
		if f := validateHRISMapping(c.cols); f[c.field] == "" {
			t.Errorf("%s: galat %q tidak muncul (%v)", c.name, c.field, f)
		}
	}
	cols := []hrisColumn{{Field: " ref ", Column: " Referensi ", Required: false}}
	if f := validateHRISMapping(cols); len(f) != 0 || cols[0].Field != "ref" || cols[0].Column != "Referensi" || !cols[0].Required {
		t.Fatalf("ref harus dirapikan dan selalu wajib: %v %+v", f, cols[0])
	}
}

func TestHRISProblems(t *testing.T) {
	cols := []hrisColumn{{Field: "ref", Column: "ref", Required: true}, {Field: "nik", Column: "nik", Required: true},
		{Field: "npwp", Column: "npwp"}}
	vals := map[string]string{"nik": "3201014507990911"}
	if p := hrisProblems(cols, vals, "hired", 0); len(p) != 0 {
		t.Fatalf("data lengkap: %v", p)
	}
	p := hrisProblems(cols, map[string]string{"nik": "  "}, "active", 2)
	if len(p) != 3 || !strings.Contains(p[0], "hired") || !strings.Contains(p[1], "2 tugas") || !strings.Contains(p[2], "NIK") {
		t.Fatalf("kekurangan: %v", p)
	}
}

func TestHRISCSV(t *testing.T) {
	cols := []hrisColumn{{Field: "ref", Column: "REF"}, {Field: "full_name", Column: "Nama"}, {Field: "phone", Column: "HP"},
		{Field: "address", Column: "Alamat"}}
	rows := []map[string]string{{"ref": "r1", "full_name": "=HYPERLINK(\"x\")", "phone": "+6281234", "address": "Jl. A, No. 1"}}
	got := string(hrisCSV(cols, rows))
	want := "\ufeffREF,Nama,HP,Alamat\r\nr1,\"'=HYPERLINK(\"\"x\"\")\",+6281234,\"Jl. A, No. 1\"\r\n"
	if got != want {
		t.Fatalf("CSV:\n%q\nharap\n%q", got, want)
	}
	if r := hrisRecord(cols, rows[0]); r["Nama"] != "=HYPERLINK(\"x\")" || r["HP"] != "+6281234" {
		t.Fatalf("record API tidak boleh diubah: %v", r)
	}
}

func TestNormalizeAndParseHRISResults(t *testing.T) {
	ok := []hrisResultReq{{Status: "Berhasil", EmployeeID: " EMP/2026.01 "}, {Status: "GAGAL", EmployeeID: "X", Message: "NPWP ditolak"}}
	for i := range ok {
		if f := normalizeHRISResult(&ok[i]); len(f) != 0 {
			t.Fatalf("hasil sah %d: %v", i, f)
		}
	}
	if ok[0].Status != "migrated" || ok[0].EmployeeID != "EMP/2026.01" || ok[1].Status != "failed" || ok[1].EmployeeID != "" {
		t.Fatalf("normalisasi: %+v", ok)
	}
	bad := map[string]hrisResultReq{
		"status":     {Status: "sebagian"},
		"employeeId": {Status: "ok", EmployeeID: "EMP 1"},
		"message":    {Status: "error", Message: "x"},
	}
	for field, r := range bad {
		if f := normalizeHRISResult(&r); f[field] == "" {
			t.Errorf("galat %s tidak muncul: %v", field, f)
		}
	}

	rows, err := parseHRISResults("\ufeffReferensi;Status;No_Karyawan;Keterangan\r\nabc;berhasil;E1;\r\ndef;gagal;;Unit tidak dikenal\r\n")
	if err != nil || len(rows) != 2 || rows[0].Ref != "abc" || rows[0].EmployeeID != "E1" || rows[1].Message != "Unit tidak dikenal" {
		t.Fatalf("parse titik koma: %v %+v", err, rows)
	}
	if _, err := parseHRISResults("ref,employee_id\nabc,E1\n"); err == nil {
		t.Fatal("tanpa kolom status harus ditolak")
	}
	if _, err := parseHRISResults(""); err == nil {
		t.Fatal("berkas kosong harus ditolak")
	}
}
