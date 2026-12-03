# Manual Admin

## Akun Super Admin pertama (produksi)

Produksi tidak memakai seed dan tidak memiliki sandi default. Prosedur (DBA + calon admin, didokumentasikan di register serah terima):
1. Jalankan migrasi (`bin/migrate up`).
2. Buat organisasi, unit, lokasi, katalog permission, peran, dan workflow awal dengan skrip SQL yang ditinjau bersama (templat: `backend/internal/app/seed.go` tanpa data fiktif).
3. Buat baris user staf dengan `password_hash` acak yang tidak dapat dipakai, beri penugasan `super_admin` seluruh organisasi.
4. Kirim tautan atur sandi: minta calon admin membuka *Lupa kata sandi* di `/lupa-sandi` dengan emailnya.
5. Admin login, mengaktifkan verifikasi dua langkah (wajib untuk peran ini di produksi), lalu membuat akun staf lain dari UI.

## Pengguna dan peran (`/staf/pengguna`)

- *Tambah pengguna*: akun dibuat tanpa sandi; pengguna menerima email untuk mengatur sandi.
- *Beri peran*: pilih peran dan unit (kosong = seluruh organisasi). Peran Super Admin hanya dapat diberikan pemegang `roles.manage` dan selalu se-organisasi.
- *Cabut*: berlaku pada permintaan berikutnya pengguna tersebut. Super Admin aktif terakhir tidak dapat dicabut atau dinonaktifkan.
- *Nonaktifkan*: mencabut semua sesi.
- *Reset MFA* (perangkat hilang): `POST /api/v1/admin/users/{id}/mfa-reset` dengan alasan verifikasi identitas; tidak untuk akun sendiri; mencabut sesi target. Tombol UI tersedia di halaman pengguna.
- *Matriks peran dan izin* menampilkan izin tiap peran.
- *Peran kustom untuk pejabat pemutus*: izin `history.review_restricted` (memutus Need Review Merah) dan `requisitions.approve_mgmt` (PTK dan amandemen level Manajemen) bawaannya hanya dimiliki Super Admin. Buat peran kustom (mis. HR Manager, Manajer Pabrik) berisi izin itu, beri ke pejabatnya per unit, dan tambahkan kunci peran tersebut ke `MFA_REQUIRED_ROLES` di `.env` (peran kustom tidak otomatis wajib MFA). Pemutus level 1 PTK tidak dapat memutus level 2 PTK yang sama.

## Koreksi NIK: siapa yang memutus

Izin `identity.correct_approve` bawaan hanya dimiliki Super Admin. Bila HR Manager yang memutus koreksi NIK, buat peran kustom (mis. kunci `hr_manager`) berisi izin itu dengan scope seluruh organisasi atau unit, dan tambahkan kuncinya ke `MFA_REQUIRED_ROLES`. Pemutus tidak bisa memutus koreksi yang diajukannya sendiri (dijaga database). Koreksi untuk akun tanpa lamaran hanya bisa diajukan dan diputus pemegang scope seluruh organisasi.

## Pengaturan (`/staf/pengaturan`)

