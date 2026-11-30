# Pembagian kerja 1: jalur Assessment (Developer 1)

Bagian dari pembagian sisa kebutuhan BRD untuk dua developer. **Dokumen ini untuk Developer 1** (pemilik repo). Pekerjaan Developer 2 ada di `docs/PEMBAGIAN-KERJA-2.md`. Masing-masing dibantu Claude Code **Opus 5.5, effort medium**. Beban kedua dokumen sekitar sama (sekitar 9–11 minggu per orang).

Status per 2026-11-30: `main` = `462f12a` (Paket 1–6 selesai: track/PTK/kuota, pendidikan minimum + histori, perangkat ujian + PIN, pengumuman + talent pool, laporan MPP, psikotes Kraepelin). Migrasi terakhir `0022`. Rincian di `docs/daily-report-working.md` dan `docs/product/modules.md`.

---

## 1. Pekerjaan Developer 1

| # | Pekerjaan | BRD | Perkiraan | Urutan |
|---|---|---|---|---|
| 1-1 | Uji upgrade migrasi 0022 (`ops\windows\test-upgrade.ps1`), baris Paket 6 di `docs/STATUS.md` dan `docs/handover/handover.md` | - | 2 jam | Pertama |
| 1-2 | Betulkan angka di `docs/proposal/Analisis-BRD-Kesiapan-Demo-dan-Harga.md` (subtotal tabel 5.2, cadangan risiko 15–20%, dasar support, asumsi jumlah orang, "500 VU" bukan "500 perangkat") | 9, 11 | 2 jam | Pertama |
| 1-3 | Psikotes lain di atas pola Kraepelin: Ketelitian & Kecepatan, Logika, CFIT/Gambar (soal bergambar), Sikap Kerja/SJT (Likert) | 5.2–5.4, UAT-38 | 3–4 minggu | Setelah 1-1 |
| 1-4 | Assessment Battery: kombinasi subtes per track/lowongan tanpa coding, bobot, norma, passing grade per subtes, generator soal per batch (setara kesulitan) | K-08, UAT-39/40 | 2–3 minggu | Setelah 1-3 |
| 1-5 | AI Assessment Interpretation lokal (narasi dari skor dan kurva, panduan probing, tidak mengubah keputusan) + saklar AI on/off per modul/track; proses inti tetap jalan saat AI mati | K-16, UAT-40/41/42 | 1,5–2 minggu | Setelah 1-4 |
| 1-6 | QR kartu peserta + absensi sesi ujian (check-in, daftar hadir, terhubung ke PIN sesi) | 5.1, UAT-09/10/26 | 1 minggu | Bebas |
| 1-7 | Laporan Bab 6 berbasis hasil tes (rekap psikotes per batch/track, pareto alasan gagal) + ekspor metrik Kraepelin | Bab 6 | 1 minggu | Setelah 1-4 |

Ketergantungan: 1-3 → 1-4 → 1-5 dan 1-7. Mulai dari 1-1, 1-2, lalu 1-3 (1-6 bisa diselipkan kapan saja).

**Wilayah kode utama:** `backend/internal/exam`, `backend/internal/reporting` (bagian hasil tes), `frontend/src/features/exam`, `frontend/src/features/backoffice/{banks,exams,kraepelin*}`. Pola terbaru yang diikuti: Kraepelin (`backend/internal/exam/kraepelin.go`, Pengerjaan 10 di daily report).

**Wilayah Developer 2 (jangan diubah tanpa sepakat):** histori NIK, SLA/eskalasi/delegasi, PTK dan requisition, MCU, offering, HRIS, rule engine workflow (`backend/internal/workflow/rules.go`), master data track, privasi/consent.

---

## 2. Aturan kerja bersama (sama di kedua dokumen, wajib)

### Git
1. Satu branch per pekerjaan dari `main` terbaru, awali dengan nomor pekerjaan: `feat/1-3-psikotes-ketelitian`.
2. `git pull origin main` setiap mulai kerja dan sebelum merge. Merge ke `main` hanya setelah gerbang (bagian 3) lulus.
3. Merge kecil dan sering (per subtes/per modul), bukan satu merge besar di akhir.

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
- Jangan commit: `docs/proposal/*` (kecuali 1-2 oleh Developer 1), `ops/windows/demo.ps1`, PDF BRD.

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
Kamu mengerjakan pekerjaan <KODE> "<JUDUL>" dari docs/PEMBAGIAN-KERJA-1.md di repo ini (jalur Assessment).
Sebelum menulis kode:
1. Baca docs/PEMBAGIAN-KERJA-1.md (pekerjaan, wilayah kode, aturan bersama, gerbang), bagian atas
   docs/daily-report-working.md, dan modul terkait di docs/product/modules.md. Pola fitur ujian terbaru:
   Kraepelin (backend/internal/exam/kraepelin.go, Pengerjaan 10 di daily report).
2. git pull origin main, buat branch feat/<kode>-<nama>.
3. Pelajari kode yang akan disentuh, lalu tulis rencana singkat: data/migrasi, endpoint, izin dan scope,
   UI, daftar test (unit, integrasi DB riil, E2E). Tanyakan hanya keputusan bisnis yang benar-benar
   mengubah desain (maksimal 4 pertanyaan sekaligus, beri rekomendasi). Selebihnya putuskan sendiri dan catat.
Saat mengerjakan:
- Ikuti pola kode di sekitarnya. sqlc dan api-types hasil generate, jangan diedit manual.
- Jangan mengubah wilayah Developer 2 tanpa persetujuan saya.
- Nomor migrasi mengikuti aturan bagian 2 (cek ulang main sebelum merge).
- Jangan commit/push/merge sebelum gerbang bagian 3 lulus dan saya menyetujui.
Selesai: tulis bagian baru di docs/daily-report-working.md (status, file, keputusan, hasil uji yang benar-benar
dijalankan, yang belum selesai), perbarui docs/product/modules.md, lalu laporkan ringkas dalam Bahasa Indonesia.
```
