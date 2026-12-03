# Pembagian kerja 2: jalur ATS, persetujuan, dan pasca-seleksi (Developer 2)

Bagian dari pembagian sisa kebutuhan BRD untuk dua developer. **Dokumen ini untuk Developer 2** (rekan). Pekerjaan Developer 1 ada di `docs/PEMBAGIAN-KERJA-1.md`. Masing-masing dibantu Claude Code **Opus 5.5, effort medium**. Beban kedua dokumen sekitar sama (sekitar 9–12 minggu per orang).

Status per 2026-11-30: `main` = `462f12a` (Paket 1–6 selesai: track/PTK/kuota, pendidikan minimum + histori, perangkat ujian + PIN, pengumuman + talent pool, laporan MPP, psikotes Kraepelin). Migrasi terakhir `0022`. Rincian di `docs/daily-report-working.md` dan `docs/product/modules.md`. Cara menjalankan aplikasi di Windows: `docs/MENJALANKAN-APLIKASI.md`.

---

## 1. Pekerjaan Developer 2

| # | Pekerjaan | BRD | Perkiraan | Urutan |
|---|---|---|---|---|
| 2-1 | Tempat demo: VPS Linux + domain. Skrip `ops/linux`, `ops/nginx`, `ops/systemd` dan `docs/operations/deployment-linux.md` belum pernah divalidasi di server nyata; mode produksi menolak seed, jadi demo butuh konfigurasi tersendiri (data fiktif, akun demo) | - | 0,5–1 hari | Pertama |
| 2-2 | Histori NIK lanjutan: kategori Merah (eks-karyawan/blacklist), rehire, no-show, antrean Need Review (memakai mesin SLA 2-3: Kuning 48 jam, Merah 72 jam), koreksi/keberatan. **Selesai** di `feat/2-2-histori-need-review` (bertumpuk di atas 2-3), migrasi 0031 (daily report Pengerjaan 19). R-H4 ditunda ke 2-5; koreksi NIK (UAT-16) diusulkan ke 2-10 | K-03, Bab 4, UAT-13/19/20 (dipindah dari 2-3) | 1–1,5 minggu | Bebas |
| 2-3 | SLA 2×24/3×24 jam, eskalasi, delegasi approval. **Selesai** di `feat/2-3-sla-eskalasi`, migrasi 0030 (daily report Pengerjaan 18) | K-03, UAT-05/06 | 1–1,5 minggu | Bebas |
| 2-4 | PTK lanjutan: nomor PTK, approval bertingkat, JD berversi, PKWT/PKWTT, kuota melebihi headcount dengan approval tambahan, notifikasi perubahan kuota. **Selesai** di `feat/2-4-ptk-lanjutan` (bertumpuk di atas 2-2), migrasi 0032 (daily report Pengerjaan 20) | Bab 3 | 1 minggu | Setelah 2-3 |
| 2-5 | Tahap MCU nyata (jadwal, hasil, dokumen, keputusan). **Selesai** di `feat/2-5-mcu` (bertumpuk di atas 2-4), migrasi 0033 (daily report Pengerjaan 21). R-H4 tetap menunggu pengesahan HR/Legal/HSE | Bab 4 tahap 4 | 1 minggu | Bebas |
| 2-6 | Offering/PKWT dengan template berversi + checklist onboarding. **Selesai** di `feat/2-6-offering-onboarding` (bertumpuk di atas 2-5), migrasi 0034 (daily report Pengerjaan 22). Konfirmasi elektronik, bukan TTE | Tahap 5–6 | 1,5 minggu | Setelah 2-5 |
| 2-7 | Migrasi ke HRIS: ekspor CSV/API idempoten untuk kandidat diterima. **Selesai** di `feat/2-7-migrasi-hris` (bertumpuk di atas 2-6), migrasi 0035 (daily report Pengerjaan 23). Berkas CSV + API tarik bertoken; konektor dorong belum | K-10, UAT-14 | 1–1,5 minggu | Setelah 2-6 |
| 2-8 | Rule engine diperluas (field pendidikan, histori, track, usia, domisili, dll.). **Selesai** di `feat/2-8-rule-engine` (bertumpuk di atas 2-7), tanpa migrasi (daily report Pengerjaan 24). Fakta dari snapshot profil saat melamar; rule perangkat/sesi ujian tetap wilayah Developer 1 | K-01 | 1 minggu | Bebas |
| 2-9 | Track sebagai master data yang dapat ditambah admin (saat ini CHECK tetap tiga nilai). **Selesai** di `feat/2-9-track-master-data` (bertumpuk di atas 2-10), migrasi 0040 (daily report Pengerjaan 31). Battery ujian tetap tiga track (wilayah Developer 1) | Bab 3 | 3–5 hari | Terakhir (menyentuh banyak tempat) |
| 2-10 | Privasi dan kepatuhan: consent/DSAR, bounce/complaint email, SBOM, dokumen VAPT; talent pool dapat dipakai staf; pengumuman lewat email/WhatsApp. **Selesai** di `feat/2-10-privasi-kepatuhan` (bertumpuk di atas 2-8), lima bagian a sampai e, migrasi 0036 sampai 0039 (daily report Pengerjaan 26 sampai 30). Bagian e menaikkan toolchain Go ke go1.26.11, pgx v5.9.2, x/net v0.62.0, react-router 7.18.7 (temuan pindai); pembaruan alat pengembangan bersama (vitest 5, Playwright 1.65) menunggu kesepakatan Developer 1 | Bab 7, 2.1 | 1,5–2 minggu | Bebas |