- *Profil organisasi dan brand*: nama, nama tampilan portal, tagline, tentang, warna utama (#RRGGBB). Tampil di portal segera.
- *Kebijakan*: retensi, batas idle staf, kesempatan ujian, batas akomodasi, SLA persetujuan, ambang PTK wajib Manajemen (`requisition.mgmt_min_headcount`, 0 = tanpa level Manajemen; berlaku untuk pengajuan berikutnya). Setiap perubahan butuh alasan, dapat diberi waktu berlaku, tercatat versi dan riwayatnya. Nilai "belum ditetapkan" menunggu keputusan pemilik kebijakan.
- Master data unit/lokasi dinonaktifkan (bukan dihapus) agar histori tetap utuh: `POST /api/v1/admin/units|locations/{id}/active`.

## Track rekrutmen (`/staf/track`)

- *Tambah track*: kode (huruf besar, angka, garis bawah; tidak dapat diubah), nama, label program untuk dokumen offer (`{{program}}`), keterangan, pendidikan minimal lowongan, urutan tampil. Track baru langsung muncul di form PTK, lowongan, pengumuman, template kontrak, filter portal dan laporan, serta mendapat pengaturan cooldown histori dan interpretasi AI sendiri di *Pengaturan* (bawaan cooldown 6 bulan, AI mati).
- *Wajib workflow khusus*: hanya dapat dinyalakan bila sudah ada workflow khusus track itu (bawaan hanya Management Trainee). Untuk track baru, lowongan memakai workflow umum.
- *Nonaktifkan* (bukan hapus): track hilang dari pilihan data baru dan draft lowongan track itu tidak dapat diterbitkan; lowongan tayang, lamaran, dan laporan tetap berjalan. Perubahan pendidikan minimal berlaku untuk lowongan berikutnya.
- Setiap perubahan memakai versi (dua admin mengubah bersamaan: yang kedua diminta memuat ulang) dan tercatat di Audit (`admin.track_`).

## Interpretasi AI psikotes

Fitur mati secara bawaan. Untuk mengaktifkan: (1) pasang Ollama di server lokal atau jaringan privat dan unduh model; (2) isi `AI_OLLAMA_URL` (contoh `http://localhost:11434`) dan `AI_OLLAMA_MODEL` di lingkungan API dan worker, lalu mulai ulang keduanya (alamat internet publik ditolak); (3) di *Pengaturan* nyalakan *Interpretasi AI psikotes* per track. Narasi hanya bahan peninjau dan tidak mengubah skor atau tahap. Bila model tidak menjawab, entri berstatus gagal dan dapat diminta ulang; semua permintaan dan catatan peninjau ada di Audit (`exam.ai_`).

## Pengaturan HRIS (`/staf/pengaturan-hris`)

- **Mapping kolom** (`settings.manage`): urutan baris = urutan kolom berkas CSV dan nama kunci di `record` API. Sesuaikan nama kolom dengan format impor HRIS, tandai field yang wajib terisi sebelum kandidat boleh masuk batch, isi alasan, lalu *Simpan mapping*. Setiap simpan menjadi versi baru di riwayat pengaturan; batch yang sudah dibuat tetap memakai mapping lamanya. Kolom `ref` (referensi migrasi) tidak dapat dihapus: HRIS wajib menyimpannya dan memakainya saat melaporkan hasil.
- **Token integrasi** (`credentials.manage`): *Buat token* untuk setiap sistem HRIS (beri nama yang jelas, mis. lingkungannya). Token tampil sekali; serahkan ke tim HRIS lewat saluran aman. HRIS memanggil `GET /api/v1/integrations/hris/items` dan `POST /api/v1/integrations/hris/items/{ref}/result` dengan header `Authorization: Bearer <token>` (kontrak lengkap di `contracts/openapi.yaml`, tag `integrasi`). *Cabut* berlaku seketika; buat token baru untuk rotasi, lalu cabut yang lama setelah HRIS beralih.
- Berkas dan API migrasi memuat data pribadi lengkap dan menolak (503) bila Redis tidak tersedia selama `STRICT_SENSITIVE_LIMITS=true`. Pakai Redis di instalasi yang memakai fitur ini.

## Syarat transisi workflow (`/staf/workflow/:id`)

- Setiap transisi dapat diberi syarat (semua harus terpenuhi). Field yang ditawarkan menyesuaikan pemicu: nilai ujian hanya pada *Event hasil ujian*, hasil persetujuan hanya pada *Hasil persetujuan*, data kandidat (jenjang, IPK, jurusan, usia, domisili, lama pengalaman, kategori histori, eks-karyawan, no-show, hasil MCU) dan track lowongan pada semua pemicu.
- Data kandidat dibaca dari **profil saat melamar** (snapshot), bukan profil terkini. Kandidat yang memperbarui pendidikan sesudah melamar tetap dinilai dengan data lama; bila perlu, staf memutus secara manual.
- Domisili dan jurusan adalah teks bebas dari profil: dibandingkan tanpa membedakan huruf besar/kecil, tetapi salah ketik di profil membuat syarat tidak terpenuhi. Tulis variasi nama yang umum di daftar *salah satu dari* (mis. `Karawang, Kabupaten Karawang`).
- Data kosong selalu dianggap tidak memenuhi syarat. Uji dulu di *Simulasi lamaran* dengan *Data kandidat contoh* sebelum menerbitkan; simulasi menyebutkan syarat mana yang belum terpenuhi.
- Saat staf memindahkan lamaran dan syarat gagal, dialog menampilkan daftar syarat yang belum terpenuhi (tanpa nilai milik kandidat).

## Komunikasi dan antrean (`/staf/komunikasi`)

Riwayat email, event gagal permanen (dead-letter) dengan *Coba lagi* (teraudit). Status *Perlu rekonsiliasi* = pengiriman ambigu; cek log SMTP sebelum mengirim ulang manual.

- *Ringkasan per template* (7/30/90 hari): terkirim, gagal, diterima, bounce (persen dari terkirim), spam, kirim ulang. Dasar laporan deliverability (K-09).
- Kolom *Status penyedia* terisi dari webhook penyedia email. Untuk SMTP biasa (bounce datang sebagai email balasan otomatis), pakai *Catat status* pada barisnya. *Rincian* menampilkan setiap laporan.
- *Kirim ulang* mengirim email ke alamat akun saat ini (kandidat maupun staf), diaudit.
- *Token webhook status email* (izin `credentials.manage`): buat token `atse_` untuk penyedia; token tampil sekali. Prasyarat domain (SPF/DKIM/DMARC), format webhook, dan pemetaan per penyedia: `docs/operations/email-deliverability.md`.

## Audit (`/staf/audit`)

Read-only, saring berdasarkan awalan tindakan (contoh `application.`, `identity.reveal`, `admin.`, `exam.`). Tidak dapat diubah atau dihapus (dijaga trigger database).
