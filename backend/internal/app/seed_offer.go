package app

import (
	"context"

	"ats/db/sqlc"

	"github.com/google/uuid"
)

// Template kontrak dan checklist onboarding fiktif (pekerjaan 2-6). Isi template contoh, bukan nasihat hukum: pelanggan
// wajib meminta Legal meninjau dan menerbitkan versinya sendiri. Draf disunting hr.ops, diterbitkan admin (empat mata).
var seedContractTemplates = []struct{ kind, track, title, body string }{
	{"offering_letter", "", "Offering Letter Umum", `Nomor: {{nomor}}
{{tanggal}}

Kepada Yth. {{nama}}

Dengan hormat,

Terima kasih atas partisipasi Anda dalam proses rekrutmen {{organisasi}}. Kami dengan senang hati menawarkan posisi berikut:

Jabatan: {{jabatan}}
Departemen: {{departemen}}
Lokasi kerja: {{lokasi}}
Jenis perjanjian kerja: {{jenis_kontrak}}
Tanggal mulai bekerja: {{tanggal_bergabung}}

Ketentuan yang ditawarkan:
{{ketentuan}}

Mohon berikan jawaban melalui portal kandidat paling lambat {{batas_jawaban}}. Setelah Anda menerima penawaran ini, tim HR akan menyiapkan perjanjian kerja untuk ditandatangani.

Hormat kami,
Human Resources {{organisasi}}`},
	{"offering_letter", "MT_S1_D4", "Offering Letter Management Trainee", `Nomor: {{nomor}}
{{tanggal}}

Kepada Yth. {{nama}}

Dengan hormat,

Selamat, Anda terpilih mengikuti program {{program}} di {{organisasi}}. Kami menawarkan posisi berikut:

Jabatan: {{jabatan}}
Unit penempatan awal: {{departemen}}
Lokasi kerja: {{lokasi}}
Jenis perjanjian kerja: {{jenis_kontrak}}
Tanggal mulai program: {{tanggal_bergabung}}

Selama program, Anda menjalani rotasi antar unit dengan pendampingan mentor sesuai kurikulum Management Trainee.

Ketentuan yang ditawarkan:
{{ketentuan}}

Mohon berikan jawaban melalui portal kandidat paling lambat {{batas_jawaban}}.

Hormat kami,
Human Resources {{organisasi}}`},
	{"pkwt", "", "Perjanjian Kerja Waktu Tertentu (contoh)", `PERJANJIAN KERJA WAKTU TERTENTU
Nomor: {{nomor}}

Pada tanggal {{tanggal}}, yang bertanda tangan di bawah ini:

1. {{organisasi}}, selanjutnya disebut Perusahaan.
2. Nama: {{nama}}
   NIK: {{nik}}
   Alamat: {{alamat}}
   selanjutnya disebut Pekerja.

Pasal 1. Jabatan dan penempatan
Pekerja dipekerjakan sebagai {{jabatan}} pada {{departemen}}, lokasi {{lokasi}}.

Pasal 2. Jangka waktu
Perjanjian ini berlaku {{lama_kontrak}}, terhitung sejak {{tanggal_bergabung}} sampai dengan {{tanggal_berakhir}}.

Pasal 3. Upah dan fasilitas
{{ketentuan}}

Pasal 4. Lain-lain
Hal yang belum diatur mengikuti peraturan perusahaan dan peraturan perundang-undangan yang berlaku.

Perusahaan                                   Pekerja


(..............................)             ({{nama}})`},
	{"pkwtt", "", "Perjanjian Kerja Waktu Tidak Tertentu (contoh)", `PERJANJIAN KERJA WAKTU TIDAK TERTENTU
Nomor: {{nomor}}

Pada tanggal {{tanggal}}, yang bertanda tangan di bawah ini:

1. {{organisasi}}, selanjutnya disebut Perusahaan.
2. Nama: {{nama}}
   NIK: {{nik}}
   Alamat: {{alamat}}
   selanjutnya disebut Pekerja.

Pasal 1. Jabatan dan penempatan
Pekerja dipekerjakan sebagai {{jabatan}} pada {{departemen}}, lokasi {{lokasi}}, terhitung sejak {{tanggal_bergabung}}.

Pasal 2. Masa percobaan
Masa percobaan paling lama 3 bulan sesuai peraturan perundang-undangan.

Pasal 3. Upah dan fasilitas
{{ketentuan}}

Perusahaan                                   Pekerja


(..............................)             ({{nama}})`},
}

var seedOnboardingTasks = []struct {
	track, label, desc string
	required           bool
}{
	{"", "Verifikasi dokumen asli (KTP, KK, ijazah)", "Cocokkan dokumen asli dengan data lamaran; jangan menyimpan salinan di luar sistem.", true},
	{"", "Kontrak bertanda tangan diarsipkan", "Kontrak basah disimpan di arsip HR sesuai nomor arsip yang dicatat.", true},
	{"", "Pembuatan kartu identitas karyawan", "", true},
	{"", "Orientasi perusahaan", "Jadwal orientasi hari pertama.", false},
	{"OPERATOR", "Pembagian seragam dan APD", "Sesuai ukuran seragam dan sepatu dari data karyawan.", true},
	{"OPERATOR", "Induksi K3 lini produksi", "", true},
	{"MT_S1_D4", "Penetapan mentor dan jadwal rotasi MT", "", true},
}

func seedOffers(ctx context.Context, q *sqlc.Queries, orgID, drafter, publisher uuid.UUID) error {
	for _, t := range seedContractTemplates {
		if _, err := q.InsertContractTemplateDraft(ctx, sqlc.InsertContractTemplateDraftParams{OrgID: orgID, Kind: t.kind, Track: t.track,
			Title: t.title, Body: t.body, Note: "Contoh dari seed", UpdatedBy: drafter}); err != nil {
			return err
		}
		if _, err := q.InsertContractTemplate(ctx, sqlc.InsertContractTemplateParams{OrgID: orgID, Kind: t.kind, Track: t.track, Version: 1,
			Title: t.title, Body: t.body, Note: "Contoh dari seed", DraftedBy: drafter, PublishedBy: publisher}); err != nil {
			return err
		}
	}
	for i, t := range seedOnboardingTasks {
		if _, err := q.InsertOnboardingTaskTemplate(ctx, sqlc.InsertOnboardingTaskTemplateParams{OrgID: orgID, Track: t.track, Label: t.label,
			Description: t.desc, Required: t.required, SortOrder: int32(i * 10), Actor: publisher}); err != nil {
			return err
		}
	}
	return nil
}