Ketergantungan: 2-3 → 2-4; 2-5 → 2-6 → 2-7; 2-9 terakhir. Mulai dari 2-1, lalu 2-2 atau 2-3.

Status per 2026-12-03: 2-2 sampai 2-10 sudah di-merge ke `main` (satu merge `--no-ff` per pekerjaan) dan branch `feat/2-*` dihapus; nama branch di tabel adalah tempat pekerjaan itu dikerjakan. Sisa: 2-1. Migrasi berikutnya `0041` (daily report Pengerjaan 33).

**Wilayah kode utama:** `backend/internal/recruitment` (lamaran, histori, requisition/PTK, lowongan), `backend/internal/workflow`, `backend/internal/notify`, `backend/internal/privacy`, `backend/internal/settings`, `frontend/src/features/backoffice/{applications,jobs,workflows,admin,privacy,templates,announcements}`, `ops/linux`.

**Wilayah Developer 1 (jangan diubah tanpa sepakat):** modul ujian dan psikotes (`backend/internal/exam`, `frontend/src/features/exam`, bank soal, monitor ujian, hasil Kraepelin), assessment battery, AI interpretasi, QR absensi ujian, laporan hasil tes.

Catatan untuk 2-8 dan 2-9: keduanya menyentuh workflow dan track yang juga dipakai lowongan ujian. Tulis rencana perubahan bentuk data di daily report dan beri tahu Developer 1 sebelum merge.

---

## 2. Aturan kerja bersama (sama di kedua dokumen, wajib)

### Git
1. Satu branch per pekerjaan dari `main` terbaru, awali dengan nomor pekerjaan: `feat/2-2-histori-merah`.
2. `git pull origin main` setiap mulai kerja dan sebelum merge. Merge ke `main` hanya setelah gerbang (bagian 3) lulus.
3. Merge kecil dan sering (per modul), bukan satu merge besar di akhir.

### Nomor migrasi (penting)
Repo memakai `golang-migrate`, yang hanya mencatat **satu nomor versi terakhir**. Migrasi bernomor lebih kecil yang masuk setelah nomor lebih besar diterapkan akan **dilewati diam-diam**. Karena itu:
1. **Jangan** membagi rentang nomor antar-developer.
2. Selama di branch, pakai nomor berikutnya dari `main` (misalnya `0023_...`). **Sebelum merge**: `git pull origin main`; bila `main` sudah punya nomor itu, ganti nomor migrasi Anda ke nomor kosong berikutnya, jalankan ulang test, baru merge.
3. Migrasi yang sudah ada di `main` tidak pernah diubah atau diganti nomornya.
4. Migrasi hanya `.up.sql`, kompatibel mundur (tambah kolom/tabel, jangan hapus di rilis yang sama).

