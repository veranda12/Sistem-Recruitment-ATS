# ATS (Sistem Rekrutmen Terintegrasi)

Go 1.26 + Gin (modular monolith, `backend/internal/<modul>`), PostgreSQL 17, sqlc, React 19 + Vite + TS strict + Tailwind 4. Bahasa dokumen dan UI: Indonesia. Data contoh fiktif; jangan tulis kata sandi, DSN, atau kunci ke file.

## Perintah
- Backend (dari `backend/`): `go build -o bin/ ./cmd/...`, `go vet ./...`, `sqlc generate` (hasil di `db/sqlc`, jangan diedit manual; `sqlc diff` harus bersih), `go test ./... -count=1 -p 1` dengan `DATABASE_URL_TEST` (nama DB wajib berakhiran `_test`).
- Frontend (dari `frontend/`): `npm run gen:api` (tipe dari `contracts/openapi.yaml` ke `src/lib/api-types.ts`), `npm run typecheck`, `npm run lint`, `npm test`, `npx playwright test` (`E2E_DATABASE_URL` berakhiran `_e2e`; bangun ulang `backend/bin` dulu; `cv.spec.ts` butuh Poppler/Tesseract).
- Gerbang sebelum merge: `ops\windows\check-all.ps1 -TestDatabaseUrl <dsn _test> -SkipE2E`, Playwright penuh, `ops\windows\test-upgrade.ps1 -FromRef main -DatabaseUrl <dsn _test>`.
- Windows: `ops\windows\*.ps1`; demo `ops\windows\demo.ps1` (jangan diedit, milik pemilik) dan `ops\windows\demo-otomotif.ps1`.

## Aturan penting
- Migrasi hanya `.up.sql` di `backend/db/migrations` (`golang-migrate` hanya mencatat satu versi terakhir: nomor ditentukan saat merge, cek `main`; jangan bagi rentang antar-developer; jangan ubah migrasi yang sudah di `main`).
- RBAC permission + scope: di luar scope 404, tanpa izin 403. Audit append-only (`platform.WriteAudit`). Konflik versi 409.
- Pola tes terbangkit (Kraepelin, Ketelitian): butir dibangkitkan dari `exam_attempts.seed`, timer di perangkat, server menandai pola janggal (`review_required`, rilis tanpa workflow).
- Jangan sentuh/commit file milik pemilik: `docs/proposal/*`, `ops/windows/demo.ps1`, PDF BRD di `docs/`. Commit/merge/push hanya setelah pemilik setuju.
- Output shell dikompres RTK; untuk output mentah `rtk proxy <cmd>`, untuk kode pakai Read.

## Konteks Pekerjaan
- Pembagian kerja dua developer: `docs/PEMBAGIAN-KERJA-1.md` (Assessment, pemilik repo) dan `-2.md`. Log kerja bersama: `docs/daily-report-working.md`. Modul: `docs/product/modules.md`.
- Paket BRD 1-6 dan **Pekerjaan 1 (Assessment, 1-1 sampai 1-7)** sudah di `main` (migrasi sampai 0029; berikutnya **0030**). Cabang Developer 2 (`feat/2-*`) memakai 0023-0028 dan harus memberi nomor ulang saat merge. Catatan lengkap: `docs/tasks/pekerjaan-1-assessment.md`; log: `docs/daily-report-working.md` (Pengerjaan 11-15).
  - Isi: Ketelitian (0023), Sikap/SJT (0024), gambar soal (0025), Battery + generator + nilai tinjauan (0026), interpretasi AI Ollama lokal bawaan mati (0027), kartu peserta QR + absensi (0028, dependency `qrcode-generator`), laporan hasil tes + ekspor metrik psikotes (0029).
  - UAT: `docs/handover/uat-assessment.md` (59 kasus otomatis lulus; 10 kasus manual UAT-M01..M10 belum dijalankan).
  - Keputusan: scope absensi/monitor jadwal tingkat organisasi (sama dengan PIN sesi). Uji dengan Ollama asli menunggu pemilik mengaktifkannya.