### File yang sering bentrok
- `backend/db/sqlc/*` dan `frontend/src/lib/api-types.ts` adalah hasil generate: jangan diedit manual. Saat konflik, ambil versi `main`, lalu generate ulang (`sqlc generate`, `npm run gen:api`).
- `contracts/openapi.yaml`, `backend/internal/app/router.go`, `frontend/src/features/backoffice/routes.tsx`: tambahkan di bagian masing-masing, jangan merapikan ulang baris milik orang lain.
- Izin baru di `backend/internal/auth`: tambahkan di akhir daftar.

### Koordinasi
- Setiap selesai satu pekerjaan, tambah bagian di `docs/daily-report-working.md` (format di bagian atas file itu) dan perbarui `docs/product/modules.md`.
- Bila pekerjaan Anda perlu mengubah wilayah rekan, sepakati bentuk datanya dulu, tulis di daily report, lalu pemilik wilayah yang mengubahnya.
- Data contoh fiktif saja. Jangan menulis kata sandi, DSN, atau kunci ke file mana pun.
- Jangan commit: `docs/proposal/*`, `ops/windows/demo.ps1`, PDF BRD (milik Developer 1).

---

## 3. Gerbang sebelum merge (wajib)

Semua lulus dan hasilnya ditulis di daily report:

1. `powershell -File ops\windows\check-all.ps1 -TestDatabaseUrl <dsn database berakhiran _test> -SkipE2E` → 10/10 lulus.
2. Playwright penuh (tanpa `cv.spec.ts` bila Poppler/Tesseract belum terpasang) dengan `E2E_DATABASE_URL` ke database berakhiran `_e2e`, termasuk spec baru (desktop 1440 dan ponsel 390 px untuk layar kandidat). Bangun ulang `backend/bin` dulu (`go build -o bin/ ./cmd/...`).
3. Bila ada migrasi: `ops\windows\test-upgrade.ps1 -FromRef main -DatabaseUrl <dsn ..._test>`.
4. Setiap fitur punya: unit test logika murni, test integrasi DB riil (`backend/internal/app/*_test.go`, `newEnv(t)`), minimal satu E2E alur utama, dan test akses (tanpa izin 403, di luar scope 404).

---

## 4. Prompt pembuka sesi Claude (Opus 5.5, effort medium)

Tempel di awal setiap sesi, ganti `<KODE>` dan `<JUDUL>`:

```text
Kamu mengerjakan pekerjaan <KODE> "<JUDUL>" dari docs/PEMBAGIAN-KERJA-2.md di repo ini (jalur ATS dan pasca-seleksi).
Sebelum menulis kode:
1. Baca docs/PEMBAGIAN-KERJA-2.md (pekerjaan, wilayah kode, aturan bersama, gerbang), bagian atas
   docs/daily-report-working.md, dan modul terkait di docs/product/modules.md. Contoh pola fitur ATS terbaru:
   Paket 1 (track/PTK/kuota) dan Paket 2 (pendidikan minimum, kategori histori) di daily report.
2. git pull origin main, buat branch feat/<kode>-<nama>.
3. Pelajari kode yang akan disentuh, lalu tulis rencana singkat: data/migrasi, endpoint, izin dan scope,
   UI, daftar test (unit, integrasi DB riil, E2E). Tanyakan hanya keputusan bisnis yang benar-benar
   mengubah desain (maksimal 4 pertanyaan sekaligus, beri rekomendasi). Selebihnya putuskan sendiri dan catat.
Saat mengerjakan:
- Ikuti pola kode di sekitarnya. sqlc dan api-types hasil generate, jangan diedit manual.
- Jangan mengubah wilayah Developer 1 tanpa persetujuan saya.
- Nomor migrasi mengikuti aturan bagian 2 (cek ulang main sebelum merge).
- Jangan commit/push/merge sebelum gerbang bagian 3 lulus dan saya menyetujui.
Selesai: tulis bagian baru di docs/daily-report-working.md (status, file, keputusan, hasil uji yang benar-benar
dijalankan, yang belum selesai), perbarui docs/product/modules.md, lalu laporkan ringkas dalam Bahasa Indonesia.
```
