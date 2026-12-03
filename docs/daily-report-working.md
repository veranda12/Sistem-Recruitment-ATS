# Daily report working

Catatan kerja bersama untuk semua sesi dan agent yang mengerjakan repo ats. Setiap pengerjaan punya bagian sendiri, berurutan dari atas ke bawah. Pengerjaan 1 ditulis oleh sesi Claude pada 2026-11-27. Pengerjaan 2 dan seterusnya diisi sesi atau agent berikutnya.

## Indeks

| No | Pengerjaan | Status | Tanggal | Dikerjakan oleh |
|---|---|---|---|---|
| 1 | Paket 1 BRD: track, field PTK, batas kuota, template workflow default | Selesai di kode dan diuji. Review: 7 dari 7 temuan diperbaiki. Branch `feat/paket-1-track-ptk`. Di-merge ke `release/all-paket-ready` dan di-push, belum di-merge ke `main` | 2026-11-27 | Claude (sesi ini) |
| 2 | Paket 1 lanjutan: workflow sesuai track, terbit wajib PTK, gerbang check-all | Selesai dan diuji. Branch `feat/paket-1-track-ptk`. Di-merge ke `release/all-paket-ready` dan di-push, belum di-merge ke `main` | 2026-11-30 | Claude (sesi 2026-11-30) |
| 3 | Perbaikan dokumen yang tertinggal dari kode | Selesai (hanya dokumen). Ikut merge Paket 2. Di-merge ke `release/all-paket-ready` dan di-push, belum di-merge ke `main`. Branch dihapus 2026-11-30 (lihat Pengerjaan 8) | 2026-11-30 | Claude (sesi 2026-11-30) |
| 4 | Paket 2 BRD: pendidikan minimum dan kategori histori lamaran | Selesai dan diuji. Merge dari `a936ea8`. Di-merge ke `release/all-paket-ready` dan di-push, belum di-merge ke `main`. Branch dihapus 2026-11-30 (lihat Pengerjaan 8) | 2026-11-30 | Claude (sesi 2026-11-30) |
| 5 | Paket 3 BRD: kebijakan perangkat ujian, layar penuh, PIN sesi | Selesai dan diuji. Ujung branch `2f9a4f2`. Di-merge ke `release/all-paket-ready` dan di-push, belum di-merge ke `main`. Branch dihapus 2026-11-30 (lihat Pengerjaan 8) | 2026-11-30 | Claude (sesi 2026-11-30) |
| 6 | Paket 4 BRD: pengumuman bertarget dan opt-in talent pool; catatan branch rilis | Selesai dan diuji. Ujung branch `d9f61c4`. Di-merge ke `release/all-paket-ready` dan di-push, belum di-merge ke `main`. Branch dihapus 2026-11-30 (lihat Pengerjaan 8) | 2026-11-30 | Claude (sesi 2026-11-30) |
| 7 | Paket 5 BRD: laporan MPP Fulfillment per PTK; rekap status paket dan sisa pekerjaan | Selesai dan diuji. Ujung branch `67e8fe7`. Di-merge ke `release/all-paket-ready` dan di-push, belum di-merge ke `main`. Branch dihapus 2026-11-30 (lihat Pengerjaan 8) | 2026-11-30 | Claude (sesi 2026-11-30) |
| 8 | Penutupan paket BRD ringan: semua paket selesai, branch paket 2 sampai 5 dihapus | Selesai (dokumen dan branch). Di-merge ke `release/all-paket-ready` dan di-push, belum di-merge ke `main` | 2026-11-30 | Claude (sesi 2026-11-30) |
| 9 | Merge `release/all-paket-ready` ke `main` dan lapisan demo manufaktur otomotif | Merge fast-forward di lokal (`c7eddc8`), diuji; push `main` menunggu pemilik (GitHub `main` masih `58731f3`). Lapisan demo di-commit `53ce9ae` di `feat/paket-6-kraepelin` dan di-push | 2026-11-30 | Claude (sesi 2026-11-30) |
| 10 | Paket 6 BRD: psikotes Kraepelin/Pauli digital | Selesai dan diuji. Commit `cbc5bbb` di `feat/paket-6-kraepelin`, di-push; belum di-merge. Migrasi `0022` | 2026-11-30 | Claude (sesi 2026-11-30) |
| 11 | Pembagian kerja 1: 1-1 (uji upgrade 0022, STATUS/handover), 1-2 (angka harga), 1-3a (tes Ketelitian & Kecepatan) | Selesai dan diuji; branch diganti nama menjadi `feat/1-3-psikotes` (bersama 1-3b dan 1-3c); belum di-commit atas permintaan pemilik. Migrasi `0023` | 2026-11-30 | Claude (sesi 2026-11-30, Developer 1) |
| 12 | Pembagian kerja 1: 1-3b (Sikap Kerja/SJT) dan 1-3c (gambar soal/CFIT figural) | Selesai dan lulus gerbang di `feat/1-3-psikotes`; belum di-commit atas permintaan pemilik. Migrasi `0024`, `0025` | 2026-12-01 | Claude (Developer 1) |
| 13 | Pembagian kerja 1: 1-4 (Assessment Battery, generator soal, nilai tinjauan) dan 1-5 (interpretasi AI lokal) | Selesai dan lulus gerbang di `feat/1-assessment`. Migrasi `0026`, `0027` | 2026-12-02 | Claude (Developer 1) |
| 14 | Pembagian kerja 1: 1-6 (kartu peserta QR dan absensi sesi) dan 1-7 (laporan hasil tes dan ekspor metrik psikotes) | Selesai dan lulus gerbang. Migrasi `0028`, `0029`. Dependency frontend baru `qrcode-generator` | 2026-12-02 | Claude (Developer 1) |
| 15 | UAT jalur Assessment dan merge `feat/1-assessment` ke `main` | UAT otomatis 59 kasus lulus; merge ke `main` sesuai persetujuan pemilik | 2026-12-02 | Claude (Developer 1) |
| 16 | Formulir lowongan: PTK wajib dipilih; perbaikan dialog Undang peserta untuk workflow track | Selesai dan diuji di `fix/lowongan-ptk-wajib-form`; belum di-commit (menunggu persetujuan pemilik) | 2026-12-02 | Claude (Developer 1) |
| 17 | Kunci di daftar bank soal tampil dengan teks opsi (opsi diacak per peserta) | Selesai dan diuji di `fix/kunci-bank-teks-opsi`; belum di-commit (menunggu persetujuan pemilik) | 2026-12-03 | Claude (Developer 1) |
| 18 | Pekerjaan 2-3 (Developer 2): SLA approval, pengingat dan eskalasi, delegasi kewenangan | Selesai dan diuji (QA Chrome 620/620). Di-commit dan di-push di `feat/2-3-sla-eskalasi`, belum di-merge ke `main`. Migrasi `0030` | 2026-12-01 | Claude (untuk Developer 2) |
| 19 | Pekerjaan 2-2 (Developer 2): histori NIK lanjutan, Need Review Kuning/Merah, no-show, keberatan, UAT 500 NIK | Selesai dan diuji. Di-commit dan di-push di `feat/2-2-histori-need-review` (di atas 2-3), belum di-merge ke `main`. Migrasi `0031` | 2026-12-01 | Claude (untuk Developer 2) |
| 20 | Pekerjaan 2-4 (Developer 2): PTK lanjutan, nomor PTK, PKWT/PKWTT, JD + kualifikasi, approval HR lalu Manajemen, amandemen headcount, versi dan notifikasi lowongan | Selesai dan diuji. Di-commit dan di-push di `feat/2-4-ptk-lanjutan` (di atas 2-2), belum di-merge ke `main`. Migrasi `0032` | 2026-12-01 | Claude (untuk Developer 2) |
| 21 | Pekerjaan 2-5 (Developer 2): tahap MCU nyata, klinik, rujukan + surat kandidat, hasil tanpa diagnosis, gerbang tahap, akses terbatas + audit | Selesai dan diuji. Di-commit dan di-push di `feat/2-5-mcu` (di atas 2-4), belum di-merge ke `main`. Migrasi `0033` | 2026-12-01 | Claude (untuk Developer 2) |
| 22 | Pekerjaan 2-6 (Developer 2): Offering Letter + PKWT/PKWTT berversi, persetujuan empat mata, konfirmasi elektronik kandidat, data karyawan terenkripsi, checklist onboarding, gerbang tahap offering | Selesai dan diuji. Di-commit dan di-push di `feat/2-6-offering-onboarding` (di atas 2-5), belum di-merge ke `main`. Migrasi `0034` | 2026-12-02 | Claude (untuk Developer 2) |
| 23 | Pekerjaan 2-7 (Developer 2): migrasi kandidat diterima ke HRIS, batch empat mata, berkas CSV + API tarik bertoken, hasil per item idempoten, pembatalan beralasan | Selesai dan diuji. Branch `feat/2-7-migrasi-hris` (di atas 2-6), belum di-commit. Migrasi `0035` | 2026-12-02 | Claude (untuk Developer 2) |
| 24 | Pekerjaan 2-8 (Developer 2): rule engine diperluas dengan data kandidat saat melamar, lowongan, histori, dan MCU; penjelasan syarat gagal; simulasi data kandidat; bukti tanpa nilai pribadi | Selesai dan diuji. Branch `feat/2-8-rule-engine` (di atas 2-7), belum di-commit. Tanpa migrasi | 2026-12-02 | Claude (untuk Developer 2) |
| 25 | Rantai 2-3 sampai 2-8 (Developer 2) disusun ulang di atas `main` Assessment; migrasi diberi nomor ulang `0030` sampai `0035`, pengerjaan 11 sampai 17 menjadi 16 sampai 22 | Selesai (check-all 10/10, Playwright 78, upgrade 29 ke 35). Di-push per branch dengan `--force-with-lease`; merge ke `main` ditahan sampai seluruh pekerjaan Developer 2 selesai | 2026-12-02 | Claude (untuk Developer 2) |
| 26 | Pekerjaan 2-10 (Developer 2) bagian a: permintaan hak subjek data, consent log, pembekuan akun | Selesai dan lulus gerbang (Playwright 79, upgrade 29 ke 36). Branch `feat/2-10-privasi-kepatuhan` (di atas 2-8), di-commit `2d908bd` dan di-push ke `origin/feat/2-10-privasi-kepatuhan`. Migrasi `0036` | 2026-12-02 | Claude (untuk Developer 2) |
| 27 | Pekerjaan 2-10 (Developer 2) bagian b: koreksi NIK berapproval empat mata | Selesai dan lulus gerbang (Playwright 80, upgrade 29 ke 37, data utuh (users, jobs, identities, workflow_versions = 9, 8, 2, 4)). Branch `feat/2-10-privasi-kepatuhan`, di-commit `73b7a15` dan di-push. Migrasi `0037`; berikutnya `0038` | 2026-12-02 | Claude (Developer 2) |
| 28 | Pekerjaan 2-10 (Developer 2) bagian c: status penyedia email, kirim ulang per kandidat, ringkasan per template | Selesai dan lulus gerbang (Playwright 81, upgrade 29 ke 38, data utuh (users, jobs, identities, workflow_versions = 9, 8, 2, 4)). Branch `feat/2-10-privasi-kepatuhan`, di-commit `e55b33f` dan di-push. Migrasi `0038`; berikutnya `0039` | 2026-12-02 | Claude (Developer 2) |
| 29 | Pekerjaan 2-10 (Developer 2) bagian d: talent pool untuk staf (cari + undang melamar), pengumuman lewat email/WhatsApp | Selesai dan lulus gerbang (Playwright 82, upgrade 29 ke 39, data utuh (users, jobs, identities, workflow_versions = 9, 8, 2, 4)). Branch `feat/2-10-privasi-kepatuhan`, di-commit `2df792c` dan di-push. Migrasi `0039`; berikutnya `0040` | 2026-12-02 | Claude (Developer 2) |
| 30 | Pekerjaan 2-10 (Developer 2) bagian e: SBOM CycloneDX, pindai kerentanan dan rahasia, paket kesiapan VAPT, patch dependency | Selesai dan lulus gerbang (Playwright 82, upgrade 29 ke 39, data utuh (users, jobs, identities, workflow_versions = 9, 8, 2, 4)). Branch `feat/2-10-privasi-kepatuhan`, commit `fe37138`, di-push. Tanpa migrasi; berikutnya `0040` | 2026-12-03 | Claude (Developer 2) |
| 31 | Pekerjaan 2-9 (Developer 2): track sebagai master data yang dapat ditambah admin, aturan MT menjadi atribut track | Selesai dan lulus gerbang (Playwright 83, upgrade 29 ke 40, data utuh (users, jobs, identities, workflow_versions = 9, 8, 2, 4)). Branch `feat/2-9-track-master-data`, commit `b328f89` (sesudah penyusunan ulang Pengerjaan 32), di-push. Migrasi `0040`; berikutnya `0041` | 2026-12-03 | Claude (Developer 2) |
| 32 | Rantai 2-x (Developer 2) disusun ulang di atas `main` `117f3cc` (perbaikan formulir lowongan dan bank soal Developer 1); tanpa perubahan nomor migrasi | Selesai dan lulus gerbang (Playwright 85, upgrade 29 ke 40, data utuh). Branch `feat/2-*` di-push dengan `--force-with-lease` | 2026-12-03 | Claude (Developer 2) |
| 33 | Rantai Developer 2 (2-2 sampai 2-10) di-merge ke `main` per pekerjaan (`--no-ff`), branch tugas dihapus | Selesai atas permintaan pemilik; 2-1 belum dikerjakan. Migrasi `main` sampai `0040`; berikutnya `0041` | 2026-12-03 | Claude (Developer 2) |
| 34 | (belum diisi) | | | |

## Cara menambah pengerjaan

- Tambahkan bagian baru di bawah pengerjaan terakhir dengan judul `## Pengerjaan N: <apa yang dikerjakan> (<tanggal>, <sesi atau agent>)`.
- Isi minimal: status, file baru dan yang diubah, migrasi atau endpoint baru, hasil verifikasi yang benar-benar dijalankan, keputusan atau deviasi, dan yang belum selesai.
- Tambahkan barisnya di indeks. Jangan mengubah atau menghapus bagian pengerjaan lain.
- Jangan tulis kata sandi, DSN, atau kunci ke file ini.
- Sebelum menulis migrasi, cek `backend/db/migrations`. Per 2026-12-02 `feat/1-assessment` menambah `0023` sampai `0029` ke `main`. Rantai Developer 2 disusun ulang di atas `main` dengan nomor baru: `0030` (2-3), `0031` (2-2), `0032` (2-4), `0033` (2-5), `0034` (2-6), `0035` (2-7); migrasi berikutnya `0036`. Ikuti aturan nomor migrasi di `docs/PEMBAGIAN-KERJA-1.md` / `-2.md` bagian 2 (nomor dipastikan saat merge).

---

## Pengerjaan 1: Paket 1 BRD, track, field PTK, batas kuota, template workflow default

Dikerjakan: 2026-11-27, Claude (sesi ini). Sumber: `docs/proposal/Prompt-Paket-Ringan-BRD.md`, bagian Paket 1.

### Status

Selesai di kode dan diuji, termasuk perbaikan setelah code review. Di-commit di branch `feat/paket-1-track-ptk` (hash ada di `git log`), belum di-merge ke `main`. Langkah berikutnya: pemilik menjalankan `check-all.ps1` dan `/code-review` pada branch ini.

### Kronologi

1. Membaca prompt Paket 1 dan Bagian A. Eksplorasi repo: migrasi terakhir 0015, tabel `requisitions` dan `job_openings`, rute, handler, pola test, dan Lampiran B BRD.
2. Rencana disusun. Pemilik menyetujui lima usulan. Usulan 2 diubah (kuota baris lama). Tahap MCU dan Offering/PKWT dari Lampiran B diminta ditambahkan ke template.
3. Implementasi berurutan: migrasi `0016`, query dan `sqlc generate`, handler dan router, seed, test Go, OpenAPI dan `gen:api`, frontend, E2E, lalu dokumen.
4. Koreksi saat implementasi: kunci workflow harus huruf kecil dan tanda hubung karena constraint database. Kunci template karena itu memakai `track-...`.
5. Verifikasi dan uji upgrade (lihat bagian hasil).
6. Pembaruan `docs/STATUS.md` dan `docs/product/modules.md`.

### Yang dibuat dan diubah

| File | Jenis | Isi |
|---|---|---|
| `backend/db/migrations/0016_track_ptk.up.sql` | Baru | Track, field PTK, kuota, backfill, FK komposit |
| `backend/db/queries/requisitions.sql` | Diubah | `CreateRequisition` dengan kolom baru |
| `backend/db/queries/recruitment.sql` | Diubah | Filter track, kolom baru, `SumActiveJobQuota`, `UpdateJobQuota` |
| `backend/db/sqlc/models.go`, `recruitment.sql.go`, `requisitions.sql.go` | Generate | Hasil `sqlc generate`, jangan diedit manual |
| `backend/internal/recruitment/requisitions.go` | Diubah | Validasi track, alasan, line, tanggal; cek tanggal saat submit; filter `unitCode` pada daftar |
| `backend/internal/recruitment/jobs.go` | Diubah | Track warisan, kuota di transaksi, `UpdateJobQuota`, filter track publik |
| `backend/internal/recruitment/applications.go` | Diubah | Filter `track` pada daftar lamaran staf |
| `backend/internal/app/router.go` | Diubah | Satu rute: `PATCH /staff/jobs/:id` |
| `backend/internal/app/seed.go` | Diubah | Tiga lowongan contoh, track dan kuota lowongan lama, pemanggilan template |
| `backend/internal/app/seed_track.go` | Baru | Tiga template workflow: Operator, Staff, MT S1/D4 |
| `backend/internal/app/track_test.go` | Baru | 20 test: 14 dari Paket 1, 2 dari perbaikan (PATCH kuota sama, batas line), 4 untuk filter `unitCode` |
| `backend/internal/app/interviews_test.go` | Diubah | Hanya field baru di empat pemanggilan, asersi tidak berubah |
| `contracts/openapi.yaml` | Diubah | Rute, field, schema `Track` dan `ReasonCategory`, `PATCH` |
| `frontend/src/lib/api-types.ts` | Generate | Hasil `npm run gen:api`, +96 baris, tidak ada yang hilang |
| `frontend/src/lib/format.ts` | Diubah | Label track dan alasan |
| `frontend/src/features/backoffice/jobs.tsx` | Diubah | Ditulis ulang: track, kuota, pilih permintaan, ubah kuota |
| `frontend/src/features/backoffice/interviews.tsx` | Diubah | Form dan daftar permintaan: track, alasan, line, target tanggal |
| `frontend/src/features/backoffice/applications.tsx` | Diubah | Filter track |
| `frontend/src/features/career/routes.tsx` | Diubah | Filter track di URL, label track di kartu dan detail |
| `tests/e2e/track.spec.ts` | Baru | 5 test E2E: tiga dari rencana awal, dua dari perbaikan |
| `tests/demo/demo-data.mjs` | Diubah | Track dan alasan pada dua permintaan demo |
| `docs/product/modules.md` | Diubah | Layar, API, data, validasi, dan tes |
| `docs/STATUS.md` | Diubah | Bagian hasil uji 2026-11-27 dan 2026-11-28, migrasi terakhir |
| `docs/daily-report-working.md` | Baru | Indeks dan bagian pengerjaan (dokumen ini) |

Total: 21 file lacak diubah, +864 dan -97 baris (termasuk file generate dan perbaikan setelah review). File baru: empat file kode dan tes (781 baris) serta laporan ini.

### Endpoint

| Rute | Perubahan |
|---|---|
| `PATCH /staff/jobs/{id}` | Baru. Hanya kuota, dengan `expectedVersion` dan `quota`. 200; 404 di luar scope; 409 jika versi basi; 422 jika lowongan closed atau kuota melebihi kebutuhan. Dicatat di audit `job.quota_update`. |
| `POST /requisitions` | `track` dan `reasonCategory` wajib. `line` (maks 100) dan `targetJoinDate` opsional. |
| `POST /requisitions/{id}/submit` | 422 jika `targetJoinDate` sudah lewat, dihitung dari tanggal hari ini di zona organisasi. |
| `POST /staff/jobs` | `quota` wajib, minimal 1. `track` wajib bila `requisitionId` kosong. Bila diisi, track diwarisi; nilai berbeda dapat 422. |
| `GET /jobs?track=` | Baru. Allowlist; nilai lain 422. |
| `GET /applications?track=` | Baru. Allowlist; nilai lain 422. |
| `GET /jobs` dan `GET /jobs/{slug}` | Respons menambah `track`. |
| `GET /staff/jobs` | Respons menambah `track` dan `quota`. |
| `GET /requisitions` | Respons menambah `track`, `line`, `targetJoinDate`, dan `reasonCategory`. |
| `GET /requisitions?unitCode=` | Baru (perbaikan review). Filter kode unit, dicocokkan lewat ID unit; scope tetap berlaku. Format salah atau kode tidak dikenal: 422. |

Rute yang tidak disebut di atas tidak berubah.

### Test

| # | Test | Yang diperiksa | Hasil |
|---|---|---|---|
| 1 | `TestTrackRequisitionCreateRead` | Tiga requisition tersimpan; GET /requisitions dan DB memuat track | lulus |
| 2 | `TestTrackValidation` | `MANAGER`, kosong, dan `staff` menghasilkan 422 dengan field `track`, di requisition dan lowongan | lulus |
| 3 | `TestJobInheritsRequisitionTrack` | Track STAFF pada requisition MT menghasilkan 422; track sama menghasilkan 201; tanpa track diwarisi MT | lulus |
| 4 | `TestPublicJobsTrackFilter` | `?track=OPERATOR` hanya published OPERATOR, dicocokkan dengan DB; `XYZ` menghasilkan 422; tanpa filter tidak berubah | lulus |
| 5 | `TestDraftJobTrackHiddenFromPublic` | Draft tidak muncul di daftar dan `/jobs/{slug}` menghasilkan 404 | lulus |
| 6 | `TestRequisitionTargetJoinDate` | Submit tanggal kemarin menghasilkan 422 dan status tetap draft; besok dan kosong menghasilkan 200 | lulus |
| 7 | `TestReasonCategoryEnum` | Di luar enum dan kosong menghasilkan 422; tiga nilai valid menghasilkan 201 | lulus |
| 8 | `TestJobQuotaWithinHeadcount` | Headcount 10: 6 menghasilkan 201, 5 menghasilkan 422, 4 menghasilkan 201; ubah ke 7 menghasilkan 422 dan DB tetap; versi basi menghasilkan 409 | lulus |
| 9 | `TestJobQuotaRace` | Dua create paralel kuota 6: tepat satu 201, satu 422, satu baris di DB | lulus |
| 10 | `TestClosedJobExcludedFromQuota` | Lowongan closed tidak dihitung; ubah kuota closed menghasilkan 422 | lulus |
| 11 | `TestTrackScopeNotFound` | HR TI dan recruiter TI tidak melihat data OPS; PATCH, approve, dan submit di luar scope menghasilkan 404 | lulus |
| 12 | `TestTrackQuotaAudit` | Audit `requisition.create`, `job.create`, dan `job.quota_update` memuat track, kuota, dan nilai lama-baru | lulus |
| 13 | `TestSeedWorkflowTemplates` | Tiga template lolos `workflow.Validate`; MT tepat tiga interview berurutan; Staff tanpa cek fisik | lulus |
| 14 | `TestCandidateAppliesTwoTracks` | Melamar OPERATOR dan MT menghasilkan dua lamaran dengan `workflow_version_id` berbeda | lulus |
| E2E-1 | `track.spec.ts`: portal | Filter track di URL, desktop: lowongan OPERATOR tampil, Backend Engineer tidak | lulus |
| E2E-2 | `track.spec.ts`: ponsel | Filter MT pada 390 px tanpa scroll horizontal | lulus |
| E2E-3 | `track.spec.ts`: alur staf | HM membuat permintaan MT, HR menyetujui, lowongan dibuat dari permintaan itu, kuota melebihi kebutuhan ditolak | lulus |

Di luar daftar paket, test menambah pengecekan: 409 pada versi basi, PATCH lowongan closed, dan urutan workflow pertama. Test lama lulus tanpa asersi yang diubah.

### Hasil verifikasi

Putaran pertama, saat Paket 1 selesai. Semua hasil berikut dari perintah yang dijalankan langsung. Hasil putaran kedua, setelah code review, ada di bagian Perbaikan.

| Pemeriksaan | Perintah | Hasil |
|---|---|---|
| Format dan statis Go | `gofmt -l .`, `go vet ./...`, `go build ./...`, `sqlc diff` | Kosong; exit 0; exit 0; bersih |
| Test Go lengkap | `go test ./... -count=1 -p 1` dengan `ats_test` | Exit 0. `internal/app` 69,7 detik; paket lain `ok` |
| Race | `go test -race` untuk tiga test kuota dan scope | PASS, tanpa DATA RACE |
| Kontrak dan tipe | `npm run gen:api`, `typecheck`, `lint` | Exit 0 semua |
| Unit frontend | `npm test` (Vitest) | 36 passed, 4 file |
| Build frontend | `npm run build` | Exit 0 |
| E2E paket | `npx playwright test track.spec.ts` | 3 passed |
| E2E penuh | `npx playwright test` dengan `E2E_DATABASE_URL` ke `ats_test` | 33 passed (desktop 30, mobile 3) |

### Uji upgrade data lama

Skema HEAD (0001–0015) dibangun dan di-seed, lalu lima requisition dan lowongan uji ditambahkan. Setelah migrasi 0016: versi 16, tidak dirty.

| Lowongan | Status | Kuota | Kebutuhan requisition | Alasan |
|---|---|---|---|---|
| `uji-r1-satu` | published | 3 | 3 | Satu-satunya lowongan aktif |
| `uji-r2-draft` | draft | 1 | 5 | Ada dua lowongan aktif di requisition |
| `uji-r2-pub` | published | 1 | 5 | Ada dua lowongan aktif di requisition |
| `uji-r3-draft` | draft | 2 | 2 | Satu-satunya aktif; lowongan closed tidak dihitung |
| `uji-r3-tutup` | closed | 1 | 2 | Closed, jadi 1 |

Pada uji ini, lima lowongan seed lama mendapat backfill `STAFF` dan kuota 1. Seed baru memberi Operator Produksi dan Admin Gudang track OPERATOR. Semua requisition lama mendapat track `STAFF` dan alasan kosong. Database uji sementara `ats_mig_req_test` sudah dihapus.

### Keputusan dan deviasi

1. Kunci workflow memakai tanda hubung: `track-operator`, `track-staff`, `track-mt-s1-d4`. Constraint `workflows.key` hanya menerima `[a-z0-9-]`. Kunci tahap tetap memakai garis bawah.
2. Template Staff memuat "MCU (bila perlu)", karena Lampiran B mencantumkannya di alur Staff. Test 13 hanya memeriksa tidak ada tahap "Cek Fisik". Untuk menghapusnya, hapus satu tahap di `seed_track.go`.
3. MCU memakai tipe `screening`, Offering memakai `decision`. Engine tidak memberi perilaku khusus pada keduanya. Modul MCU dan offering (dokumen, data, penawaran) belum dibuat.
4. `PATCH` memakai `expectedVersion` sesuai keputusan pemilik. Publish dan close yang sudah ada memakai `version`, sehingga keduanya tidak seragam. Yang lama tidak diubah.
5. `PATCH` mengembalikan 404 di luar scope. Publish dan close yang ada tetap 403 dan tidak diubah.
6. Ada tambahan UI "Ubah kuota" di halaman Lowongan, agar kuota bisa diubah dari antarmuka. Edit penuh tetap di luar scope.
7. Pengecekan requisition di `CreateJob` dipindah ke dalam transaksi yang mengunci requisition, agar test paralel benar. Pengguna tanpa izin unit sekarang mendapat 403 sebelum 422.
8. Lima lowongan lama tetap di workflow standar karena E2E bergantung padanya. Operator Produksi dan Admin Gudang mendapat track OPERATOR, sisanya STAFF.
9. E2E memakai `E2E_DATABASE_URL` ke `ats_test`, bukan default `ats_e2e`, sesuai aturan database `_test`.
10. Tiga lowongan contoh baru: Operator Forklift Gudang, Staf Perencanaan Produksi, dan Management Trainee Teknologi.
11. Commit dibuat di branch `feat/paket-1-track-ptk`, bukan langsung di `main`, sesuai aturan git sesi ini. Merge ke `main` menunggu keputusan pemilik.

### Aturan untuk sesi dan agent lain

| Area | Aturan atau risiko |
|---|---|
| Migrasi | Jangan ubah 0001–0016. Migrasi berikutnya 0017. |
| Test lama | Hanya boleh menambah field. Asersi dan logika tidak diubah. |
| Database uji | `ats_test` sudah di-reset dan berisi skema 0016 serta seed Paket 1. Setiap test dan E2E me-reset ulang. Jangan pakai database tanpa akhiran `_test`. |
| Kredensial | DSN PostgreSQL dikirim lewat environment per perintah. Jangan tulis DSN atau kata sandi ke file. |
| Binari E2E | Setelah mengubah Go, bangun ulang `backend/bin` dengan `go build -o bin/ ./cmd/...` sebelum Playwright. |
| File generate | `backend/db/sqlc/*` dan `frontend/src/lib/api-types.ts` dihasilkan. Ubah sumbernya, lalu generate ulang. Jangan diedit manual. |
| Rawan konflik | `contracts/openapi.yaml`, `backend/internal/app/router.go`, `backend/internal/app/seed.go`, `backend/internal/recruitment/jobs.go`, `docs/STATUS.md`, `docs/product/modules.md`. Paket 2 sampai 5 juga menyentuh openapi dan router. |
| Bukan milik Paket 1 | `docs/proposal/build.mjs`, `docs/proposal/screenshots.mjs`, `ops/windows/demo.ps1`, dan tiga file untracked di `docs/` dan `docs/proposal/` sudah ada sebelum sesi ini. Jangan ikut di-commit. |
| Line ending | `frontend/src/features/backoffice/interviews.tsx` tetap CRLF di working copy. Git menormalisasi ke LF sesuai `.gitattributes`, jadi isi commit tidak terpengaruh. |
| Commit | Paket 1 ada di branch `feat/paket-1-track-ptk`. Jangan ikut commit file di "Bukan milik Paket 1". |

### Belum selesai dan keterbatasan

- Belum di-merge ke `main`. `check-all.ps1` dan `/code-review` belum dijalankan oleh sesi ini. Perintah intinya sudah.
- Backfill diuji dengan data uji dan seed, bukan data produksi.
- `ops\windows\test-upgrade.ps1` belum dijalankan. Yang dijalankan adalah varian manual dengan pola yang sama.
- `docs/architecture/erd.md` belum diperbarui karena tidak disebut di paket.
- Tidak ada test case Paket 1 yang belum ditulis.
- Versi laporan di Claude Docs (tautan privat) sudah tidak dipakai. File ini yang berlaku.

### Perbaikan setelah code review

Sumber: temuan `/code-review` atas Paket 1, dikerjakan sesi ini pada 2026-11-27 sampai 2026-11-28 sesuai instruksi pemilik. Hanya temuan berikut yang diperbaiki. Perilaku lain tidak diubah.

| # | Temuan | Status | Perbaikan |
|---|---|---|---|
| 1 | Form "Buat lowongan" tidak di-reset | Selesai | Form kembali ke nilai awal saat dialog dibuka dan setelah lowongan berhasil dibuat (`jobs.tsx`). |
| 2 | Ganti unit tidak membuang requisition yang tidak cocok; field Track tetap terkunci | Selesai | Daftar requisition dimuat server lewat `unitCode`. Saat unit diganti, requisition yang dipilih dibuang beserta track warisannya, dan field Track terbuka lagi (`gantiUnit`). |
| 3 | Requisition dicocokkan dengan unit memakai nama, bukan ID | Selesai, opsi C | `GET /requisitions` menerima filter `unitCode`. Server mencocokkan lewat ID unit, dan scope tetap berlaku. Klien tidak lagi membandingkan nama unit. |
| 4 | Simpan kuota sama tetap menaikkan versi dan menulis audit | Selesai | `UpdateJobQuota` mengembalikan 200 dengan data lowongan apa adanya bila kuota sama. Tidak ada versi baru dan tidak ada audit. |
| 5 | Ubah kuota tidak memeriksa org dan status requisition | Selesai | Pemeriksaan requisition dipindah ke `kunciRequisition`, dipakai oleh pembuatan dan ubah kuota. |
| 6 | Batas 100 karakter `line` dihitung sebelum TrimSpace | Selesai | Batas dihitung setelah TrimSpace, sama dengan nilai yang disimpan (`requisitions.go`). |
| 7 | Pengecekan kuota ditulis ganda | Selesai | `cekKuotaRequisition` dipakai pembuatan dan ubah kuota, dengan pesan error yang sama. |

Test tambahan:

- `TestPatchKuotaSamaTanpaPerubahan`: kuota sama menghasilkan 200, versi tetap 1, dan tidak ada audit `job.quota_update`. Lulus.
- `TestRequisitionLineTrimSebelumBatas`: line 98 karakter dengan spasi di awal dan akhir diterima (201) dan tersimpan tanpa spasi. Line 101 karakter ditolak (422). Lulus.
- `TestFilterUnitCodeHanyaUnitTerpilih` (a): filter `unitCode` hanya mengembalikan requisition unit tersebut. Lulus.
- `TestFilterUnitCodeTidakValid422` (b): format salah (`ops`, `TI!`, `A`, 21 karakter) dan kode tidak dikenal (`XYZ`) menghasilkan 422. Lulus.
- `TestFilterUnitCodeTidakMembukaScope` (c): recruiter OPS dengan `unitCode=TI` mendapat daftar kosong. `unitCode=OPS` tetap menampilkan requisition OPS. Lulus.
- `TestFilterUnitCodeNamaSamaKodeBeda` (d): unit kedua bernama sama, `OPS2`, dibuat di test. Filter `OPS` dan `OPS2` tidak tercampur. Lulus.
- E2E `form lowongan kosong lagi setelah lowongan dibuat`: lulus.
- E2E `ganti unit membuang permintaan tenaga kerja yang tidak lagi cocok`: lulus.

Hasil verifikasi setelah perbaikan (putaran kedua):

- `gofmt -l .` kosong. `go vet ./...`, `go build ./...`, dan `sqlc diff` exit 0.
- `go test ./... -count=1 -p 1` exit 0. `ok` untuk `internal/app`, `auth`, `cvparse`, `cvparse/eval`, `exam`, `identity`, `notify`, `platform`, `workflow`.
- `npm run gen:api`, `typecheck`, dan `lint` exit 0. `npm test`: 36 passed. `npm run build` exit 0.
- Playwright `track.spec.ts`: 5 passed. Suite penuh: 35 passed (desktop 32, mobile 3).
- `go test -race` tidak dijalankan ulang di putaran ini. Jalur kuota tidak berubah; hasil race putaran pertama tetap berlaku.
- Hasil putaran ini juga dicatat di `docs/STATUS.md` pada bagian 2026-11-28.

Catatan selama perbaikan:

- Pembuatan OpenAPI pertama gagal karena ringkasan PATCH mengandung `: `. Sudah diperbaiki sebelum verifikasi.
- E2E form kosong pertama gagal karena test tidak memilih track untuk lowongan tanpa permintaan. Yang salah adalah test, bukan aplikasi. Sudah diperbaiki.
- Pada putaran kedua, E2E menunggu opsi requisition muncul sebelum memilihnya, karena daftar sekarang dimuat dari server setelah unit dipilih.
- Diagnostik editor sempat menunjukkan `UnitCode` tidak dikenal. `go build ./...` lulus dan field itu ada di struct hasil `sqlc generate`, jadi diagnostik itu tidak dianggap error.
- Di laporan sebelumnya, blok `go vet ./...` tampil bercampur dengan log test. Yang benar: vet tidak menghasilkan output dan exit 0. Output asli dijalankan ulang di putaran ini.

Keputusan temuan 3: opsi C (dipilih pemilik). Implementasi:

- `GET /requisitions` menerima `unitCode` (opsional). Format salah menghasilkan 422 pada `unitCode`. Kode yang tidak ada di organisasi juga 422. Unit nonaktif tetap bisa difilter agar riwayat requisition bisa dicari.
- Filter ditambahkan sebagai `AND` di query yang sudah memuat scope, sehingga tidak bisa memperluas akses.
- Form lowongan hanya memuat permintaan untuk unit yang dipilih. Field unit harus dipilih dulu (`Pilih unit dulu.`).
- `gantiUnit` tidak lagi membandingkan nama. Mengganti unit membuang permintaan yang dipilih beserta track warisannya. Track yang dipilih manual tetap.
- OpenAPI: parameter `unitCode` dan respons 422 pada `GET /requisitions`. `gen:api` dijalankan.

---

## Pengerjaan 2: Paket 1 lanjutan, workflow sesuai track dan terbit wajib PTK (2026-11-30, Claude)

### Status

Selesai dan diuji di branch `feat/paket-1-track-ptk` (commit di atas 5dae843). Belum di-merge ke `main`.

### Latar belakang

Kajian ulang Paket 1 terhadap BRD (Bab 3.1, 3.3, 8.3, UAT-24) menemukan tiga hal yang ditutup di pengerjaan ini:

| Kode | Temuan | Bukti sebelum perbaikan |
|---|---|---|
| A1 | `check-all.ps1` belum pernah dijalankan untuk Paket 1 | Bagian "Belum selesai" Pengerjaan 1 |
| B1 | Workflow lowongan tidak terhubung ke track: lowongan MT bisa memakai workflow Operator atau standar | `CreateJob` memilih workflow lewat `workflowKey` bebas |
| B2 | Lowongan bisa diterbitkan tanpa permintaan tenaga kerja (PTK), sehingga batas kuota dan laporan MPP bolong | `requisitionId` opsional; `SetJobStatus` tidak memeriksa PTK. Endpoint publish juga belum punya test sama sekali |

### Yang dibuat dan diubah

| File | Jenis | Isi |
|---|---|---|
| `backend/db/migrations/0017_workflow_track.up.sql` | Baru | Kolom `workflows.track` (NULL = workflow umum), backfill tiga template track dari kuncinya |
| `backend/db/queries/workflow.sql` | Diubah | `CreateWorkflow` menerima `track` |
| `backend/db/sqlc/models.go`, `workflow.sql.go` | Generate | `sqlc generate` (sqlc 1.29.0); hanya kolom `track` bertambah |
| `backend/internal/recruitment/jobs.go` | Diubah | `workflowTidakCocok` (dipakai buat dan terbit) dan `syaratTerbit` (PTK disetujui di unit sama + workflow sesuai track) |
| `backend/internal/app/seed.go`, `seed_track.go` | Diubah | Template track diberi `track`; workflow standar tetap umum |
| `backend/internal/app/track_publish_test.go` | Baru | `TestJobWorkflowMatchesTrack`, `TestPublishRequiresApprovedRequisition` |
| `tests/e2e/track.spec.ts` | Diubah (tambah test) | E2E terbit lewat UI: tanpa PTK ditolak dengan pesan, dari PTK tampil di portal. Test lama tidak diubah |
| `contracts/openapi.yaml`, `frontend/src/lib/api-types.ts` | Diubah / generate | Deskripsi aturan dan kode galat di `POST /staff/jobs` dan `/publish`; 403 pada publish didokumentasikan |
| `docs/product/modules.md`, `docs/handover/user-guide.md`, `docs/handover/uat-template.md`, `docs/STATUS.md` | Diubah | Aturan baru, UAT-1 mencakup terbit tanpa PTK, hasil uji 2026-11-30 |

### Aturan dan keputusan

1. Workflow ber-track hanya untuk lowongan track yang sama. Lowongan `MT_S1_D4` wajib memakai workflow ber-track MT. Workflow umum (`standar`, track NULL) tetap boleh untuk OPERATOR dan STAFF, karena lima lowongan seed lama dan test lama bergantung padanya.
2. Pemeriksaan di `CreateJob` berjalan di dalam transaksi **setelah** track diwarisi dari PTK: lowongan dari PTK MT dengan workflow standar ditolak 422 `workflowKey`.
3. Terbit ditolak 409 (bukan 422) karena dialog terbit di UI hanya menampilkan `message`, dan galat terbit yang sudah ada (`invalid_status`) juga 409. Kode: `requisition_required` (tanpa PTK, atau PTK belum disetujui/unit lain) dan `workflow_track_mismatch` (data lama yang dibuat sebelum aturan B1).
4. PTK yang sudah disetujui saat ini tidak bisa dibatalkan (`cancel` hanya dari draft/submitted). Status PTK tetap dicek ulang saat terbit agar aturan tidak bolong bila pencabutan PTK kelak ditambahkan.
5. Urutan kunci saat terbit: lowongan lalu requisition, sama dengan ubah kuota.
6. Draft tanpa PTK tetap boleh dibuat; lowongan seed yang sudah terbit tanpa PTK tetap bisa ditutup. Aturan hanya berlaku saat terbit.
7. Tidak ada perubahan UI: dialog terbit sudah menampilkan pesan server, form lowongan sudah menampilkan galat field `workflowKey`.

### Hasil verifikasi

Dijalankan di laptop pemilik (PostgreSQL 17.5 lokal, database `ats_test`).

| Pemeriksaan | Hasil |
|---|---|
| `check-all.ps1 -SkipE2E` (gofmt, go vet, `sqlc diff`, go test DB riil, build backend, gen:api, typecheck, lint, Vitest, build frontend) | 10/10 lulus |
| `go test ./... -count=1 -p 1` | exit 0, `internal/app` 58,5 s. Lima test CV dilewati (Poppler/Tesseract tidak terpasang), tidak terkait perubahan ini |
| Dua test integrasi baru | lulus |
| Playwright `track.spec.ts` | 6 lulus |
| Playwright penuh (tanpa `cv.spec.ts`, konfigurasi sementara di luar repo karena `cvworker` butuh alat CV) | 35 lulus (desktop 32, mobile 3) |

### Belum dikerjakan (keputusan sadar, dari kajian yang sama)

| Kode | Hal | Usulan |
|---|---|---|
| B3 | Track masih CHECK tetap tiga nilai di database (BRD 8.3, M-4, K-01 meminta track dapat ditambah admin) | Pindah ke tabel master data saat paket konfigurasi dikerjakan |
| B4 | Tahap MCU dan Offering di template hanya placeholder | Paket MCU/Offering |
| B5 | Kuota melebihi headcount ditolak keras; BRD membolehkan dengan approval tambahan | Catat sebagai pengecualian di matriks kepatuhan |
| B6 | Perubahan kuota tidak mengirim notifikasi | Dampak ke kandidat kecil; tunda |
| B7 | Field PTK BRD 3.1: nomor PTK, PKWT/PKWTT, JD berversi, approval bertingkat | Paket PTK lanjutan |
| B8 | `PATCH` 404/`expectedVersion` vs publish/close 403/`version` | Rapikan dalam satu perubahan terpisah |
| - | `cv.spec.ts` dan lima test CV Go belum dijalankan di laptop pemilik | Pasang Poppler + Tesseract (`ops\windows\detect-tools.ps1 -Install`) lalu ulangi |

---

## Pengerjaan 3: Perbaikan dokumen yang tertinggal dari kode (2026-11-30, Claude)

### Status

Selesai. Hanya dokumen dan komentar `.env.example`; tidak ada perubahan kode, migrasi, kontrak, atau test. Di-commit di
branch `feat/paket-2-pendidikan-histori`, dibuat dari `feat/paket-1-track-ptk` (5dae843) lalu di-rebase ke atas Paket 1 lanjutan (fef8904), belum di-merge.

### Yang diperbaiki

| File | Sebelum | Sesudah |
|---|---|---|
| `docs/security/threat-model.md` | MFA "belum ada/belum diimplementasikan"; race detector "tidak dapat dijalankan"; template email "belum ada editor"; Redis "tidak tersedia di dev" | MFA TOTP + kode pemulihan (sejak 8f416cd) dengan test-nya; `go test -race` lulus 2026-11-23 (WinLibs); editor template berversi (`TestMessageTemplateEditor`); Redis ada di dev, dua instance API yang belum diuji; ClamAV dev teruji; log perilaku ujian |
| `docs/security/asvs-mapping.md` | Risiko sisa V2 "MFA belum ada" | MFA tercantum sebagai kontrol; risiko sisa: SSO belum ada |
| `docs/architecture/erd.md` | "versi 6"; penghapusan data pribadi "menunggu keputusan" | Versi 17; tabel baru dari migrasi 0007 sampai 0017 dirangkum; trigger `forbid_mutation_unless_erasure` (0014) dijelaskan |
| `docs/MENJALANKAN-APLIKASI.md` | Contoh `versi skema: 9`; path `D:\Portfolio<BEL>ts` | `versi skema: 17`; `D:\Portfolio\ats\…`; catatan versi Go |
| `docs/STATUS.md` | Path `backend<BS>in\migrate.exe`; Git "tanpa remote"; Go 1.24.5 saja | `backend\bin\migrate.exe`; remote GitHub; `go.mod` meminta 1.26 sejak d64360d |
| `docs/operations/windows-dev.md` | `tools` + baris baru + `edis` (tabel patah); `db<BEL>ts-uji.hdb` | `tools\redis`; `db\ats-uji.hdb`; catatan versi Go |
| `docs/handover/handover.md` | "belum di-push ke remote mana pun" | Remote `origin` GitHub |
| `docs/handover/known-issues.md` | Asynq "diganti worker outbox" | Outbox tanpa Asynq; Asynq hanya sinyal antrean CV (ADR-0008) |
| `docs/cv-parsing.md` | "Eksekusi retensi otomatis belum ada" | Tersedia, mati secara bawaan; anonimisasi menghapus dokumen dan hasil CV |
| `README.md` | Go 1.24; daftar `cmd/` tanpa `cvworker` | Go 1.24+ dengan catatan toolchain 1.26 (sesuai `preflight.ps1`); `cvworker` dan alat CV |
| `.env.example` | Rujukan `ops/windows/new-keys.ps1` (tidak ada) | `ops/windows/new-env.ps1`, atau `head -c 32 /dev/urandom \| base64` di Linux |

`<BEL>` dan `<BS>` adalah karakter kontrol 0x07 dan 0x08 di berkas: backslash + huruf (`\a`, `\b`, `\r`) termakan
saat berkas ditulis. Pemindaian seluruh `*.md`, `*.ps1`, `*.sh`, `*.yaml`, `*.yml`, `*.conf`, `*.service`, dan
`.env.example` yang ter-track kini tidak menemukan karakter kontrol lain.

### Verifikasi

- Tidak ada karakter kontrol (selain tab/LF) di berkas teks ter-track; akhiran baris tetap LF.
- Nama test, kolom, migrasi, dan commit yang dirujuk dicek ke kode: `TestMFAEnrollmentLoginRecoveryAndReset`,
  `TestMFAEnforcedForPrivilegedRoles`, `TestMessageTemplateEditor`, migrasi 0007 sampai 0017, `preflight.ps1` (minimum Go 1.24).
- `go build ./...` dan `go vet ./...` di `backend` exit 0 (sebelum perubahan dokumen; kode tidak berubah).

### Belum dikerjakan

- Diagram mermaid di `erd.md` belum digambar ulang untuk tabel 0007 sampai 0017 (baru dirangkum dalam tabel).
- Endpoint admin lama (pengguna, penugasan, pengaturan, audit, daftar peran) masih belum ada di `contracts/openapi.yaml`.
- `docs/proposal/Prompt-Paket-Ringan-BRD.md`, sumber Paket 1, dirujuk di atas tetapi tidak ada di repo.

---

## Pengerjaan 4: Paket 2 BRD, pendidikan minimum dan kategori histori lamaran (2026-11-30, Claude)

### Status

Selesai dan diuji di branch `feat/paket-2-pendidikan-histori`. Di-push ke `origin` pada 2026-11-30 bersama Paket 1
lanjutan (sempat ditolak 403 sampai akun GitHub di laptop pemilik diberi akses Write). Belum di-merge. Rencana disetujui
pemilik pada 2026-11-30.

### Keputusan (disetujui pemilik)

| # | Keputusan | Isi |
|---|---|---|
| D1 | Kode jenjang minimum | `SMA_SMK` < `D3` < `S1_D4` < `S2`. Jenjang profil: SMA/SMK = `SMA_SMK`, D3, D4/S1 = `S1_D4`, S2, S3 (di atas S2). `Lainnya` tidak memenuhi minimum apa pun |
| D2 | IPK minimum | `min_gpa` opsional 0 sampai 4. IPK diambil dari riwayat pendidikan yang memenuhi jenjang minimum; tanpa IPK = tidak memenuhi. Jurusan tidak divalidasi otomatis |
| D3 | Pemicu Kuning | Lamaran `rejected` di track yang sama dalam masa cooldown, dihitung dari `stage_entered_at` saat ditolak; tahap ditolak ditampilkan |
| D4 | Cooldown | `history.cooldown_months.OPERATOR`, `.STAFF`, `.MT_S1_D4`, rentang 1 sampai 60, bawaan 6 |
| D5 | `effective_at` | Pembaca pengaturan memakai **versi terbaru** di riwayat yang `effective_at <= now()` (jam database); dipakai cooldown dan retensi privasi. Revisi yang lebih baru menggantikan jadwal versi sebelumnya |
| D6 | Lamaran di luar scope | Kategori dihitung dari semua lamaran kandidat; alasan untuk lamaran di luar scope hanya track dan tanggal |
| D7 | Kode galat apply | `409 education_not_met`, selaras dengan precondition apply lain |

Lowongan `MT_S1_D4` wajib `min_education` minimal `S1_D4` (juga bila track diwarisi dari PTK). Syarat pendidikan hanya diisi saat
lowongan dibuat; `PATCH` tetap hanya kuota. Migrasi `0018`.

### Yang dibuat dan diubah

| File | Jenis | Isi |
|---|---|---|
| `backend/db/migrations/0018_pendidikan_minimum.up.sql` | Baru | `job_openings.min_education`, `min_gpa` + CHECK (IPK hanya bersama jenjang) |
| `backend/db/queries/recruitment.sql` | Diubah | `CreateJob` (syarat), `ListStaffJobs` (syarat), `GetApplication` (`job_track`), `ListOtherApplicationsOfCandidate` (`job_track`, `stage_entered_at`, `last_from_stage`) |
| `backend/db/queries/admin.sql` | Diubah | `GetEffectiveSetting` baru; `UpsertSetting` memakai jam database bila `effectiveAt` kosong |
| `backend/db/sqlc/*` | Generate | `sqlc generate` |
| `backend/internal/platform/settings.go` | Baru | `EffectiveSetting`: pembaca nilai berlaku, dipakai `recruitment` dan `privacy` tanpa dependensi ke paket `settings` |
| `backend/internal/recruitment/education.go`, `history.go` (+ `_test.go`) | Baru | Fungsi murni `educationShortfall` dan `categorize` dengan unit test |
| `backend/internal/recruitment/jobs.go` | Diubah | Validasi `minEducation`/`minGpa`, MT wajib S1/D4 setelah pewarisan track, audit, detail publik memuat syarat |
| `backend/internal/recruitment/applications.go` | Diubah | `Apply`: 409 `education_not_met`; `GetApplication`: `historyCategory` |
| `backend/internal/settings/handler.go` | Diubah | Tiga kunci cooldown; riwayat dan audit memakai `effective_at` dari database |
| `backend/internal/privacy/retention.go` | Diubah | `Policy` membaca nilai berlaku (jadwal belum berlaku tidak dipakai) |
| `backend/internal/app/seed.go` | Diubah | Lowongan MT seed bersyarat `S1_D4` |
| `backend/internal/app/education_history_test.go` | Baru | 5 test integrasi Paket 2 |
| `backend/internal/app/track_test.go`, `track_publish_test.go` | Diubah | Pembuatan lowongan MT ditambah field `minEducation`; `TestCandidateAppliesTwoTracks` menaikkan profil kandidat ke S1 sebelum melamar MT (asersi tidak berubah) |
| `contracts/openapi.yaml`, `frontend/src/lib/api-types.ts` | Diubah / generate | `MinEducationOrNull`, `HistoryCategory`, field baru `StaffJob`/`JobInput`/`PublicJobDetail`/`ApplicationDetail`, kode `education_not_met` |
| `frontend/src/features/backoffice/jobs.tsx` | Diubah | Field Pendidikan minimum dan IPK minimum; track MT mengisi `S1_D4` otomatis; syarat di daftar lowongan |
| `frontend/src/features/career/routes.tsx` | Diubah | Bagian "Syarat pendidikan"; dialog lamar menampilkan alasan `education_not_met` dan menyembunyikan tombol kirim |
| `frontend/src/features/backoffice/applications.tsx` | Diubah | Bagian "Kategori histori" (badge Hijau/Kuning, alasan, catatan peninjauan manusia) |
| `frontend/src/lib/format.ts` | Diubah | `minEducationLabel`, `educationRequirement` |
| `tests/e2e/education.spec.ts` | Baru | 2 E2E |
| `docs/product/modules.md`, `docs/product/assumptions.md`, `docs/handover/user-guide.md`, `docs/handover/uat-template.md`, `docs/architecture/erd.md`, `docs/MENJALANKAN-APLIKASI.md`, `docs/STATUS.md` | Diubah | Aturan, nilai awal yang menunggu konfirmasi, panduan per peran, UAT 18 dan 19, migrasi 0018, hasil uji |

### Deviasi dari prompt Paket 2 (`Prompt-Paket-Ringan-BRD.md`)

1. **Tanpa endpoint baru `GET /applications/{id}/history`.** Detail lamaran staf sudah memuat `otherApplications` (terbatas scope) dan `hiddenOtherApplications`; kategori ditambahkan ke respons yang sama sebagai `historyCategory`. Aturan scope yang sudah teruji dipakai ulang.
2. **Kode galat apply 409**, bukan 422 (D7).
3. **Pemeriksaan syarat hanya di server.** Halaman lowongan menampilkan syarat; alasan tidak memenuhi muncul dari respons server di dialog lamar dan tombol kirim disembunyikan, tanpa logika jenjang/IPK kedua di klien.
4. **Test 1 "kandidat tanpa data pendidikan → 422"** tidak dapat terjadi lewat API (profil wajib berpendidikan sebelum melamar). Kasus itu diuji di unit (`TestEducationShortfall`: tanpa riwayat, `Lainnya`).
5. **Perbaikan `effective_at` (D5)** juga memengaruhi retensi privasi: jadwal retensi yang belum tiba kini tidak berlaku. Sebelumnya nilai terjadwal langsung berlaku (bug lama).
6. `TestCandidateAppliesTwoTracks` (Paket 1) diberi satu langkah persiapan: profil kandidat dinaikkan ke S1, karena lowongan MT seed kini mensyaratkan S1/D4.

### Hasil verifikasi

| Pemeriksaan | Hasil |
|---|---|
| `check-all.ps1 -SkipE2E` | 10/10 lulus |
| Unit `TestEducationShortfall` (14 kasus), `TestCategorize` | lulus |
| 5 test integrasi Paket 2 + test Paket 1 terkait | lulus |
| Playwright `education.spec.ts` | 2 lulus |
| Playwright penuh tanpa `cv.spec.ts` | 37 lulus (desktop 34, mobile 3) |

### Belum dikerjakan

| Hal | Catatan |
|---|---|
| Kategori Merah, rehire/eks-karyawan, no-show, antrean Need Review, SLA/eskalasi/delegasi (BRD 4.2 sampai 4.4) | Butuh data eks-karyawan dan modul approval baru |
| Cooldown per jenis tes (BRD 4.3) | Saat ini per track; pemicu = ditolak di tahap apa pun |
| Validasi jurusan | Jurusan teks bebas; hanya ditampilkan untuk HR |
| Ubah syarat pendidikan setelah lowongan dibuat | Sengaja tidak ada; bila dibutuhkan harus berversi dan memberi notifikasi (BRD 3.1) |
| `cv.spec.ts` dan lima test CV Go di laptop pemilik | Butuh Poppler + Tesseract |

---

## Pengerjaan 5: Paket 3 BRD, kebijakan perangkat ujian, layar penuh, PIN sesi (2026-11-30, Claude)

### Status

Selesai dan diuji di branch `feat/paket-2-pendidikan-histori` (di atas Paket 2). Belum di-merge. Rencana (keputusan E1 sampai E14) disetujui pemilik pada 2026-11-30. Migrasi `0019`; migrasi berikutnya `0020`.

### Alur start ujian sebelum perubahan

`POST /exam-invitations/:id/start` → `exam.Start` dalam satu transaksi: kunci peserta, cek pemilik (404), undangan dibatalkan (409), attempt `in_progress` dikembalikan apa adanya (start ulang), jendela jadwal dan kuota attempt, lalu membuat attempt dan item acak. Start tidak punya body. Tombol "Lanjutkan ujian" membuka `GET /exam-attempts/:id` tanpa lewat start. Examiner memegang `exams.manage`. Belum ada UI staf untuk membuat jadwal.

### Keputusan (disetujui pemilik)

| # | Keputusan | Isi |
|---|---|---|
| E1 | Kebijakan | Hanya `any` (bawaan) dan `desktop_only`. `mobile_only` tidak dibuat (tidak ada kebutuhan BRD) |
| E2 | Ukuran layar | Memakai `screen.width`, bukan lebar jendela, ambang 1024 px |
| E3 | Bukan desktop | Lebar < 1024, `(pointer: coarse)` sebagai pointer utama, UA ponsel/tablet, atau UA Macintosh dengan `maxTouchPoints > 1` (iPadOS). Data kosong/rusak: ditolak di `desktop_only`, boleh di `any` |
| E4 | Kapan dicek | Header `X-Exam-Device` di start, start ulang, dan `GET /exam-attempts/:id`. Simpan, kirim, dan activity tidak dicek |
| E5 | Penolakan | `409 device_not_allowed`; audit `exam.start_rejected` (outcome `denied`, tanpa UA mentah) ditulis di luar transaksi start yang di-rollback |
| E6 | Izin | `exams.proctor` baru untuk PIN (HR Admin; Super Admin lewat trigger 0015; examiner tidak) |
| E7 | Digest PIN | HMAC-SHA256 berkunci `SESSION_KEY` atas jadwal + PIN, dibandingkan `hmac.Equal` |
| E8 | Penyimpanan PIN | Kolom di `exam_schedules`; PIN baru menimpa PIN lama |
| E9 | Alasan | Terbit pertama tanpa alasan; ganti dan perpanjang wajib alasan minimal 5 karakter. Perpanjang = sekarang + N menit (1 sampai 120), juga untuk PIN yang sudah kedaluwarsa |
| E10 | Kode galat | `pin_required`, `pin_invalid`, `pin_expired`, 429 (10 tebakan per 10 menit per peserta; 5 tanpa Redis karena limiter lokal membagi dua) |
| E11 | Urutan cek | Pemilik → dibatalkan → perangkat → start ulang → kuota → jendela → PIN → buat attempt |
| E12 | Kind tak dikenal | Tetap diabaikan (`accepted` tidak bertambah), bukan 4xx |
| E13 | Scope | Jadwal berlaku seluruh organisasi; "di luar scope" diuji sebagai jadwal tak dikenal → 404 |
| E14 | UI staf | Form "Buat jadwal" baru dan panel PIN sesi di monitor jadwal |

### Yang dibuat dan diubah

| File | Jenis | Isi |
|---|---|---|
| `backend/db/migrations/0019_exam_device_pin.up.sql` | Baru | Kolom kebijakan dan PIN di `exam_schedules` (+ CHECK digest/kedaluwarsa bersamaan), CHECK `exam_attempt_events.kind` diperluas, izin `exams.proctor` untuk HR Admin |
| `backend/db/queries/exam.sql`, `backend/sqlc.yaml`, `backend/db/sqlc/*` | Diubah / generate | `CreateSchedule` (kebijakan, wajib PIN), `ListSchedules`/`ListCandidateInvitations` (kolom baru), `GetScheduleByParticipant`, `LockSchedule`, `IssueSchedulePin`, `ExtendSchedulePin`; `exam_schedules.pin_digest` → `json:"-"` (monitor dan respons buat jadwal memakai `s.*`) |
| `backend/internal/exam/device.go` (+ `device_test.go`) | Baru | `ParseDeviceHeader`, `DeviceDecision` (fungsi murni), golongan perangkat untuk audit |
| `backend/internal/exam/pin.go` | Baru | `newPIN` (crypto/rand), `pinDigest` (HMAC), `checkPIN` (rate limit), handler `IssuePin`, `ExtendPin` |
| `backend/internal/exam/service.go` | Diubah | `Start` menerima `StartGate` (perangkat + PIN), `DeviceRejected` |
| `backend/internal/exam/handler.go` | Diubah | Start membaca body opsional `{pin}` dan header perangkat; `failDevice` (audit + 409); `Resume` memeriksa perangkat untuk attempt berjalan; `CreateSchedule` memvalidasi kebijakan |
| `backend/internal/exam/activity.go`, `frontend/src/features/exam/activity.ts` | Diubah | `fullscreen_enter`, `fullscreen_exit` (daftar yang sama ada di CHECK 0019; ubah ketiganya bersamaan) |
| `backend/internal/auth/authz.go`, `backend/internal/app/seed.go`, `backend/internal/app/router.go`, `backend/cmd/loadseed/main.go` | Diubah | Izin dan katalog, seed HR Admin + jadwal seed `any`, dua rute PIN, `Handler` mendapat `PinKey`/`Limiter`, loadseed menulis kebijakan `any` |
| `backend/internal/app/exam_device_pin_test.go` | Baru | 3 test integrasi Paket 3 |
| `backend/internal/app/exam_test.go` | Diubah | `scheduleID()` memakai `ORDER BY created_at, id` (sebelumnya `LIMIT 1` tanpa urutan; jadwal baru di test bisa terpilih) |
| `contracts/openapi.yaml`, `frontend/src/lib/api-types.ts` | Diubah / generate | Parameter `X-Exam-Device`, body start `{pin}`, schema `DevicePolicy`/`PinInput`, respons daftar jadwal, dua endpoint PIN, kode galat baru, kind layar penuh |
| `frontend/src/features/exam/device.ts` | Baru | `deviceHeaders()`, label kebijakan |
| `frontend/src/features/exam/ExamRoom.tsx` | Diubah | Header perangkat saat memuat attempt, judul "Perangkat tidak sesuai", tombol "Masuk layar penuh" |
| `frontend/src/features/candidate/routes.tsx` | Diubah | Label kebijakan/PIN di undangan, input PIN, galat per undangan, header perangkat saat start |
| `frontend/src/features/backoffice/exams.tsx` | Diubah | Form "Buat jadwal", panel PIN sesi, kebijakan di daftar dan monitor, label layar penuh di log perilaku |
| `tests/e2e/device-pin.spec.ts` | Baru | 3 E2E |
| `docs/product/{modules,authorization,assumptions}.md`, `docs/security/threat-model.md`, `docs/handover/{user-guide,uat-template}.md`, `docs/architecture/erd.md`, `docs/MENJALANKAN-APLIKASI.md`, `docs/STATUS.md` | Diubah | Aturan + batasan kejujuran, izin baru, nilai awal, ancaman tebak PIN dan pemalsuan perangkat, panduan, UAT 20 dan 21, migrasi 0019, hasil uji |

### Deviasi dari prompt Paket 3 (`Prompt-Paket-Ringan-BRD.md`)

1. Tanpa `mobile_only` (E1); test unit memakai kasus iPadOS-sebagai-Mac dan laptop layar sentuh sebagai pengganti.
2. Lebar layar (`screen.width`), bukan lebar viewport (E2).
3. Perangkat juga dicek saat membuka attempt (E4); tanpa itu kebijakan mudah dilewati lewat "Lanjutkan ujian".
4. Kind activity tak dikenal tetap diabaikan, bukan ditolak (E12).
5. Test "staf di luar scope → 404" menjadi jadwal tak dikenal → 404 (E13).
6. Izin baru `exams.proctor` (E6); tanpa itu test "examiner → 403" mustahil.
7. Digest PIN memakai HMAC berkunci, bukan pola `email_tokens` (sha256 polos) (E7).
8. Form "Buat jadwal" ditambahkan karena sebelumnya jadwal hanya bisa dibuat lewat API/seed (E14).

### Ditemukan dan diperbaiki selama pengerjaan

| Temuan | Perbaikan |
|---|---|
| PIN yang baru terbit hilang dari layar: muat ulang monitor memasang ulang panel PIN, padahal PIN hanya tampil sekali (ketahuan dari E2E) | State PIN yang ditampilkan dipindah ke `ScheduleMonitor` |
| Seed dan loadseed mengirim kebijakan kosong ke `CreateSchedule` (melanggar CHECK) | Keduanya menulis `exam.DevicePolicyAny` |
| `scheduleID()` di test Go dan `moveToExamAndInvite` (E2E, `items[0]` urut `opens_at DESC`) bisa memilih jadwal baru buatan test lain | Test Go diurutkan `created_at`; jadwal di E2E Paket 3 dibuka 30 hari lalu agar jadwal seed tetap pertama |

### Hasil verifikasi

Dijalankan di laptop pemilik (PostgreSQL 17.5 lokal, database `ats_test`; E2E juga memakai `ats_test` karena `ats_e2e` belum ada).

| Pemeriksaan | Hasil |
|---|---|
| `check-all.ps1 -SkipE2E` | 10/10 lulus (`sqlc diff` dilewati skrip karena `sqlc` tidak di PATH; dijalankan manual dari `tools/sqlc`: exit 0) |
| Unit `TestDeviceDecision` (16 kasus), `TestParseDeviceHeader`, `TestNewPIN` | lulus |
| `TestExamDevicePolicy`, `TestExamFullscreenEvents`, `TestExamSessionPIN` + `TestExamActivityLog`, `TestExamProtocolOnRealDB` | lulus |
| Playwright `device-pin.spec.ts` | 3 lulus |
| Playwright penuh tanpa `cv.spec.ts` | 40 lulus (desktop 37, mobile 3) |

### Batasan yang diketahui

| Hal | Catatan |
|---|---|
| Deteksi perangkat dapat dipalsukan | Disengaja dan tertulis di `modules.md` dan threat model; gunakan bersama pengawasan |
| PIN per jadwal, bukan per ruang/gelombang | Satu PIN aktif per jadwal; ruang berbeda = jadwal berbeda |
| Penolakan PIN salah tidak diaudit | Hanya dibatasi rate limit; penolakan perangkat diaudit |
| Migrasi memeriksa ulang CHECK `exam_attempt_events` di bawah kunci | Jalankan di luar jam ujian |
| `cv.spec.ts` dan lima test CV Go | Butuh Poppler + Tesseract |
| `check-all.ps1` melewati `sqlc diff` bila `sqlc` tidak di PATH | Tambahkan `tools\sqlc` ke PATH sebelum menjalankan skrip |

---

## Pengerjaan 6: Paket 4 BRD, pengumuman bertarget dan opt-in talent pool (2026-11-30, Claude)

### Status

Selesai dan diuji di branch `feat/paket-4-pengumuman-talent-pool` (dibuat dari `release/all-paket-ready`), lalu di-merge `--no-ff` ke `release/all-paket-ready`. Rencana (keputusan F1 sampai F15) disetujui pemilik pada 2026-11-30. Migrasi `0020`; migrasi berikutnya `0021`.

### Struktur branch sejak 2026-11-30

`release/all-paket-ready` (dari `main`) adalah branch integrasi. Isinya hanya merge commit `--no-ff` per paket, berurutan: Paket 1 (`feat/paket-1-track-ptk`), Paket 2 (dari `a936ea8`, karena ujung `feat/paket-2-pendidikan-histori` juga memuat Paket 3), Paket 3 (`feat/paket-3-perangkat-pin`), Paket 4 (branch ini). Paket baru dibuat dari branch rilis sebagai `feat/paket-N-...` lalu di-merge kembali setelah semua gerbang lulus. Satu paket dapat dibatalkan utuh dengan `git revert -m 1 <merge>`. Jangan menaruh commit biasa langsung di branch rilis.

### Keputusan (disetujui pemilik)

| # | Keputusan | Isi |
|---|---|---|
| F1 | Letak modul | `recruitment/announcements.go` dan `talentpool.go`; tanpa paket baru |
| F2 | Izin | `announcements.manage` untuk HR Admin; Super Admin lewat trigger 0015 |
| F3 | Scope | Sasaran `all`/`track` boleh oleh pemegang izin berscope apa pun. Sasaran `job` wajib lowongan dalam scope: 422 `targetJobId` saat membuat, 404 saat mengubah/terbit/tarik, tidak tampil di daftar staf |
| F4 | Status | `draft → published → withdrawn` dan `draft → withdrawn`; draft dan terbit dapat diubah dengan `version` (basi 409 `stale_version`); ditarik tidak dapat diubah atau diterbitkan ulang; tidak ada hapus |
| F5 | Periode | `visible_from` wajib; `visible_until` boleh kosong, bila diisi harus setelah mulai |
| F6 | Audit | Buat, ubah, terbit, tarik diaudit (`announcement.*`); tarik wajib alasan 5 sampai 500 karakter |
| F7 | API baca | `GET /announcements?track=`, `announcements` di `GET /jobs/{slug}`, `GET /me/announcements` (semua status lamaran) |
| F8 | Cache | Daftar portal memakai `PublicCache` (TTL 30 detik, invalidasi saat ubah/terbit/tarik) |
| F9 | Isi | Teks polos ≤ 5000, dirender sebagai teks React (`whitespace-pre-line`), tanpa `dangerouslySetInnerHTML` |
| F10 | Talent pool | `talent_pool_consents` append-only (`forbid_mutation`); status = baris terbaru |
| F11 | Teks persetujuan | `TalentPoolConsentText`/`Version` (`2026-11-v1`) di backend, dikirim lewat `GET /me/talent-pool` |
| F12 | Perubahan | `PUT /me/talent-pool {optIn}` idempoten; baris user di-lock; riwayat itu sendiri menjadi jejak (tanpa audit tambahan) |
| F13 | Anonimisasi | Menambah baris `opted_in=false, source='erasure'` bila sedang setuju; riwayat lama tetap |
| F14 | Ekspor | Bagian `talent_pool` di ekspor permintaan akses |
| F15 | Staf | Detail lamaran hanya `talentPool.optedIn` |

### Yang dibuat dan diubah

| File | Jenis | Isi |
|---|---|---|
| `backend/db/migrations/0020_pengumuman_talent_pool.up.sql` | Baru | `announcements` (CHECK sasaran, periode, status), `talent_pool_consents` + trigger append-only, izin `announcements.manage` |
| `backend/db/queries/announcements.sql`, `backend/db/sqlc/*` | Baru / generate | CRUD berversi, publish, withdraw, daftar staf/publik/lowongan/kandidat, lock user, riwayat persetujuan |
| `backend/internal/recruitment/announcements.go` | Baru | Validasi, scope sasaran lowongan, handler staf/publik/kandidat, invalidasi cache |
| `backend/internal/recruitment/talentpool.go` | Baru | Teks/versi persetujuan, `GET/PUT /me/talent-pool`, status untuk detail lamaran |
| `backend/internal/recruitment/applications.go`, `jobs.go` | Diubah | `talentPool` di detail lamaran staf; `announcements` di detail lowongan publik |
| `backend/internal/privacy/export.go`, `privacy.go` | Diubah | Bagian ekspor `talent_pool`; anonimisasi mencabut persetujuan |
| `backend/internal/auth/authz.go`, `backend/internal/app/seed.go`, `router.go` | Diubah | Izin + katalog, HR Admin, delapan rute |
| `backend/internal/app/announcement_talentpool_test.go` | Baru | 3 test integrasi |
| `contracts/openapi.yaml`, `frontend/src/lib/api-types.ts` | Diubah / generate | Endpoint dan schema `JobAnnouncement`, `PublicAnnouncement`, `AnnouncementInput`, `Announcement`, `TalentPool`; `PublicJobDetail.announcements`, `ApplicationDetail.talentPool` |
| `frontend/src/features/backoffice/announcements.tsx` | Baru | Halaman `/staf/pengumuman` (daftar, buat/ubah, terbitkan, tarik beralasan) |
| `frontend/src/features/career/announcements.tsx` | Baru | `AnnouncementList` (isi sebagai teks) |
| `frontend/src/features/career/routes.tsx`, `candidate/routes.tsx`, `backoffice/{routes,applications}.tsx` | Diubah | Pengumuman di portal, detail lowongan, akun kandidat; bagian talent pool di profil; status di detail lamaran; menu staf |
| `tests/e2e/announcement.spec.ts` | Baru | 2 E2E |
| `docs/product/{modules,authorization,privacy,assumptions}.md`, `docs/handover/{user-guide,uat-template}.md`, `docs/architecture/erd.md`, `docs/MENJALANKAN-APLIKASI.md`, `docs/STATUS.md` | Diubah | Aturan, izin, privasi talent pool, nilai sementara, panduan, UAT 22 dan 23, migrasi 0020, hasil uji |

### Deviasi dari prompt Paket 4 (`Prompt-Paket-Ringan-BRD.md`)

1. Test 9 ("kandidat lain mengubah opt-in orang lain → 404") tidak dapat dicoba karena endpoint kandidat hanya `/me` tanpa ID. Yang diuji: staf ditolak 403, kandidat lain hanya melihat miliknya, dan tidak ada riwayat tercipta untuknya.
2. `visible_until` boleh kosong (F5).
3. Pengumuman diambil lewat endpoint terpisah `GET /announcements` dan disisipkan di detail lowongan, tanpa mengubah respons daftar lowongan.
4. Tanpa audit tambahan untuk perubahan talent pool: tabel riwayat append-only sudah menjadi jejaknya (F12).

### Ditemukan dan diperbaiki selama pengerjaan

| Temuan | Perbaikan |
|---|---|
| Checkbox talent pool baru berubah setelah respons server (klik terasa tidak berpengaruh; ketahuan dari E2E) | Checkbox langsung mengikuti klik selama permintaan berjalan; status tertulis berasal dari respons server |
| Sisipan panduan kandidat dan baris UAT sempat salah urutan | Diperbaiki sebelum commit |

### Hasil verifikasi

| Pemeriksaan | Hasil |
|---|---|
| `check-all.ps1 -SkipE2E` | 10/10 lulus; `sqlc diff` manual exit 0 |
| `TestAnnouncementValidationAndAccess`, `TestAnnouncementVisibility`, `TestTalentPoolConsent` (+ `TestPrivacyExportAnonymizeAndRetention` lama) | lulus |
| Playwright `announcement.spec.ts` | 2 lulus |
| Playwright penuh tanpa `cv.spec.ts` | 42 lulus (desktop 39, mobile 3) |
| `test-upgrade.ps1 -FromRef main` | Skema 15 → 20, data utuh; izin di HR Admin dan Super Admin; trigger append-only terpasang |

### Belum dikerjakan

| Hal | Catatan |
|---|---|
| Pencarian dan pemanfaatan talent pool oleh staf | Paket tersendiri; paket ini hanya persetujuan |
| Pengiriman pengumuman lewat email/WhatsApp, lampiran | Di luar paket |
| Teks persetujuan talent pool final | Keputusan pelanggan (HR + Legal) |
| `cv.spec.ts` dan lima test CV Go | Butuh Poppler + Tesseract |

---

## Pengerjaan 7: Paket 5 BRD, laporan MPP Fulfillment per PTK; rekap status paket (2026-11-30, Claude)

### Status

Selesai dan diuji di branch `feat/paket-5-laporan-mpp` (dari `release/all-paket-ready`), lalu di-merge `--no-ff` ke `release/all-paket-ready`. Rencana (keputusan G1 sampai G12) disetujui pemilik pada 2026-11-30. Migrasi `0021`; migrasi berikutnya `0022`. Dengan ini kelima paket di `Prompt-Paket-Ringan-BRD.md` selesai.

### Rekap status paket BRD ringan

| Paket | Isi | Branch | Migrasi | Status |
|---|---|---|---|---|
| 1 | Track, field PTK, kuota, template workflow; lanjutan: workflow sesuai track, terbit wajib PTK | `feat/paket-1-track-ptk` | 0016, 0017 | Di-merge ke `release/all-paket-ready` (merge `c0a1b18`) |
| 2 | Pendidikan minimum, kategori histori lamaran (+ perbaikan dokumen) | `feat/paket-2-pendidikan-histori` (merge dari `a936ea8`) | 0018 | Di-merge (merge `a648a6f`) |
| 3 | Kebijakan perangkat ujian, layar penuh, PIN sesi | `feat/paket-3-perangkat-pin` | 0019 | Di-merge (merge `d972a19`) |
| 4 | Pengumuman bertarget, opt-in talent pool | `feat/paket-4-pengumuman-talent-pool` | 0020 | Di-merge (merge `2dd5f7a`) |
| 5 | Laporan MPP Fulfillment per PTK | `feat/paket-5-laporan-mpp` | 0021 | Di-merge (pengerjaan ini) |

Belum ada yang di-merge ke `main`. Langkah berikutnya bila disetujui: pull request `release/all-paket-ready` → `main`.

### Sisa pekerjaan (gabungan dari semua pengerjaan)

| Asal | Hal | Catatan |
|---|---|---|
| P1 (B3) | Track masih CHECK tetap tiga nilai; BRD meminta track dapat ditambah admin | Pindah ke master data saat paket konfigurasi |
| P1 (B4) | Tahap MCU dan Offering di template workflow hanya placeholder | Paket MCU/Offering |
| P1 (B5) | Kuota melebihi headcount ditolak keras; BRD membolehkan dengan approval tambahan | Catat sebagai pengecualian di matriks kepatuhan |
| P1 (B6) | Perubahan kuota tidak mengirim notifikasi | Ditunda |
| P1 (B7) | Nomor PTK, PKWT/PKWTT, JD berversi, approval PTK bertingkat | Paket PTK lanjutan |
| P1 (B8) | `PATCH` lowongan 404/`expectedVersion` vs publish/close 403/`version` | Rapikan terpisah |
| P2 | Kategori Merah, rehire, no-show, antrean Need Review, SLA/eskalasi/delegasi | Butuh data eks-karyawan dan modul approval |
| P2 | Cooldown per jenis tes; validasi jurusan; ubah syarat pendidikan setelah lowongan dibuat | Ditunda / sengaja tidak ada |
| P3 | PIN per ruang/gelombang; penolakan PIN salah tidak diaudit | Satu PIN per jadwal |
| P4 | Pemanfaatan talent pool oleh staf; pengumuman lewat email/WhatsApp, lampiran; teks persetujuan final | Paket tersendiri / keputusan pelanggan |
| P5 | Grafik; laporan BRD Bab 6 no. 2 dan seterusnya; indeks `requisitions(decided_at)` | Indeks bila terukur lambat |
| Dokumen | Diagram mermaid ERD untuk tabel 0007 ke atas; endpoint admin lama dan `GET /reports/recruitment`, `/reports/exports` (GET), `/link`, `/download` belum di `openapi.yaml` | Celah lama |
| Lingkungan | `cv.spec.ts` dan lima test CV Go belum jalan di laptop pemilik; `check-all.ps1` melewati `sqlc diff` bila `sqlc` tidak di PATH | Pasang Poppler + Tesseract; tambah `tools\sqlc` ke PATH |
| BRD di luar paket ringan | Psikotes Kraepelin/CFIT/SJT, generator soal per batch, interpretasi AI, QR absensi, MCU/Offering/PKWT, migrasi HRIS, lamaran ulang ke lowongan sama, dokumen sensitif | Sengaja tidak masuk paket ringan (kompleks atau berisiko) |

### Keputusan (disetujui pemilik)

| # | Keputusan | Isi |
|---|---|---|
| G1 | PTK dalam laporan | Status `approved`, `decided_at` dalam rentang (tanggal zona organisasi, inklusif, maks 2 tahun) |
| G2 | Scope | `reports.read`: org-wide, unit PTK dalam scope, atau lowongan PTK dalam scope lowongan |
| G3 | Pelamar | Dua angka: lamaran dan kandidat unik |
| G4 | Aktif, diterima | Status lamaran saat ini; satu kursi per lamaran diterima |
| G5 | Gap, persen | Gap = maks(headcount − diterima, 0); terpenuhi = min(diterima, headcount)/headcount, 2 desimal, setengah ke atas dengan bilangan bulat |
| G6 | Time-to-fill | Hari kalender zona organisasi dari persetujuan ke hire ke-headcount; null bila belum penuh |
| G7 | Filter, ringkasan | `from`, `to`, `track`, `unit` (422 bila tidak dikenal); ringkasan per track tanpa kandidat unik |
| G8 | Total kuota | Jumlah kuota semua lowongan dari PTK (draft, terbit, tutup) |
| G9 | Perhitungan | Satu query CTE + fungsi Go murni `BuildMPP`, dipakai dashboard dan ekspor |
| G10 | Ekspor | `kind = "mpp"` lewat `exports`, migrasi `0021` memperluas CHECK |
| G11 | UI | Bagian baru di `/staf/laporan` |
| G12 | Data uji | Seed tidak diubah; E2E membuat data lewat API; status diterima diuji di Go dengan fixture DB |

### Yang dibuat dan diubah

| File | Jenis | Isi |
|---|---|---|
| `backend/db/migrations/0021_ekspor_mpp.up.sql` | Baru | CHECK `exports.kind` + `mpp` |
| `backend/db/queries/reporting.sql`, `backend/db/sqlc/*` | Diubah / generate | `MPPFulfillment` (CTE PTK, lamaran, hire berurutan dari histori) |
| `backend/internal/reporting/mpp.go` (+ `mpp_test.go`) | Baru | `fillStats`, `daysBetween`, `resolveMPPFilter`, `BuildMPP`, handler `MPP`, `mppCSV` |
| `backend/internal/reporting/reporting.go` | Diubah | `exportReq.track/unit`, cabang `mpp` di `CreateExport` dan `Generate` |
| `backend/internal/app/router.go` | Diubah | `GET /reports/mpp` |
| `backend/internal/app/mpp_report_test.go` | Baru | 3 test integrasi |
| `contracts/openapi.yaml`, `frontend/src/lib/api-types.ts` | Diubah / generate | `GET /reports/mpp`, `POST /reports/exports`, schema `MPPReport`/`MPPRow`/`MPPTrackTotal` |
| `frontend/src/features/backoffice/reports.tsx` | Diubah | Bagian MPP, filter di URL, ekspor `mpp`, label ekspor |
| `tests/e2e/mpp.spec.ts` | Baru | 1 E2E |
| `docs/product/{modules,assumptions}.md`, `docs/handover/{user-guide,uat-template}.md`, `docs/architecture/erd.md`, `docs/MENJALANKAN-APLIKASI.md`, `docs/STATUS.md`, file ini | Diubah | Definisi angka, nilai yang menunggu HR, panduan, UAT 24, migrasi 0021, hasil uji, rekap paket, status indeks |

### Deviasi dari prompt Paket 5 (`Prompt-Paket-Ringan-BRD.md`)

1. Test 8 memakai HR OPS vs HR TI (keduanya `reports.read` berscope unit), karena recruiter tidak punya `reports.read` dan hanya akan mendapat 403. Recruiter tetap diuji 403 (test 10).
2. Time-to-fill memakai hire ke-headcount, bukan hire terakhir (G6). Untuk PTK yang terisi tepat (kasus prompt), hasilnya sama.
3. E2E tidak memeriksa angka diterima karena jalur hire lewat UI terlalu panjang. Angka diterima, gap 0, dan time-to-fill diuji di test integrasi dengan fixture DB.
4. Status indeks Pengerjaan 1 sampai 6 diperbarui (hanya kolom status) agar sesuai keadaan branch; isi bagian pengerjaan lain tidak diubah.

### Ditemukan dan diperbaiki selama pengerjaan

| Temuan | Perbaikan |
|---|---|
| Test integrasi melebihi batas laju login (20 per menit per IP, 10 tanpa Redis) karena 10 kandidat + helper `requisitionDisetujui` yang login ulang HM/HR | Fixture dibagi ke tiga test; klien HM/HR dipakai ulang (helper `ptkPada`) |
| Endpoint laporan lama (`/reports/recruitment`, `/reports/exports`) tidak ada di `openapi.yaml` | `GET /reports/mpp` dan `POST /reports/exports` ditambahkan; sisanya dicatat sebagai celah lama |
| Satu kasus unit test waktu (pergantian hari WIB) salah hitung di test, bukan di kode | Kasus diperbaiki dan ditambah kasus kebalikannya |

### Hasil verifikasi

| Pemeriksaan | Hasil |
|---|---|
| `check-all.ps1 -SkipE2E` | 10/10 lulus; `sqlc diff` manual exit 0 |
| Unit `TestFillStats`, `TestDaysBetweenOrgZone` | lulus |
| `TestMPPReportCountsAndFilters`, `TestMPPReportFillTimeTotalsAndExport`, `TestMPPReportScopeAndTimezone` (+ `TestReportsMatchFixtureAndExport`) | lulus |
| Playwright `mpp.spec.ts` + `admin.spec.ts` | 4 lulus |
| Playwright penuh tanpa `cv.spec.ts` | 43 lulus (desktop 40, mobile 3) |
| `test-upgrade.ps1 -FromRef main` | Skema 15 → 21, data utuh |

---

## Pengerjaan 8: Penutupan paket BRD ringan, semua paket selesai (2026-11-30, Claude)

### Status

**Kelima paket di `Prompt-Paket-Ringan-BRD.md` selesai dikerjakan, diuji, dan di-merge ke `release/all-paket-ready`** (Paket 1 sampai 5, migrasi `0016` sampai `0021`). Belum ada yang di-merge ke `main`; langkah berikutnya adalah pull request `release/all-paket-ready` → `main` setelah ditinjau. Tidak ada perubahan kode di pengerjaan ini.

| Paket | Isi | Merge di `release/all-paket-ready` | Ujung branch | Pengerjaan |
|---|---|---|---|---|
| 1 | Track, field PTK, kuota, template workflow; workflow sesuai track, terbit wajib PTK | `c0a1b18` | `fef8904` (`feat/paket-1-track-ptk`, tetap ada) | 1, 2 |
| 2 | Pendidikan minimum, kategori histori lamaran (+ perbaikan dokumen) | `a648a6f` | `a936ea8` | 3, 4 |
| 3 | Kebijakan perangkat ujian, layar penuh, PIN sesi | `d972a19` | `2f9a4f2` | 5 |
| 4 | Pengumuman bertarget, opt-in talent pool | `2dd5f7a` | `d9f61c4` | 6 |
| 5 | Laporan MPP Fulfillment per PTK | `1c22ac0` | `67e8fe7` | 7 |

Sisa pekerjaan yang sengaja ditunda dan kebutuhan BRD di luar paket ringan tetap tercatat di tabel "Sisa pekerjaan" Pengerjaan 7.

### Branch

Atas permintaan pemilik, branch `feat/paket-2-pendidikan-histori`, `feat/paket-3-perangkat-pin`, `feat/paket-4-pengumuman-talent-pool`, dan `feat/paket-5-laporan-mpp` dihapus dari GitHub dan laptop pemilik. `feat/paket-1-track-ptk` **tetap ada** (milik Deni). Sebelum dihapus, setiap ujung branch dipastikan terkandung di `release/all-paket-ready` (`git merge-base --is-ancestor`), sehingga tidak ada commit yang hilang. Bila sebuah branch paket perlu dibuat ulang: `git branch <nama> <ujung branch>` dari tabel di atas.

Branch yang tersisa: `main`, `feat/paket-1-track-ptk`, `release/all-paket-ready`. Paket berikutnya dibuat dari `release/all-paket-ready` (`feat/paket-N-...`) lalu di-merge kembali dengan `--no-ff`.

### Dokumen yang diubah

| File | Isi |
|---|---|
| `docs/daily-report-working.md` | Indeks: status pengerjaan 3 sampai 7 menyebut ujung commit dan penghapusan branch (kolom status saja); bagian ini |
| `docs/STATUS.md` | Baris "Paket BRD ringan 1 sampai 5" di tabel fase |
| `docs/handover/handover.md` | Baris paket BRD ringan di "Paket yang diserahkan" |

---

## Pengerjaan 9: Merge ke `main` dan lapisan demo manufaktur otomotif (2026-11-30, Claude)

### Status

`release/all-paket-ready` di-merge ke `main` secara fast-forward (tanpa konflik, `main` adalah leluhurnya), ujung `c7eddc8`. Push `main` ke GitHub belum dilakukan (menunggu pemilik). Migrasi `ats_dev` dinaikkan ke versi 21. Lapisan demo otomotif selesai dan diuji, belum di-commit. Tidak ada migrasi atau endpoint baru; migrasi berikutnya tetap `0022`.

### Yang dibuat dan diubah

| File | Jenis | Isi |
|---|---|---|
| `tests/demo/demo-otomotif.mjs` | Baru | Ganti identitas organisasi (bawaan PT Cakrawala Otomotif Indonesia, fiktif), tambah lokasi Pabrik Subang (`SBG`, lewat psql karena tidak ada API master lokasi), tiga PTK disetujui lalu lowongan terbit per track (Operator Produksi Perakitan 40, Staff Quality Control 3 min. D3, Management Trainee Manufaktur 5 min. S1/D4 IPK 3,00), lima kandidat demo melamar. Tidak berbuat apa-apa bila sudah pernah diterapkan |
| `ops/windows/demo-otomotif.ps1` | Baru | Menjalankan skrip di atas ke `ats_demo_dev` saat stack demo berjalan; `-OrgName`, `-Brand` |
| `docs/DEMO.md` | Diubah | Bagian "Nuansa manufaktur otomotif (opsional)" |

`seed.go`, `demo-data.mjs`, dan `demo.ps1` tidak diubah: test, E2E, dan screenshot proposal tetap memakai data Arunika.

### Hasil verifikasi

| Pemeriksaan | Hasil |
|---|---|
| `check-all.ps1 -SkipE2E` pada `main` hasil merge | 10/10 lulus (termasuk `sqlc diff`) |
| Playwright tanpa `cv.spec.ts` | 43 lulus (42 + `slice.spec.ts` unggah CV dijalankan terpisah); `cv.spec.ts` tidak dijalankan (alat CV belum terpasang) |
| `demo.ps1 start -Reset` lalu `demo-otomotif.ps1` | Sukses; `/api/v1/org` dan `/api/v1/jobs` menampilkan nama baru dan tiga lowongan Pabrik Subang; jalankan ulang tidak mengubah apa pun |

### Belum dikerjakan

- Push `main`, commit lapisan demo, dan nasib branch `release/all-paket-ready` (menurut Pengerjaan 8, paket berikutnya dibuat dari branch ini) menunggu keputusan pemilik.
- Email akun staf tetap `@arunika.example`; unit tetap Operasional Pabrik dan Teknologi Informasi.

---

## Pengerjaan 10: Paket 6 BRD, psikotes Kraepelin/Pauli digital (2026-11-30, Claude)

### Status

Selesai dan diuji di branch `feat/paket-6-kraepelin` (dari `main` lokal `c7eddc8`), commit `cbc5bbb`, di-push ke GitHub. Belum di-merge ke `main` atau `release/all-paket-ready`. Migrasi `0022`; migrasi berikutnya `0023`. Rincian modul di `docs/product/modules.md` bagian "Psikotes Kraepelin/Pauli digital".

### Keputusan (disetujui pemilik)

| # | Keputusan | Isi |
|---|---|---|
| H1 | Acuan waktu kolom | Timer kolom di perangkat (tahan putus koneksi); server memeriksa jejak waktu simpan dan memberi tanda untuk ditinjau manusia, bukan menolak jawaban |
| H2 | Penilaian | Metrik saja, keputusan manusia: `score`/`passed` NULL, `review_required = true`; tanpa norma |
| H3 | Isi paket | Paket Kraepelin hanya berisi satu soal Kraepelin (subtes terpisah) |
| H4 | Pelaksana | Dikerjakan langsung di sesi ini, bukan Haiku |

### Yang dibuat dan diubah

| File | Jenis | Isi |
|---|---|---|
| `backend/db/migrations/0022_kraepelin.up.sql` | Baru | `question_versions.config`, CHECK `kind` + `kraepelin`; `exam_results.review_required`, `exam_results.metrics` |
| `backend/db/queries/{exam,banks}.sql`, `backend/db/sqlc/*` | Diubah / generate | `InsertKraepelinVersion`; `config` di `ListAttemptItems` dan `ListBankLatestVersions`; `review_required`/`metrics` di `InsertResult`; `review_required` di `MonitorSchedule` |
| `backend/internal/exam/kraepelin.go` (+ `kraepelin_test.go`) | Baru | Konfigurasi dan batas, pembangkit deret HMAC dari seed attempt, kunci, `BuildKraepelin` (metrik + regresi), tanda `speed_implausible`/`column_revisited`/`duration_exceeded` |
| `backend/internal/exam/service.go` | Diubah | `Value.Digits`; start memecah soal menjadi satu butir per kolom; resume mengirim deret (tanpa kunci); validasi jawaban kolom; finalisasi menghitung metrik |
| `backend/internal/exam/bank.go`, `handler.go`, `staff.go` | Diubah | `POST /exam-banks/{id}/kraepelin`; aturan paket (satu soal, durasi minimal); `GET /exam-attempts/{id}/kraepelin` (tanpa identitas, `exams.manage`/`exams.grade`); payload rilis `reviewRequired` |
| `backend/internal/app/worker.go`, `router.go` | Diubah | Rilis hasil `reviewRequired` tidak menjalankan workflow, notifikasi tetap; dua route baru |
| `backend/internal/app/kraepelin_test.go` | Baru | 4 test integrasi |
| `contracts/openapi.yaml`, `frontend/src/lib/api-types.ts` | Diubah / generate | Dua endpoint, `kraepelin` di butir attempt, `digits` di `AnswerValue`, schema `KraepelinResult`/`KraepelinMetrics` |
| `frontend/src/features/exam/kraepelin.ts` (+ test), `KraepelinBoard.tsx` | Baru | Jam kolom, waktu mulai cadangan, input digit, latihan; ruang tes (instruksi, latihan 30 detik, kolom berwaktu, papan angka, keyboard) |
| `frontend/src/features/exam/ExamRoom.tsx`, `autosave.ts`, `draftStore.ts` | Diubah | Cabang Kraepelin; `sameValue` untuk `digits`; waktu mulai kolom di draft lokal |
| `frontend/src/features/backoffice/kraepelinChart.ts` (+ test), `kraepelinResult.tsx` | Baru | Geometri kurva kerja; halaman `/staf/kraepelin/:id` |
| `frontend/src/features/backoffice/banks.tsx`, `exams.tsx`, `routes.tsx` | Diubah | Formulir soal Kraepelin, "Paket baru...", durasi minimal; "Perlu ditinjau" dan tautan hasil di monitor; route |
| `tests/e2e/kraepelin.spec.ts` | Baru | 2 E2E |
| `docs/product/modules.md`, `docs/handover/user-guide.md`, `docs/architecture/erd.md`, file ini | Diubah | Modul, panduan kandidat/examiner/HR, migrasi 0022 |

### Ditemukan dan diperbaiki selama pengerjaan

| Temuan | Perbaikan |
|---|---|
| Workflow track (Operator/Staff/MT) tidak punya cabang "penilaian manual": hasil tanpa skor akan jatuh ke edge default "di bawah ambang -> ditolak" | Rilis hasil `reviewRequired` tidak menjalankan workflow sama sekali; diuji dengan kunci paket `tes-dasar` yang cocok dengan tahap ujian |
| `RequireAnyPerm` hanya menerima satu izin | Pemeriksaan `exams.manage` atau `exams.grade` dipindah ke handler (pola endpoint undangan) |
| Ekspektasi kemiringan di test integrasi salah hitung (-2,4) | Dihitung ulang manual: Sxy = -26, Sxx = 10, kemiringan -2,6, intercept 12,6 |
| Latihan menampilkan "31 detik" karena jam render tertinggal satu tick | Sisa waktu dijepit ke waktu kolom |

### Hasil verifikasi

| Pemeriksaan | Hasil |
|---|---|
| Unit Go `TestKraepelin*`, `TestCheckKraepelinPackage`, `TestReleasedFactsReviewOnly` | 12 lulus |
| `TestKraepelinBankAndPackageRules`, `TestKraepelinAttemptScoringAndReview`, `TestKraepelinReleaseDoesNotMoveApplication`, `TestKraepelinExpiryComputesMetrics` (DB riil) | 4 lulus |
| `check-all.ps1 -SkipE2E` | 10/10 lulus (termasuk `sqlc diff` dan seluruh `go test`) |
| Vitest | 52 lulus (16 baru) |
| Playwright `kraepelin.spec.ts` (ponsel 390 px: latihan, 5 kolom pindah otomatis, kirim otomatis; staf: hasil tanpa identitas, kurva, metrik) | 2 lulus |
| Playwright penuh tanpa `cv.spec.ts` | 45 lulus |
| `test-upgrade.ps1` (skema 21 ke 22 dengan data lama) | **Belum dijalankan** |

### Belum dikerjakan

- `test-upgrade.ps1` untuk migrasi 0022; baris Paket 6 di `docs/STATUS.md` dan `docs/handover/handover.md`.
- Merge `feat/paket-6-kraepelin` (dan push `main`, lihat Pengerjaan 9).
- Database `ats_dev` dan `ats_demo_dev` belum di migrasi 0022 (`migrate up`, atau `demo.ps1 start` untuk demo).
- Dari Kraepelin sendiri: norma/konversi skor, ekspor metrik ke CSV/laporan, koreksi angka tercatat terpisah, kolom latihan yang dapat diatur, dan generator deret per batch (saat ini per peserta).

---

## Pengerjaan 11: Pembagian kerja 1, pekerjaan 1-1, 1-2, dan 1-3a Ketelitian & Kecepatan (2026-11-30, Claude, Developer 1)

### Status

Selesai dan lulus gerbang di branch `feat/1-3a-ketelitian` (dari `main` `99ba892`); belum di-commit, menunggu persetujuan pemilik. Migrasi `0023`. Urutan pekerjaan 1-3 disetujui: Ketelitian (1-3a) -> Sikap Kerja/SJT (1-3b) -> CFIT/Gambar (1-3c); Logika memakai soal pilihan ganda yang sudah ada (tanpa kode baru).

### Keputusan (disetujui pemilik)

| # | Keputusan | Isi |
|---|---|---|
| J1 | Format Ketelitian | Pasangan sama/beda dibangkitkan otomatis dari seed per peserta |
| J2 | CFIT/Gambar | Mesin gambar (unggah gambar soal/opsi) + soal contoh orisinal; soal CFIT berlisensi disediakan klien (CFIT asli berhak cipta) |
| J3 | Sikap Kerja/SJT | Skor angka + skor per dimensi + indeks konsistensi; total ikut ambang paket |
| J4 | Urutan 1-3 | Ketelitian -> Sikap Kerja -> Gambar |

Keputusan teknis yang diambil sendiri (dicatat): skor Ketelitian = maks(benar - salah, 0) / pasangan x 100 dan ikut ambang paket; tanda tidak wajar membuat `review_required` (rilis tanpa workflow); timer total di perangkat seperti H1; tanpa draft tetapi sudah ada jawaban, waktu dihitung dari `started_at` server; endpoint hasil generik `/psikotes`; monitor memuat `testKind`.

### 1-1 dan 1-2

| Pekerjaan | Hasil |
|---|---|
| 1-1 | `test-upgrade.ps1 -FromRef c7eddc8`: skema 21 -> 22, data utuh. `docs/STATUS.md` (baris Paket 6, migrasi terakhir, hasil uji), `docs/handover/handover.md` (baris Paket 6) |
| 1-2 | `docs/proposal/Analisis-BRD-Kesiapan-Demo-dan-Harga.md` (milik pemilik, tidak di-commit): subtotal baris 1-8 = 850-1.430 (sebelumnya tertulis 950-1.530); baris cadangan risiko 15% (130-215), total 980-1.645 (tetap Rp 1,0-1,6 M); support pascagaransi 70-140 (15-20% baris 1, sebelumnya 120-200); asumsi orang-bulan diperjelas; "500 VU" bukan "500 perangkat"; catatan bahwa Paket 1-6 sudah dibangun |

### 1-3a: yang dibuat dan diubah

| File | Jenis | Isi |
|---|---|---|
| `backend/db/migrations/0023_ketelitian.up.sql` | Baru | CHECK `kind` + `ketelitian` |
| `backend/db/queries/exam.sql`, `backend/db/sqlc/*` | Diubah / generate | `InsertGeneratedVersion` |
| `backend/internal/exam/ketelitian.go` (+ test) | Baru | Konfigurasi, `byteStream`, generator pasangan (karakter mirip bentuk), `BuildKetelitian`, tanda |
| `backend/internal/exam/service.go` | Diubah | `Value.Marks`; start per halaman; DTO halaman tanpa kunci; validasi; finalisasi skor + `review_required`; validasi Kraepelin kini juga menolak `marks` |
| `backend/internal/exam/bank.go`, `handler.go` | Diubah | `POST /exam-banks/{id}/ketelitian`; `checkGeneratedPackage` (menggantikan `checkKraepelinPackage`); `GET /exam-attempts/{id}/psikotes`; `testKind` di monitor |
| `backend/internal/app/router.go`, `ketelitian_test.go` | Diubah / baru | Route; 3 test integrasi |
| `contracts/openapi.yaml`, `frontend/src/lib/api-types.ts` | Diubah / generate | `marks`, butir `ketelitian`, dua endpoint, `PsikotesResult`, `KetelitianMetrics` |
| `frontend/src/features/exam/ketelitian.ts` (+ test), `KetelitianBoard.tsx` | Baru | Timer, tanda, pintasan, latihan; ruang tes |
| `frontend/src/features/exam/ExamRoom.tsx`, `autosave.ts`, `draftStore.ts` | Diubah | Cabang tes terbangkit umum; `sameValue` untuk `marks` |
| `frontend/src/features/backoffice/psikotesResult.tsx` (dari `kraepelinResult.tsx`), `banks.tsx`, `exams.tsx`, `routes.tsx` | Diubah | Halaman hasil generik (`/staf/hasil-tes/:id`, `/staf/kraepelin/:id` tetap), formulir Ketelitian, tautan "Hasil <jenis>" di monitor |
| `tests/e2e/ketelitian.spec.ts` | Baru | 1 E2E ponsel 390 px |
| `docs/product/modules.md`, `docs/handover/user-guide.md`, `docs/architecture/erd.md`, `docs/STATUS.md`, `docs/handover/handover.md`, file ini | Diubah | |

### Hasil verifikasi

| Pemeriksaan | Hasil |
|---|---|
| Unit Go `TestKetelitian*`, `TestValidKetelitianMarks`, `TestBuildKetelitianScoreAndFlags`, `TestCheckGeneratedPackageKetelitian`, `TestValueEmptyMarks` (+ test Kraepelin tetap lulus) | lulus |
| `TestKetelitianBankAndPackageRules`, `TestKetelitianAttemptScoringAndWorkflow` (skor 96, lulus, rilis memindahkan ke interview, `testKind`), `TestKetelitianFlagsRequireReview` (durasi -> tinjauan, rilis tidak memindahkan; endpoint generik untuk Kraepelin) | 3 lulus |
| `check-all.ps1 -SkipE2E` | 10/10 lulus |
| Vitest | 59 lulus (7 baru) |
| Playwright penuh tanpa `cv.spec.ts` | 46 lulus (1 baru) |
| `test-upgrade.ps1 -FromRef main` | Skema 22 -> 23, data utuh |

### Belum dikerjakan

- 1-3b Sikap Kerja/SJT, 1-3c CFIT/Gambar, lalu 1-4 sampai 1-7 (`docs/PEMBAGIAN-KERJA-1.md`).
- Commit/merge `feat/1-3a-ketelitian` menunggu persetujuan.

---

## Pengerjaan 12: Pembagian kerja 1, pekerjaan 1-3b Sikap Kerja/SJT dan 1-3c gambar soal (2026-12-01, Claude, Developer 1)

### Status

Selesai dan lulus gerbang di `feat/1-3-psikotes` (nama baru dari `feat/1-3a-ketelitian`; 1-3a, 1-3b, 1-3c menyentuh file yang sama dan belum di-commit, sehingga dikerjakan di satu working tree). Pemilik meminta commit/merge ditunda. Migrasi `0024_sikap`, `0025_exam_images`. Dengan ini pekerjaan 1-3 selesai (Logika memakai soal pilihan yang ada).

### Keputusan teknis (diambil sendiri, dicatat)

| # | Keputusan |
|---|---|
| T1 | Sikap lewat impor CSV (`sikap`/`sjt`/`likert`), kolom kunci = poin per opsi, kolom 7-8 = dimensi dan kode pasangan; butir terbalik cukup ditulis poinnya terbalik |
| T2 | Skor butir sikap = poin terpilih / poin maks x bobot, masuk skor paket biasa (boleh dicampur dengan soal lain); opsi sikap tidak diacak |
| T3 | Konsistensi = 100 - rata-rata selisih persen antarbutir sepasang (hanya pasangan lengkap); tanda `inconsistent` (< 60, minimal 2 pasangan) dan `uniform_pattern` (>= 90% dari minimal 10 jawaban) -> `review_required` |
| T4 | `InsertQuestionVersion` kini menerima `config` (bawaan `{}` lewat `coalesce`), pemanggil lama tidak berubah |
| T5 | Gambar disimpan ulang sebagai PNG (dekode PNG/JPEG/WebP; SVG/GIF ditolak), maks 2 MB dan 2000 px, immutable tanpa hapus; dirujuk token `[gambar:<id>]` yang divalidasi per bank |
| T6 | Peserta hanya mengambil gambar yang dirujuk butir percobaannya sendiri (lainnya 404); staf lewat endpoint pratinjau terpisah |
| T7 | Modul murni frontend dinamai `imageTokens.ts` (bukan `richText.ts`) karena bentrok huruf besar-kecil dengan `RichText.tsx` di Windows |

### Yang dibuat dan diubah

| File | Isi |
|---|---|
| `backend/db/migrations/0024_sikap.up.sql`, `0025_exam_images.up.sql` | CHECK `kind` + `sikap`; tabel `exam_images` immutable |
| `backend/db/queries/exam.sql`, `exam_images.sql`, `backend/db/sqlc/*` | `InsertQuestionVersion` dengan `config`; query gambar |
| `backend/internal/exam/sikap.go`, `images.go` (+ test) | Validasi/metrik sikap; unggah, encode ulang, daftar, layanan gambar, rujukan token |
| `backend/internal/exam/bank.go`, `service.go`, `handler.go` | Format impor sikap, `optionPayload` dengan config, validasi rujukan gambar di pratinjau/impor/versi baru; skor dan metrik sikap, opsi sikap tidak diacak; `/psikotes` dan `testKind` mengenali sikap; `ObjectDir` di handler |
| `backend/internal/app/router.go`, `sikap_test.go`, `exam_images_test.go` | Empat route baru; test integrasi |
| `contracts/openapi.yaml`, `frontend/src/lib/api-types.ts` | `sikap`, `SikapMetrics`, endpoint dan schema gambar |
| `frontend/src/features/exam/imageTokens.ts` (+ test), `RichText.tsx`, `ExamRoom.tsx` | Token gambar di pertanyaan/opsi; sikap sebagai pilihan tunggal dengan petunjuk "Tidak ada jawaban benar atau salah" |
| `frontend/src/features/backoffice/banks.tsx`, `exams.tsx`, `psikotesResult.tsx` | Template CSV sikap, kolom poin/dimensi, bagian *Gambar soal*; gambar di penilaian esai; "Hasil Sikap Kerja" dengan profil dimensi |
| `tests/e2e/sikap.spec.ts`, `gambar.spec.ts` | E2E ponsel 390 px |
| `docs/contoh-soal-gambar/*` | 15 gambar soal pola orisinal + README dengan kunci dan template CSV |
| `docs/product/modules.md`, `docs/handover/user-guide.md`, `docs/architecture/erd.md`, file ini | |

### Ditemukan dan diperbaiki selama pengerjaan

| Temuan | Perbaikan |
|---|---|
| Ekspektasi konsistensi di unit test salah (poin minimal Likert 1/5 = 20%, bukan 0) | Test dihitung ulang: selisih 80, konsistensi 20 |
| `sed` mengubah `\n` di template CSV frontend menjadi baris baru di dalam string | Template ditulis ulang sebagai array `join("\n")` |
| E2E sikap gagal sekali saat seluruh suite berjalan (ruang ujian dimuat > 5 detik, memori laptop rendah) | Batas tunggu soal pertama 15 detik; lulus di gerbang ulang |

### Hasil verifikasi

| Pemeriksaan | Hasil |
|---|---|
| Unit Go sikap (`TestValidateSikap`, `TestParseImportSikap`, `TestBuildSikap*`, `TestSikapOfMapsOpaqueOption`) dan gambar (`TestImageRefs`, `TestReencodePNG`, `TestSafeImageName`) | lulus |
| `TestSikapImportScoringAndProfile` (opsi tidak diacak, poin tidak bocor, dua pilihan 422, skor 82, Disiplin 80/K3 75, konsistensi 100, `testKind`, ujian biasa 404), `TestSikapUniformPatternRequiresReview`, `TestExamImagesUploadReferencesAndAccess` (encode ulang, SVG 422, 3 MB 413, recruiter 403, rujukan asing ditolak, akses peserta 200/404) | 3 lulus |
| `check-all.ps1 -SkipE2E` | 10/10 lulus |
| Vitest | 64 lulus |
| Playwright penuh tanpa `cv.spec.ts` | 48 lulus |
| `test-upgrade.ps1 -FromRef main` | Skema 22 -> 25, data utuh |

### Belum dikerjakan

- 1-4 Assessment Battery (keputusan sudah disetujui: subtes dijadwalkan terpisah lalu digabung; skor berbobot + cut-off per subtes; Kraepelin dinilai kategori oleh HR setelah ditinjau; generator = sampel acak per peserta dari kelompok soal), lalu 1-5, 1-6, 1-7.
- Commit/merge `feat/1-3-psikotes` menunggu persetujuan pemilik.

---

## Pengerjaan 13: Pembagian kerja 1, pekerjaan 1-4 Assessment Battery dan 1-5 interpretasi AI (2026-12-02, Claude, Developer 1)

### Status

Selesai dan lulus gerbang di `feat/1-assessment` (nama akhir untuk seluruh pekerjaan 1-x; sebelumnya `feat/1-3-psikotes`). Rincian lengkap dan keputusan pemilik: `docs/tasks/pekerjaan-1-assessment.md`.

### Keputusan teknis

| # | Keputusan |
|---|---|
| T1 | 1-4: subtes dijadwalkan terpisah lalu digabung; lulus = skor berbobot >= ambang DAN tiap subtes >= cut-off; hasil battery immutable (`battery_results`); event `exam.battery_completed` menjalankan workflow dengan kunci battery |
| T2 | 1-4: Kraepelin dan hasil bertanda dinilai kategori oleh HR (Kurang 40, Cukup 60, Baik 80, Baik Sekali 100); generator soal = sampel acak per peserta dari kelompok soal (`draw_rules`) |
| T3 | 1-5: LLM lokal Ollama saja (alamat non-lokal ditolak, pengalihan tidak diikuti); bawaan mati; saklar `ai.enabled.psikotes.<TRACK>`; izin `ai.interpretation` (HR Admin) dengan scope lamaran |
| T4 | 1-5: model dipanggil worker lewat outbox (bukan request HTTP); narasi immutable (pending ke done/failed sekali) dengan catatan peninjau append-only; narasi tidak pernah mengubah skor, lulus, atau tahap; input ke model tanpa identitas |

### Yang dibuat dan diubah

| File | Isi |
|---|---|
| `backend/db/migrations/0026_battery.up.sql`, `0027_ai_interpretation.up.sql` | Battery, versi, hasil, nilai tinjauan, `draw_rules`; tabel interpretasi AI dan catatan peninjau, izin `ai.interpretation` |
| `backend/internal/exam/battery.go`, `draw.go`, `ai.go`, `backend/internal/ai/{ollama,prompt}.go` | Penilaian battery, generator, endpoint dan worker AI, klien Ollama dan penyusun prompt |
| `backend/internal/app/worker.go`, `router.go`, `backend/cmd/worker/main.go`, `backend/internal/settings/handler.go`, `backend/internal/platform/config.go` | Cabang topik battery dan AI, route, `AI_OLLAMA_URL/MODEL`, `AI_TIMEOUT`, saklar AI di Specs |
| `frontend/src/features/backoffice/battery.tsx`, `psikotesResult.tsx`, `admin.tsx` | Layar battery, nilai tinjauan, bagian Interpretasi AI, saklar boolean per kunci |
| `tests/e2e/battery.spec.ts`, `ai.spec.ts`, `backend/internal/app/battery_test.go`, `ai_test.go`, `backend/internal/ai/ai_test.go` | Test integrasi dan E2E (Ollama palsu) |

### Ditemukan dan diperbaiki

| Temuan | Perbaikan |
|---|---|
| Cabang topik `exam.ai_requested` tidak terpasang di `WorkerHandler`; E2E menangkapnya (test integrasi lolos karena membungkus handler sendiri) | Cabang dipasang; test integrasi memakai `WorkerHandler` asli |
| Gerbang 1-4 percobaan pertama gagal (`gofmt`, tipe TS di E2E battery) | Diperbaiki, percobaan kedua lulus |

### Hasil verifikasi

| Pemeriksaan | Hasil |
|---|---|
| Gerbang 1-4: `check-all.ps1 -SkipE2E`, Playwright penuh (49), `test-upgrade.ps1` 22 ke 26 | lulus |
| Gerbang 1-5: check-all 10/10, Playwright 50 (49 + satu test CV yang tersaring, dijalankan terpisah), upgrade 22 ke 27 | lulus |
| Uji dengan Ollama asli | Belum (pengaktifan ditunda pemilik; langkahnya di `docs/handover/admin-manual.md`) |

---

## Pengerjaan 14: Pembagian kerja 1, pekerjaan 1-6 kartu peserta dan absensi, 1-7 laporan hasil tes (2026-12-02, Claude, Developer 1)

### Status

Selesai dan lulus gerbang di `feat/1-assessment`. Dependency baru disetujui pemilik: `qrcode-generator` 1.4.4 (frontend, QR digambar di perangkat).

### Keputusan teknis

| # | Keputusan |
|---|---|
| T1 | 1-6: kode kartu = HMAC berkunci server atas id peserta (12 karakter base32), diturunkan ulang saat dicek, tidak disimpan; hanya bukti kehadiran, bukan pengganti PIN sesi |
| T2 | 1-6: `exam_attendance` append-only, unik per peserta; check-in manual wajib alasan; check-in ulang tidak menggandakan; opsi jadwal `attendanceRequired` menolak mulai (409 `attendance_required`) |
| T3 | 1-6: izin `exams.proctor` tingkat organisasi (sama dengan PIN sesi); dibatasi 120 percobaan per pengawas per 10 menit. Dicatat sebagai keputusan pemilik pada UAT (lihat Pengerjaan 15) |
| T4 | 1-7: rekap per jadwal (batch) dan track, pareto paket tidak lulus dan alasan battery tidak lulus, ekspor `tests` dan `psikotes` lewat mekanisme ekspor yang ada; peserta hanya berkode `P-XXXXXXXX`; migrasi `0029` memperluas CHECK jenis ekspor |

### Yang dibuat dan diubah

| File | Isi |
|---|---|
| `backend/db/migrations/0028_attendance.up.sql`, `0029_ekspor_hasil_tes.up.sql` | Absensi dan opsi jadwal; jenis ekspor baru |
| `backend/internal/exam/attendance.go`, `backend/internal/reporting/tests.go`, `reporting.go`, `backend/db/queries/attendance.sql`, `reporting.sql` | Kartu, check-in, rekap, pareto, CSV |
| `frontend/src/features/candidate/ExamCard.tsx`, `routes.tsx`, `backoffice/exams.tsx`, `testsReport.tsx`, `reports.tsx` | Kartu QR kandidat, panel Kehadiran pengawas, bagian Hasil tes di laporan |
| `contracts/openapi.yaml`, `frontend/src/lib/api-types.ts`, `docs/product/modules.md`, `docs/handover/user-guide.md`, `docs/architecture/erd.md` | Kontrak dan dokumen |
| `tests/e2e/attendance.spec.ts`, `tests-report.spec.ts`, `backend/internal/app/attendance_test.go`, `tests_report_test.go`, `backend/internal/reporting/tests_test.go` | Test |

### Ditemukan dan diperbaiki

| Temuan | Perbaikan |
|---|---|
| Konsistensi Sikap `null` terekspor sebagai `0,00` di CSV metrik | Sel kosong; dijaga `TestPsikotesMetrics` |
| Penggantian teks otomatis meleset karena indentasi (cabang AI) dan filter gerbang `cv` membuang satu test CV | Diperbaiki; filter dipersempit pada gerbang berikutnya |

### Hasil verifikasi

| Pemeriksaan | Hasil |
|---|---|
| Gerbang 1-6: check-all 10/10, Playwright 51, upgrade 22 ke 28 | lulus |
| Gerbang 1-7: check-all 10/10, Playwright 52, upgrade 22 ke 29 | lulus |

---

## Pengerjaan 15: UAT jalur Assessment dan merge ke `main` (2026-12-02, Claude, Developer 1)

### Status

UAT otomatis selesai: 59 kasus (36 murni negatif, 16 positif, 7 campuran) di `backend/internal/app/uat_*_test.go`, semuanya lulus, ditambah 9 test bukti pendukung. Dokumen: `docs/handover/uat-assessment.md`. Suite Go penuh dengan DB riil lulus.

### Keputusan pemilik pada penutupan

- Scope absensi dan monitor jadwal tetap tingkat organisasi (rekomendasi diterima: jadwal ujian milik organisasi, konsisten dengan PIN sesi).
- Commit dan merge `feat/1-assessment` ke `main` disetujui pemilik; file milik pemilik (`docs/proposal/*`, `ops/windows/demo.ps1`, PDF BRD) tidak ikut.

### Belum dikerjakan

- 10 kasus UAT manual (UAT-M01 sampai M10) belum dijalankan: pemindai QR nyata, Ollama asli, ponsel nyata, Excel, beban, pembaca layar, migrasi pada salinan DB produksi.
- Migrasi 0023 sampai 0029 kini milik jalur Assessment. Cabang Developer 2 (`feat/2-*`) memakai 0023 sampai 0028 dan harus memberi nomor ulang saat merge; migrasi berikutnya di `main` adalah `0030`.

---

## Pengerjaan 16: Formulir lowongan, PTK wajib dipilih, dan perbaikan dialog Undang peserta (2026-12-02, Claude, Developer 1)

### Status

Selesai dan diuji di `fix/lowongan-ptk-wajib-form` (dari `main` `54b133a`); belum di-commit menunggu persetujuan pemilik.

### Latar

Lowongan boleh dibuat sebagai draf tanpa PTK tetapi baru dapat terbit bila tertaut PTK yang disetujui (`409 requisition_required`). Satu-satunya edit lowongan hanya mengubah kuota, sehingga draf tanpa PTK tidak dapat ditautkan dan tidak dapat terbit (jalan buntu). Pemilik meminta PTK menjadi wajib.

### Keputusan pemilik

Wajib di formulir saja. API tetap menerima draf tanpa PTK (data lama dan test). Penegakan di API ditunda sampai cabang PTK Developer 2 (`feat/2-4-ptk-lanjutan`, juga mengubah `jobs.go` dan `jobs.tsx`) di-merge, agar tidak dikerjakan dua kali dan tidak menambah konflik. Draf lama tanpa PTK tetap buntu; tidak ada jalur menautkan PTK ke draf yang sudah ada.

### Yang diubah

| File | Isi |
|---|---|
| `frontend/src/features/backoffice/jobs.tsx` | Opsi "Tanpa permintaan" dihapus; PTK berlabel wajib; tombol Simpan draft nonaktif tanpa PTK; track otomatis dari PTK (terkunci, berlabel "(otomatis)"); peringatan dengan tautan ke Permintaan tenaga kerja bila unit belum punya PTK disetujui |
| `tests/e2e/track.spec.ts` | Alur reset form memakai PTK disetujui lewat API; ganti unit: track tetap terkunci dan simpan nonaktif |
| `docs/handover/uat-template.md` | Langkah UAT lowongan disesuaikan |

### Hasil verifikasi

| Pemeriksaan | Hasil |
|---|---|
| typecheck, lint, Vitest (66) | lulus |
| Playwright `track.spec.ts` | 6 lulus |
| Tangkapan layar formulir (unit tanpa PTK disetujui) | peringatan dan tautan tampil benar |
| Suite Go dan Playwright penuh | Tidak dijalankan ulang (hanya frontend dan satu spec yang berubah) |

### Perbaikan kedua: dialog Undang peserta tidak memuat pelamar workflow track

Ditemukan pemilik saat menguji di PC lain: pelamar yang sudah dipindah ke "Tes Kompetensi" tidak muncul di dialog Undang peserta. Penyebab: dialog memuat `/applications?stage=ujian` (kunci tahap workflow standar), sedangkan workflow track (`seed_track.go`) memakai kunci `tes_kompetensi` (tipe assessment); server undangan sendiri sudah memeriksa tipe tahap assessment. Perbaikan: parameter baru `stageType` pada `GET /applications` (nilai di luar `workflow.StageTypes` 422; query memakai `workflow_stages.type`) dan dialog memakai `stageType=assessment`.

| File | Isi |
|---|---|
| `backend/db/queries/recruitment.sql`, `backend/internal/recruitment/applications.go`, `contracts/openapi.yaml`, `frontend/src/lib/api-types.ts` | Filter `stageType` |
| `frontend/src/features/backoffice/exams.tsx` | Dialog memakai `stageType=assessment` |
| `backend/internal/app/invite_stage_test.go` | `TestInviteListsAssessmentStageOfTrackWorkflow`: screening tidak muncul, Tes Kompetensi muncul, kunci `ujian` tidak mencakupnya, tipe lain tersaring, tipe tidak dikenal 422, undangan berhasil |
| `tests/e2e/undang-peserta.spec.ts` | Lewat antarmuka: pelamar tahap Tes Kompetensi muncul di dialog dan dapat diundang |

### Belum dikerjakan

- Penegakan di API (422 bila `requisitionId` kosong) dan penulisan ulang sekitar 20 pemanggilan test backend serta alur E2E yang membuat lowongan tanpa PTK.
- Jalur menautkan PTK ke draf lama yang sudah ada.

---

## Pengerjaan 17: Kunci di daftar bank soal tampil dengan teks opsi (2026-12-03, Claude, Developer 1)

### Status

Selesai dan diuji di `fix/kunci-bank-teks-opsi` (dari `main` `e4f60f3`); belum di-commit menunggu persetujuan pemilik.

### Latar

Pemilik menguji paket "Senior Developer" dengan mengikuti kunci yang tampil di daftar bank soal, tetapi skor di bawah ambang 75 (Tamu Satu 20, Tamu Dua 46,67). Penyebab (ditemukan sesi lain, diverifikasi di kode): paket yang diterbitkan lewat UI selalu `shuffleOptions: true`; ruang ujian memberi huruf A-J menurut urutan tampil yang diacak (`ExamRoom.tsx`), sedangkan kolom Kunci di bank menampilkan huruf menurut urutan asli CSV. Memilih huruf sesuai kunci memilih opsi yang salah. Penilaian sendiri benar (jawaban disimpan sebagai id opsi dan dipetakan per percobaan). Dugaan awal sesi ini (bobot esai, kunci jamak, pindah tab) meleset karena tidak menanyakan cara pemilik "mengikuti kunci". Pindah tab/salin tidak memengaruhi skor (hanya catatan perilaku).

### Yang diubah

| File | Isi |
|---|---|
| `frontend/src/features/backoffice/banks.tsx` | Kolom Kunci menampilkan huruf + teks opsi (token gambar disingkat `[gambar]`); catatan di atas tabel bahwa huruf mengikuti urutan bank dan peserta melihat opsi diacak |
| `tests/e2e/kunci-bank.spec.ts` | Kunci tunggal dan jamak tampil dengan teks opsi |

### Hasil verifikasi

| Pemeriksaan | Hasil |
|---|---|
| typecheck, lint | lulus |
| Playwright `kunci-bank`, `gambar`, `sikap` | 3 lulus |
| Tangkapan layar daftar bank | Kunci "B. Hooks / D. Komposisi" dan "B. useRef" tampil benar |

### Belum dikerjakan (diusulkan, belum dipilih pemilik)

- Pilihan "Acak opsi" pada formulir terbit paket (bawaan tetap acak).
- Pratinjau dan impor CSV menolak token `[gambar:...]` yang bukan UUID (mis. `GANTI-TOKEN-JAVA` lolos diam-diam dan tampil sebagai teks mentah).
- Rincian skor per butir di halaman hasil.
- Paket `senior-developer` perlu diterbitkan ulang setelah token gambar diganti; hasil Tamu Satu/Dua adalah uji.

---

## Pengerjaan 18: Pekerjaan 2-3, SLA approval, eskalasi, delegasi (2026-12-01, Claude untuk Developer 2)

### Status

Selesai dan diuji di branch `feat/2-3-sla-eskalasi` (dari `main` = `99ba892`), migrasi `0030_sla_delegasi`; migrasi berikutnya `0031`. Sumber: `docs/PEMBAGIAN-KERJA-2.md` pekerjaan 2-3; BRD 4.4, K-03, UAT-05/06. Rencana (keputusan S1 sampai S11 dan empat keputusan bisnis di bawah) disetujui pemilik. Di-commit dan di-push ke `feat/2-3-sla-eskalasi` atas persetujuan pemilik (2026-12-01); belum di-merge ke `main`.

### Keputusan bisnis (disetujui pemilik)

| # | Keputusan | Isi |
|---|---|---|
| B1 | Cakupan | UAT-13 (deteksi histori 500 NIK), UAT-19 (keberatan), UAT-20 (no-show) dipindah ke pekerjaan 2-2 karena isinya antrean Need Review dan histori. 2-3 menyediakan mesin SLA yang nanti dipakai antrean itu (Kuning 48 jam, Merah 72 jam) |
| B2 | Hak baca delegasi | Penerima delegasi ikut mendapat `applications.read`/`requisitions.read` pemberi selama periode (perlu untuk memutus), tanpa `identity.reveal` |
| B3 | Eskalasi | Penerima eskalasi mendapat email dan tab *Tereskalasi*, tidak otomatis berhak memutus; aturan peran dan kuorum workflow tetap. Jalan keluarnya membuat delegasi atas nama penyetuju yang berhalangan |
| B4 | Satuan SLA | Jam kalender (2x24 jam = 48 jam), bukan hari kerja; kalender libur belum ada |

### Keputusan desain

| # | Keputusan | Isi |
|---|---|---|
| S1 | Delegasi = grant sementara | `auth.Sessions.loadGrants` menambah grant pemberi dari `ListDelegatedGrants` dengan tanda `OnBehalfOf`; `Can`/`Scope`/`RolesFor` bekerja tanpa jalur otorisasi kedua. Dibaca ulang tiap request, jadi cabut/berakhir langsung berlaku. `Roles()` hanya peran sendiri (MFA dan tampilan profil tidak berubah), `Permissions()` termasuk delegasi (menu) |
| S2 | Batas delegasi | Hanya penugasan milik pemberi sendiri (tanpa berantai), pemberi aktif, pemberi wajib memegang kewenangan sesuai lingkup saat delegasi dibuat (`HasOwnApprovalGrant`), lingkup `all`/`application`/`requisition`, unit opsional (grant organisasi dipersempit ke unit itu), maks 90 hari (CHECK DB + validasi), mulai paling cepat 1 jam ke belakang |
| S3 | Atas nama | `approvalCapacities` + `pickCapacity`: diri sendiri dulu, lalu tiap pemberi yang perannya cocok; >1 delegasi tanpa pilihan = 422 `onBehalfOf`; delegasi yang tidak dimiliki = 403. Kuorum per orang yang diwakili (indeks unik `approvals_principal_unique_idx`); setuju-sendiri berlaku untuk pelaku dan yang diwakili; pemohon PTK tidak dapat diwakili |
| S4 | SLA per tahap | `approval.slaHours` (1 sampai 720) di definisi workflow, ikut versi yang dipin lamaran; bawaan `approval.sla_hours.default` (48); PTK `approval.sla_hours.requisition` (48) |
| S5 | Awal SLA | Lamaran: baris `transition_history` terakhir ke tahap itu (sama dengan `LastStageEntrySeq` engine). PTK: kolom baru `submitted_at`; PTK lama yang sudah diajukan tidak diisi ulang agar upgrade tidak memicu email massal |
| S6 | Deteksi | `app.RunApprovalSLA` tiap menit memanggil `recruitment.SweepApprovalSLA(asOf)`: query stateless jatuh tempo (tanpa timer yang dirawat di tiap transisi), lalu per subjek di transaksi sendiri: lock yang sama dengan engine, periksa ulang entri tahap, `approval_sla_breaches` (unik, append-only), audit `approval.sla_breached` (aktor sistem), outbox per penerima. `asOf` disuntikkan agar test tidak mengubah tabel append-only |
| S7 | Tanpa efek ke kandidat | Sweep tidak pernah memanggil `workflow.Execute` dan tidak mengubah status PTK (diuji) |
| S8 | Penerima | Pengingat: penyetuju yang belum memutus (peran tahap, scope unit/lowongan) + penerima delegasi aktifnya; PTK tanpa pemohon. Eskalasi: pemegang `approvals.escalation` di scope (seed: HR Admin unit, Super Admin). Template `approval_sla_reminder`/`approval_sla_escalated` (dapat diubah di editor), placeholder baru `judul`, isi tanpa nama/NIK kandidat, tautan `/staf/persetujuan`, satu event outbox per penerima (dedup pengiriman tetap per event + alamat) |
| S9 | Antrean | `GET /approvals/queue` (items yang dapat saya putuskan, escalated untuk pemegang izin eskalasi), urut batas waktu; halaman `/staf/persetujuan`, PTK diputus langsung dari antrean |
| S10 | Kelola delegasi | `GET|POST /approvals/delegations`, `POST /approvals/delegations/{id}/revoke` (pemberi, penerima, pembuat, atau pengelola; wajib alasan), `GET /approvals/delegate-candidates`; halaman `/staf/delegasi`. Atas nama orang lain butuh `approvals.delegate_manage` (organisasi, atau unit bila delegasi ber-unit) dan tidak boleh ke diri sendiri |
| S11 | Builder dan pengaturan | Isian *SLA keputusan (jam)* pada tahap persetujuan; dua kunci pengaturan baru di `settings.Specs` |

### Yang dibuat dan diubah

| File | Jenis | Isi |
|---|---|---|
| `backend/db/migrations/0030_sla_delegasi.up.sql` | Baru | `approvals.on_behalf_of_user_id` + indeks unik orang yang diwakili; `requisitions.submitted_at`, `decided_on_behalf_of`; `approval_delegations`; `approval_sla_breaches` (append-only); izin `approvals.escalation`, `approvals.delegate_manage` untuk HR Admin |
| `backend/db/queries/approvals.sql` | Baru | Grant delegasi, CRUD delegasi, `HasOwnApprovalGrant`, `DueApplicationApprovals`, `DueRequisitions`, `InsertSLABreach`, `ListUsersWithPermission`, `ListActiveDelegates`, bahan antrean |
| `backend/db/queries/workflow.sql`, `requisitions.sql`, `backend/db/sqlc/*` | Diubah / generate | `InsertApproval` + `on_behalf`, `ListApprovals` + nama yang diwakili; `SetRequisitionStatus` mengisi `submitted_at` dan `decided_on_behalf_of` |
| `backend/internal/auth/authz.go`, `session.go` | Diubah | Izin baru; `Grant.OnBehalfOf`; `RolesForAs`, `CanAs`, `Delegators`; `Roles()` tanpa delegasi; pemuatan grant delegasi |
| `backend/internal/workflow/definition.go`, `engine.go` | Diubah | `ApprovalPolicy.SLAHours` + validasi; `Actor.OnBehalfOf`, setuju-sendiri untuk yang diwakili, `ruleRef.onBehalfOf` |
| `backend/internal/recruitment/approvals.go` (+ `approvals_test.go`) | Baru | Kapasitas, delegasi, antrean, sweep SLA, penerima pengingat/eskalasi |
| `backend/internal/recruitment/applications.go`, `requisitions.go` | Diubah | Approve memilih kapasitas; `approvalCapacities` di detail; audit `onBehalfOf`; PTK atas nama |
| `backend/internal/notify/handlers.go`, `templates.go` | Diubah | Topik dan payload email staf, dua template, placeholder `judul` |
| `backend/internal/settings/handler.go`, `internal/app/{router,worker,seed}.go`, `cmd/worker/main.go` | Diubah | Dua pengaturan SLA; lima route; `RunApprovalSLA`; izin seed HR Admin |
| `backend/internal/app/approval_sla_test.go` | Baru | 4 test integrasi |
| `contracts/openapi.yaml`, `frontend/src/lib/api-types.ts` | Diubah / generate | Empat endpoint baru, `onBehalfOf` di dua endpoint keputusan, `approvalCapacities`, `slaHours`, schema antrean dan delegasi |
| `frontend/src/features/backoffice/approvals.tsx` | Baru | Halaman Persetujuan (status SLA berteks, tab Tereskalasi, keputusan PTK) dan Delegasi (buat, cabut, tampilkan semua untuk pengelola) |
| `frontend/src/features/backoffice/applications.tsx`, `workflows.tsx`, `routes.tsx` | Diubah | *Memutus sebagai*; riwayat "atas nama"; isian SLA (field approval lain dipertahankan lewat `approvalOf`); dua menu (izin salah satu dari daftar) |
| `tests/e2e/approval.spec.ts` | Baru | 4 E2E |
| `tests/e2e/slice.spec.ts` | Diubah | Menu HM kini memuat Persetujuan dan Delegasi |
| `docs/product/{modules,authorization,assumptions}.md`, `docs/architecture/erd.md`, `docs/handover/{user-guide,uat-template}.md`, `docs/PEMBAGIAN-KERJA-2.md`, `docs/STATUS.md`, file ini | Diubah | Modul, matriks izin dan aturan, asumsi SLA/eskalasi/delegasi, migrasi 0030, panduan HR/HM, UAT 25 dan 26, UAT-13/19/20 dipindah ke 2-2 |

### Ditemukan dan diperbaiki selama pengerjaan

| Temuan | Perbaikan |
|---|---|
| Nama query `GetStaffUser` sudah ada di `interviews.sql` | Memakai query yang ada (memuat `org_id` dan `status`) |
| Unit grant delegasi hasil `CASE ... ::uuid` dibuat sqlc tidak nullable | Kolom `a.unit_id` dan `d.unit_id` dikembalikan terpisah, penyempitan dilakukan di Go |
| `RequireAnyPerm` hanya menerima satu izin | Pemeriksaan izin daftar kandidat delegasi di handler |
| Editor workflow membuat ulang objek approval tiap isian berubah, sehingga `slaHours` akan hilang saat peran/kuorum diubah | Helper `approvalOf` mempertahankan field lain |
| Pengelola delegasi berlingkup organisasi saja membuat izin seed HR Admin unit tidak berguna | Pengelola unit diizinkan untuk delegasi ber-unit itu |

### Hasil verifikasi

| Pemeriksaan | Hasil |
|---|---|
| Unit Go `TestValidateDelegation`, `TestApprovalCapacitiesAndPick`, `TestDelegationStatus` | lulus |
| Integrasi DB riil `TestDelegationOnBehalfApproval`, `TestDelegationGuards`, `TestApplicationSLASweep`, `TestRequisitionDelegationAndSLA` | 4 lulus |
| `check-all.ps1 -SkipE2E` (ats_test) | 10/10 lulus; `sqlc diff` dilewati skrip (tidak di PATH) dan dijalankan manual dengan `tools/sqlc/sqlc.exe diff`: exit 0 |
| Vitest | 52 lulus |
| Playwright `approval.spec.ts` (ats_e2e, database baru sesuai gerbang `PEMBAGIAN-KERJA`) | 4 lulus |
| Playwright penuh tanpa `cv.spec.ts` | 48 lulus, 1 gagal (`slice.spec.ts` keyboard: menu HM kini memuat Persetujuan dan Delegasi, perubahan yang disengaja); ekspektasi diperbarui lalu `slice.spec.ts` diulang: 6 lulus |
| `test-upgrade.ps1 -FromRef main` (`ats_upgrade_test`, dihapus sesudahnya) | Skema 22 ke 23, dirty=false, data utuh (users, jobs, identities, workflow_versions = 9, 8, 2, 4) |

### QA Claude in Chrome dan perbaikan defect (2026-12-01)

Atas permintaan pemilik: QA standar (positif/negatif, nilai batas, RBAC, kontrak, konkurensi, keamanan, regresi, audit, UI) lewat Claude in Chrome pada stack QA terisolasi (DB `ats_e2e` reset + seed fiktif, worker SLA sungguhan, fixture lewat API, mundur waktu 49 jam untuk 2 PTK dan 2 lamaran). Laporan lengkap per case di `.data/qa-report-2-3.md` (putaran 1) dan `.data/qa-report-2-3-ulang.md` (putaran 2), di luar git.

| Putaran | Case | Lulus | Gagal |
|---|---|---|---|
| 1 | 617 | 608 | 9 (7 defect) |
| 2 sesudah perbaikan | 620 | 620 | 0 |

| Defect | Keparahan | Perbaikan |
|---|---|---|
| D-01 formulir delegasi kosong tanpa pesan per kolom | Sedang | UI mengirim `null` untuk penerima kosong |
| D-02 Audit tanpa "atas nama" dan jumlah pengingat/eskalasi | Sedang | `ListAudit` mengirim `detail` hanya untuk allowlist aksi persetujuan (`application.approval`, `requisition.*`, `approval.*`) + nama orang yang diwakili, pemberi, penerima; kolom *Rincian* di `/staf/audit`. Aksi lain tetap `detail = null` (privasi) |
| D-03 tombol Kirim pemberitahuan tampil untuk penerima delegasi | Rendah | Flag server `canNotifyDecision` |
| D-04 detail menawarkan Setujui ke pemindah lamaran | Rendah | `decidedOrSelf` menerapkan aturan antrean di detail |
| D-05 label "(opsional) (opsional)" | Rendah | Label diperbaiki |
| D-06 tombol antrean 34 px | Rendah | Ukuran bawaan 41 px (44 px penuh butuh perubahan `Button` global, di luar cakupan) |
| D-07 `POST /workflows/{id}/validate` menerima tipe salah | Rendah (lama) | Body yang tidak dapat diurai ditolak 400; body kosong tetap memvalidasi draft |

File tambahan: `backend/db/queries/admin.sql`, `backend/db/sqlc/admin.sql.go` (hasil generate `ListAuditRow`), `backend/internal/workflow/handler.go`, `frontend/src/features/backoffice/admin.tsx`, test `TestApprovalQADefectRegressions`, langkah regresi di `tests/e2e/approval.spec.ts`, kontrak `canNotifyDecision`.

Verifikasi sesudah perbaikan: `check-all.ps1 -SkipE2E` 10/10 + `sqlc diff` manual exit 0; Playwright penuh tanpa `cv.spec.ts` 49/49; QA Chrome putaran 2 620/620.

### Belum dikerjakan

- Merge ke `main` (menunggu pemilik/tinjauan Developer 1; sebelum merge `git pull origin main` dan cek nomor migrasi 0030 belum dipakai Developer 1).
- Antrean Need Review Kuning/Merah (2-2) memakai mesin SLA ini dengan subjek baru di `approval_sla_breaches.subject_type`.
- Pengingat berulang dan eskalasi bertingkat, SLA hari kerja (kalender libur), notifikasi dalam aplikasi untuk staf.
- Approval PTK bertingkat (2-4) akan menambah entri pengajuan; `entry_ref` PTK = epoch `submitted_at` sudah unik per pengajuan.
- Database `ats_dev` dan `ats_demo_dev` belum di migrasi 0030.

---

## Pengerjaan 19: Pekerjaan 2-2, histori NIK lanjutan, Need Review, no-show, keberatan (2026-12-01, Claude untuk Developer 2)

### Status

Selesai dan diuji di branch `feat/2-2-histori-need-review`, **bertumpuk di atas `feat/2-3-sla-eskalasi`** (memakai mesin SLA dan delegasi 2-3), migrasi `0031_histori_need_review`; migrasi berikutnya `0032`. Urutan merge: 2-3 dulu, lalu 2-2 (rebase ke `main` setelah 2-3 masuk). Sumber: `docs/PEMBAGIAN-KERJA-2.md` 2-2; BRD 4.1-4.5, Lampiran B.4 R-H1..R-H5, K-03, K-11, UAT-13/19/20, 7.6. Di-commit dan di-push ke `feat/2-2-histori-need-review` atas persetujuan pemilik (2026-12-01); belum di-merge ke `main`.

### Keputusan bisnis (disetujui pemilik)

| # | Keputusan | Isi |
|---|---|---|
| C1 | Pemutus Merah | Izin `history.review_restricted` bawaan hanya Super Admin; pelanggan menetapkan pejabat (HR Manager) lewat peran kustom yang sudah ada, dan menambahkan kunci perannya ke `MFA_REQUIRED_ROLES`. HR Admin memutus Kuning |
| C2 | Penahanan | Lamaran Kuning/Merah benar-benar ditahan: transisi manual dan tolak diblokir sampai diputus manusia (BRD "Tahan pada antrean Need Review") |
| C3 | Buka kembali | Keberatan dikabulkan dapat membuka kembali lamaran ke tahap tempat ia ditolak, hanya untuk penolakan otomatis (event) atau lewat review histori, maksimal 30 hari, lowongan masih terbit, wajib alasan, transisi `reopen` |
| C4 | NIK eks-karyawan | Disimpan sebagai blind index HMAC + 4 digit terakhir, tidak terenkripsi utuh |

### Keputusan desain

| # | Keputusan | Isi |
|---|---|---|
| D1 | Rule murni | `evaluateHistory` (R-H1, R-H2, R-H3, R-H5) memperluas `categorize` Paket 2; semua alasan tampil, kategori paling ketat. R-H4 tidak dikerjakan (butuh 2-5 dan persetujuan 7.6) |
| D2 | Snapshot saat melamar | `OpenHistoryReview` dipanggil di transaksi `Apply`; Kuning/Merah membuat `history_reviews` + audit `history_review.opened` (aktor sistem). Kategori terkini tetap dihitung langsung di detail |
| D3 | Penahanan di engine | `workflow.Execute` menolak `manual`/`reject` 409 `history_review_pending` bila kasus terbuka (`ApplicationOnHold`); `Command.BypassHold` hanya untuk keputusan peninjau; event sistem tidak diblokir (lamaran ditahan sejak melamar sehingga tidak mencapai tahap ujian) |
| D4 | Urutan lock | Lamaran dikunci dulu, baru kasus review/keberatan (sama dengan engine dan sweep), lewat `GetHistoryReviewApp`/`GetObjectionApp` |
| D5 | Mesin 2-3 dipakai ulang | Antrean `/approvals/queue` memuat `history_review` dan `objection`; sweep SLA mencatat breach `history_review` (Kuning 48 / Merah 72 jam) dan `objection` (14 hari) dengan pengingat + eskalasi; delegasi lingkup `history_review` |
| D6 | Privasi | Catatan disiplin dan rujukan bukti hanya untuk `history.review_restricted` (`maskRestricted`); rincian lamaran lain sesuai scope; kandidat hanya "Dalam verifikasi administrasi"; `nik_blind_index` disembunyikan dari JSON (override sqlc); audit `history_review.*` dan `objection.*` masuk allowlist rincian |
| D7 | No-show | Hanya untuk jadwal lampau milik lamaran (interview terjadwal/selesai, undangan ujian tak dimulai sampai jadwal tutup; tabel ujian hanya dibaca), alasan wajib, tidak pernah menolak otomatis |
| D8 | Reopen | Perintah engine `reopen` (status rejected -> active di tahap asal), kelayakan diperiksa handler dari `LastRejection` (`trigger = event` atau `rule_ref.source = history_review`) |
| D9 | UAT 500 NIK | `app.SeedHistoryUAT` + `cmd/historyseed` (non-produksi, DB berakhiran `_dev/_test/_e2e/_load/_uat`), 12 skenario x 3 track, memakai fungsi evaluasi yang sama dengan melamar |

### Yang dibuat dan diubah

| File | Jenis | Isi |
|---|---|---|
| `backend/db/migrations/0031_histori_need_review.up.sql` | Baru | `former_employees`, `no_show_records`, `history_reviews`, `candidate_objections`; CHECK breach/delegasi diperluas; 4 izin |
| `backend/db/queries/history.sql`, `approvals.sql`, `workflow.sql`, `admin.sql`, `backend/sqlc.yaml`, `backend/db/sqlc/*` | Baru / diubah / generate | Query histori, grant delegasi `history_review`, `ApplicationOnHold`, allowlist audit, override JSON blind index |
| `backend/internal/recruitment/historyreview.go`, `historyhandlers.go` (+ `historyreview_test.go`) | Baru | Evaluator, pemuat fakta, `OpenHistoryReview`, keputusan, no-show, eks-karyawan + impor, keberatan |
| `backend/internal/recruitment/history.go`, `applications.go`, `approvals.go` | Diubah | Alasan diperluas; apply/withdraw/detail/timeline; antrean dan sweep |
| `backend/internal/workflow/engine.go` | Diubah | Penahanan, `Source`, `BypassHold`, perintah `reopen` |
| `backend/internal/app/seed_history.go`, `cmd/historyseed/main.go` | Baru | Generator UAT |
| `backend/internal/auth/authz.go`, `app/{router,seed}.go`, `settings/handler.go`, `notify/{handlers,templates}.go` | Diubah | Izin, rute, pengaturan SLA, template `objection_resolved` |
| `backend/internal/app/history_review_test.go` | Baru | 4 test integrasi |
| `contracts/openapi.yaml`, `frontend/src/lib/api-types.ts` | Diubah / generate | 10 endpoint baru, schema histori/review/no-show/eks-karyawan/keberatan, field detail dan timeline |
| `frontend/src/features/backoffice/history.tsx` | Baru | Panel kategori + Need Review + ketidakhadiran; halaman Data eks-karyawan dan Keberatan |
| `frontend/src/features/backoffice/{applications,approvals,routes}.tsx`, `candidate/routes.tsx` | Diubah | Penahanan, antrean, menu; kandidat: verifikasi administrasi + keberatan |
| `tests/e2e/history.spec.ts` | Baru | 4 E2E |
| `tests/e2e/education.spec.ts` | Diubah | Lamaran Kuning kini juga ditahan di Need Review (badge tampil dua kali) |
| `docs/product/{modules,authorization,assumptions,privacy}.md`, `docs/architecture/erd.md`, `docs/handover/{user-guide,uat-template}.md`, `docs/PEMBAGIAN-KERJA-2.md`, `docs/STATUS.md`, file ini | Diubah | Modul, izin, asumsi (MFA peran kustom), privasi, migrasi 0031, panduan, UAT 27-31 |

### Hasil verifikasi

| Pemeriksaan | Hasil |
|---|---|
| Unit `TestEvaluateHistoryRules` (19 skenario), `TestValidateFormer`, `TestParseImport` | lulus |
| Integrasi DB riil `TestHistoryUATSeed`, `TestNeedReviewHoldDecisionAndSLA`, `TestNoShowAndObjectionReopen`, `TestFormerEmployeeCRUDAndImport` | 4 lulus |
| Seluruh `go test` DB riil (regresi penahanan R-H1 terhadap test lama) | lulus |
| `check-all.ps1 -SkipE2E` | 10/10 lulus; `sqlc diff` manual exit 0 |
| Playwright penuh tanpa `cv.spec.ts` | 52 lulus, 1 gagal (`education.spec.ts`: badge Kuning kini tampil di panel Need Review dan panel kategori, perubahan perilaku yang disengaja); spec disesuaikan, `education.spec.ts` + `history.spec.ts` diulang: 6 lulus |
| `test-upgrade.ps1 -FromRef main` (`ats_upgrade_test`, dihapus sesudahnya) | Skema 22 ke 24, dirty=false, data utuh |
| `historyseed -run uat500 -n 500` di `ats_e2e` | 500/500 sesuai (HIJAU 251, KUNING 167, MERAH 82; OPERATOR 168, STAFF 168, MT 164) dalam 1,3 detik; run ganda ditolak tanpa duplikasi akun. CSV di `.data/uat-histori-500.csv` (di luar git) |

### Belum dikerjakan

- Merge setelah 2-3 masuk `main` (rebase, cek nomor migrasi 0031/0032 terhadap Developer 1).
- R-H4 temuan fisik (2-5), koreksi NIK berapproval UAT-16 (diusulkan 2-10), pemanfaatan talent pool (2-10).
- QA Claude in Chrome untuk 2-2 belum dijalankan (bila diminta pemilik).
- Penahanan tidak memblokir penjadwalan interview (bukan transisi); dicatat sebagai batas yang disengaja.

---

## Pengerjaan 20: Pekerjaan 2-4, PTK lanjutan (2026-12-01, Claude untuk Developer 2)

### Status

Selesai dan diuji di branch `feat/2-4-ptk-lanjutan`, **bertumpuk di atas `feat/2-2-histori-need-review`** (yang bertumpuk di atas 2-3), migrasi `0032_ptk_lanjutan`; migrasi berikutnya `0033`. Urutan merge: 2-3, 2-2, lalu 2-4. Sumber: `docs/PEMBAGIAN-KERJA-2.md` 2-4; BRD 3.1; sisa Paket 1 B5 (kuota melebihi headcount), B6 (notifikasi kuota), B7 (nomor PTK, PKWT/PKWTT, JD berversi, approval bertingkat). B8 (kerapian `PATCH` vs publish/close) sengaja tidak disentuh. Di-commit dan di-push ke `feat/2-4-ptk-lanjutan` atas persetujuan pemilik (2026-12-01); belum di-merge ke `main`.

### Keputusan bisnis (disetujui pemilik)

| # | Keputusan | Isi |
|---|---|---|
| P1 | Approval bertingkat | Dua level tetap: HR (`requisitions.approve`) lalu Manajemen (`requisitions.approve_mgmt`, bawaan Super Admin, pelanggan menetapkan lewat peran kustom); Manajemen wajib bila kebutuhan >= `requisition.mgmt_min_headcount` (bawaan 10; 0 = tidak dipakai) |
| P2 | Nomor PTK | Otomatis `PTK/<tahun>/<urut>` per organisasi per tahun |
| P3 | Kuota melebihi headcount | Lewat amandemen PTK (tambah headcount + approval ulang), bukan pengecualian per lowongan; aturan kuota <= headcount tetap |
| P4 | Notifikasi | Perubahan JD/kualifikasi lowongan tayang ke pelamar aktif; perubahan kuota hanya ke hiring manager PTK |

### Keputusan desain

| # | Keputusan | Isi |
|---|---|---|
| D1 | Nomor dari database | Trigger `requisition_assign_number` + baris `requisition_counters` (`INSERT ... ON CONFLICT DO UPDATE ... RETURNING`): unik dan berurutan di bawah konkurensi, binary lama pun mendapat nomor; backfill PTK lama menurut `created_at` dalam zona waktu organisasi |
| D2 | Level dibekukan saat diajukan | `approval_levels` diisi saat submit dari pengaturan yang berlaku; mengubah ambang tidak mengubah pengajuan berjalan |
| D3 | Empat mata | Pemohon/pengaju tidak memutus atau diwakili; pemutus level sebelumnya untuk subjek yang sama tidak memutus level berikutnya, langsung maupun atas nama orang itu (409 `same_approver`) |
| D4 | Jejak per level | `requisition_approvals` (append-only, `forbid_mutation`) untuk PTK dan amandemen; keputusan PTK lama disalin sebagai level 1. Kolom `decided_by`/`decision_note` di `requisitions` tetap diisi saat keputusan akhir (kompatibel dengan laporan lama) |
| D5 | SLA per level | `level_entered_at` = mulai level berjalan; `DueRequisitions` memakai `coalesce(level_entered_at, submitted_at)`, sehingga breach lama (level 1, `entry_ref` = epoch `submitted_at`) tidak tercatat ulang; pengingat ke pemegang izin level berjalan + delegate; amandemen memakai mesin yang sama (`subject_type = requisition_amendment`) |
| D6 | Amandemen | Tabel terpisah, hanya menambah headcount, satu terbuka per PTK (indeks unik parsial), urutan kunci PTK lalu amandemen (sama dengan ubah kuota lowongan), keputusan akhir memeriksa headcount belum berubah (409 `requisition_changed`) |
| D7 | Konten lowongan | Endpoint terpisah `GET|PUT /staff/jobs/{id}/content` (deskripsi + syarat), bukan memperluas `PATCH` kuota; versi hanya untuk lowongan tayang (draft tidak berdampak ke kandidat); notifikasi satu event outbox per lamaran aktif dengan template `job_content_changed`; placeholder baru `{{kuota}}` untuk `job_quota_changed` |
| D8 | Field wajib | JD (20-8000), kualifikasi (10-8000), dan lama kontrak PKWT (1-60 bulan) wajib saat **membuat** PTK baru; PTK lama tanpa isian tetap dapat diajukan. Antrean menampilkan nomor PTK di judul |

### Yang dibuat dan diubah

| File | Jenis | Isi |
|---|---|---|
| `backend/db/migrations/0032_ptk_lanjutan.up.sql` | Baru | Nomor PTK + trigger, kolom PTK, `requisition_amendments`, `requisition_approvals`, `job_content_versions`, CHECK breach, izin `requisitions.approve_mgmt` |
| `backend/db/queries/requisitions.sql`, `approvals.sql`, `recruitment.sql`, `backend/db/sqlc/*` | Diubah / generate | Insert PTK, submit membekukan level, naik level, jejak, amandemen, SLA/antrean per level, ubah JD lowongan, versi, pelamar aktif |
| `backend/internal/recruitment/ptk.go` (+ `ptk_test.go`), `jobcontent.go` | Baru | Level dan empat mata, rincian PTK, amandemen, antrean dan breach PTK/amandemen; ubah JD lowongan + riwayat + notifikasi |
| `backend/internal/recruitment/requisitions.go`, `approvals.go`, `jobs.go` | Diubah | Field PTK baru, keputusan per level, antrean memakai izin per level, kuota tayang berversi + kabar HM |
| `backend/internal/auth/authz.go`, `app/router.go`, `settings/handler.go`, `notify/{handlers,templates}.go` | Diubah | Izin, rute (approve/reject tanpa middleware izin tunggal; penyaring kasar di handler), pengaturan ambang, dua template |
| `backend/internal/app/ptk_lanjutan_test.go` | Baru | 5 test integrasi |
| `backend/internal/app/{track,interviews,mpp_report,approval_sla}_test.go` | Diubah | Body PTK memuat JD/kualifikasi/lama kontrak; helper `requisitionDisetujui` menyetujui level Manajemen bila perlu |
| `contracts/openapi.yaml`, `frontend/src/lib/api-types.ts` | Diubah / generate | 5 endpoint baru, schema `Requisition`, `RequisitionDetail`, `RequisitionApproval`, `RequisitionAmendment`, `JobContentVersion`, kind antrean `requisition_amendment` |
| `frontend/src/features/backoffice/requisitions.tsx`, `jobContent.tsx` | Baru | Halaman PTK (dipindah dari `interviews.tsx`) dengan rincian dan amandemen; dialog JD dan kualifikasi lowongan |
| `frontend/src/features/backoffice/{interviews,approvals,jobs,routes}.tsx` | Diubah | Pemindahan halaman PTK, antrean amandemen, prefill JD dari PTK, menu untuk pemegang izin Manajemen |
| `tests/e2e/ptk.spec.ts` | Baru | 4 E2E |
| `tests/e2e/{track,approval,mpp}.spec.ts` | Diubah | Field wajib PTK; label antrean kini memuat nomor PTK |
| `docs/product/{modules,authorization,assumptions}.md`, `docs/architecture/erd.md`, `docs/handover/{user-guide,admin-manual,uat-template}.md`, `docs/PEMBAGIAN-KERJA-2.md`, `docs/STATUS.md`, file ini | Diubah | Termasuk panduan peran kustom pemutus Merah/Manajemen + MFA di `admin-manual.md` (juga untuk 2-2) dan UAT 32-35 |

### Hasil verifikasi

| Pemeriksaan | Hasil |
|---|---|
| Unit `TestApprovalLevels` | lulus |
| Integrasi DB riil `TestRequisitionNumberAndFields` (20 insert paralel, nomor unik dan penghitung sesuai), `TestRequisitionTwoLevelApproval`, `TestRequisitionLevelSLA`, `TestRequisitionAmendment`, `TestJobContentVersioning` | 5 lulus |
| Seluruh `go test` DB riil | lulus (test lama disesuaikan dengan field wajib baru) |
| `check-all.ps1 -SkipE2E` | 10/10 lulus; `sqlc diff` manual exit 0 |
| Playwright penuh tanpa `cv.spec.ts` | 57 lulus (sesudah dua perbaikan harness: label antrean bernomor di `approval.spec.ts`, dialog ditutup sebelum logout di `ptk.spec.ts`) |
| `test-upgrade.ps1 -FromRef main` | Skema 22 ke 25, dirty=false, data utuh |
| Backfill 0032 dengan data (DB sementara skema 24 berisi 4 PTK 2025/2026, dihapus sesudahnya) | Nomor `PTK/2025/0001-0002`, `PTK/2026/0001-0002` menurut urutan dibuat; 2 keputusan lama tersalin sebagai level 1; penghitung 2025=2, 2026=2; insert berikutnya `PTK/2026/0003` |

### Rollback

Binary lama di skema 25 tetap jalan (kolom baru berdefault, nomor dari trigger, query sqlc lama memakai daftar kolom eksplisit). Batasnya: binary lama memutus PTK dua level dalam satu langkah (level Manajemen terlewati) dan menghitung SLA dari `submitted_at`; amandemen dan versi lowongan tidak terlihat. Bila rollback dilakukan, putus ulang PTK berlevel dua secara manual.

### Belum dikerjakan

- Merge berurutan 2-3, 2-2, 2-4 (cek nomor migrasi terhadap Developer 1); informasikan ke Deni bahwa PTK baru wajib JD, kualifikasi, dan lama kontrak PKWT (test `track_test.go`/`track.spec.ts` sudah disesuaikan).
- Matriks kewenangan PTK yang lebih rumit (level per anggaran/unit), edit draft PTK (saat ini draft dibuat sekali; batalkan lalu buat ulang), pengurangan headcount.
- QA Claude in Chrome untuk 2-2 dan 2-4 (bila diminta pemilik).

---

## Pengerjaan 21: Pekerjaan 2-5, tahap MCU nyata (2026-12-01, Claude untuk Developer 2)

### Status

Selesai dan diuji di branch `feat/2-5-mcu`, **bertumpuk di atas `feat/2-4-ptk-lanjutan`** (rantai 2-3, 2-2, 2-4), migrasi `0033_mcu`; migrasi berikutnya `0034`. Urutan merge: 2-3, 2-2, 2-4, 2-5. Sumber: `docs/PEMBAGIAN-KERJA-2.md` 2-5; BRD Bab 3 tahap 4, Bab 4 pengaman (kegagalan MCU tidak auto-reject), 7 (data kesehatan: status kelayakan, bukan diagnosis; akses khusus; audit akses), 8.5 (Surat MCU), M-4 (klinik MCU), model data MCU/Health Status, UAT-22. Di-commit dan di-push ke `origin/feat/2-5-mcu` (2026-12-01), belum di-merge ke `main`.

### Keputusan bisnis (disetujui pemilik)

| # | Keputusan | Isi |
|---|---|---|
| M1 | Akses hasil | Hanya HR Admin (`mcu.read`, `mcu.manage`) melihat rincian hasil; recruiter/HM hanya status; setiap pembukaan rincian diaudit |
| M2 | Data yang disimpan | Status kelayakan, ringkasan pembatasan, tanggal, masa berlaku, nomor surat klinik; tanpa diagnosis dan tanpa unggah berkas hasil lab |
| M3 | Gerbang | Tahap MCU dilanjutkan hanya dengan hasil fit/fit dengan pembatasan yang masih berlaku; tidak fit tidak menolak otomatis |
| M4 | Surat rujukan | Halaman cetak di portal kandidat + email, bukan PDF |

### Keputusan desain

| # | Keputusan | Isi |
|---|---|---|
| D1 | Tipe tahap `mcu` | Ditambahkan ke `workflow.StageTypes` dan CHECK `workflow_stages.type`; gerbang di `workflow.Execute` cabang `manual` lewat query `McuGateSatisfied` (tanggal database), sehingga modul workflow tetap tidak mengimpor recruitment. Ke terminal penolakan dan `kind = reject` tidak terkena gerbang |
| D2 | Workflow terbit tidak diubah | Template seed track memakai tipe `mcu`; versi workflow yang sudah terbit immutable, jadi pelanggan lama mengganti tipe tahap di editor lalu menerbitkan versi baru (tidak ada migrasi diam-diam atas definisi workflow) |
| D3 | Rujukan menyalin klinik | Nama/alamat/kota/telepon klinik disalin ke rujukan agar surat yang sudah dikirim tidak berubah saat master diubah; klinik nonaktif tidak dapat dipilih |
| D4 | Rujukan tidak terikat tahap | Rujukan boleh dibuat di tahap mana pun selama lamaran aktif (MCU kadang dijadwalkan paralel dengan interview); gerbang hanya berlaku saat keluar dari tahap bertipe `mcu` |
| D5 | Audit tanpa data kesehatan | `mcu.schedule`, `mcu.result_record`, `mcu.cancel` tanpa status kelayakan di detail; `mcu.view` dicatat setiap rincian dibuka; detail audit `mcu.%` masuk allowlist tampilan audit |
| D6 | Privasi | Anonimisasi mengosongkan ringkasan pembatasan (`[dihapus]` menjaga CHECK fit_restricted), nomor surat, dan instruksi; ekspor DSAR memuat rujukan + hasil (hak akses subjek) |
| D7 | E2E tanpa akses DB | Gerbang tahap dibuktikan di test integrasi (lamaran ditaruh di `interview_user` via SQL lalu transisi lewat API); E2E menguji alur UI pada lamaran seed |

### Yang dibuat dan diubah

| File | Jenis | Isi |
|---|---|---|
| `backend/db/migrations/0033_mcu.up.sql` | Baru | `mcu_clinics`, `mcu_referrals`, CHECK tipe tahap + `mcu`, izin `mcu.manage`/`mcu.read` untuk HR Admin |
| `backend/db/queries/mcu.sql`, `workflow.sql` (`McuGateSatisfied`), `admin.sql` (allowlist `mcu.%`), `backend/db/sqlc/*` | Baru / diubah / generate | Klinik, rujukan, hasil, ringkasan, surat kandidat, gerbang |
| `backend/internal/recruitment/mcu.go` (+ `mcu_test.go`) | Baru | Validasi murni rujukan/hasil, handler klinik, rujukan, rincian diaudit, hasil, batal, ringkasan |
| `backend/internal/workflow/{engine,definition}.go` | Diubah | Tipe `mcu` dan gerbang `mcu_required` |
| `backend/internal/recruitment/applications.go` | Diubah | `mcu` di detail lamaran (ringkasan) dan timeline kandidat (surat) |
| `backend/internal/app/{router,seed,seed_track}.go`, `auth/authz.go`, `notify/{handlers,templates}.go`, `privacy/{privacy,export}.go` | Diubah | Rute, izin HR Admin + dua klinik fiktif, tipe tahap template, dua template email, anonimisasi + ekspor |
| `backend/internal/app/mcu_test.go` | Baru | 2 test integrasi |
| `contracts/openapi.yaml`, `frontend/src/lib/api-types.ts` | Diubah / generate | 6 operasi baru, schema `McuClinic`, `McuReferral`, `CandidateMcuReferral`, `McuSummary`, `McuFitStatus`; tipe tahap `mcu` |
| `frontend/src/features/backoffice/mcu.tsx`, `frontend/src/features/candidate/mcuLetter.tsx` | Baru | Bagian MCU detail lamaran + dialog rujukan/hasil/batal, halaman Klinik MCU; surat rujukan kandidat yang dapat dicetak |
| `frontend/src/features/backoffice/{applications,routes,workflows}.tsx`, `features/candidate/routes.tsx`, `src/index.css` | Diubah | Penempatan bagian MCU, menu Klinik MCU, label tipe tahap, surat di halaman lamaran, CSS cetak hanya surat |
| `tests/e2e/mcu.spec.ts` | Baru | 4 E2E (termasuk surat di 390 px) |
| `docs/product/{modules,authorization,assumptions,privacy}.md`, `docs/architecture/erd.md`, `docs/handover/{user-guide,uat-template}.md`, `docs/PEMBAGIAN-KERJA-2.md`, `docs/STATUS.md`, file ini | Diubah | Termasuk UAT 36-38 |

### Hasil verifikasi

| Pemeriksaan | Hasil |
|---|---|
| Unit `TestValidateReferral`, `TestValidateResult` | lulus |
| Integrasi DB riil `TestMcuReferralResultAndGate` (gerbang: tanpa hasil, unfit, kedaluwarsa = 409; fit_restricted berlaku = lanjut; unfit tidak menolak), `TestMcuAccessAuditCancelAndPrivacy` (recruiter 403, unit lain 404, audit 3 akses, batal + jadwal ulang, tolak dari tahap MCU, anonimisasi tanpa sisa data kesehatan) | 2 lulus |
| Seluruh `go test` DB riil | 158 lulus (28 paket) |
| `check-all.ps1 -SkipE2E` | 10/10 lulus; `sqlc diff` manual exit 0 |
| Playwright penuh tanpa `cv.spec.ts` | 61 lulus |
| `test-upgrade.ps1 -FromRef main` | Skema 22 ke 26, dirty=false, data utuh; DB hasil upgrade tanpa klinik (master diisi pelanggan) |

### Rollback

Binary lama di skema 26 tetap jalan (tabel baru tidak dibaca). Batasnya: binary lama tidak mengenal tipe tahap `mcu`, sehingga workflow yang memakai tipe itu ditolak saat divalidasi ulang dan gerbang tidak berlaku; rujukan dan hasil tetap tersimpan.

### Belum dikerjakan

- Merge berurutan 2-3, 2-2, 2-4, 2-5 (tanpa PR dulu, atas permintaan pemilik); sesudah masuk `main` semua branch tugas dihapus.
- R-H4 temuan fisik (menunggu pengesahan HR/Legal/HSE), field `mcu.fit_status` di rule DSL (2-8), durasi MCU di dashboard, no-show MCU ke R-H3.

---

## Pengerjaan 22: Pekerjaan 2-6, Offering/PKWT berversi dan onboarding (2026-12-02, Claude untuk Developer 2)

### Status

Selesai dan diuji di branch `feat/2-6-offering-onboarding`, **bertumpuk di atas `feat/2-5-mcu`** (rantai 2-3, 2-2, 2-4, 2-5), migrasi `0034_offering_onboarding`; migrasi berikutnya `0035`. Urutan merge: 2-3, 2-2, 2-4, 2-5, 2-6. Sumber: `docs/PEMBAGIAN-KERJA-2.md` 2-6; BRD 2.4, Bab 3 tahap 5 (Offering/PKWT) dan 6 (Onboarding), 3.5 (HIRED), 7.8/K-07 (data karyawan), 8.5 (Template Manager), model data Offer/Contract dan Onboarding, UAT-07. Di-commit dan di-push ke `origin/feat/2-6-offering-onboarding` (2026-12-02), belum di-merge ke `main`.

### Keputusan bisnis (disetujui pemilik)

| # | Keputusan | Isi |
|---|---|---|
| O1 | Bentuk persetujuan kandidat | Konfirmasi elektronik (centang + *Terima*, diaudit), **bukan** TTE. Kontrak ditandatangani basah; HR mencatat tanggal + nomor arsip |
| O2 | Persetujuan offer | Wajib, satu level, empat mata, izin `offers.approve` (bawaan Super Admin); offer masuk antrean *Persetujuan* |
| O3 | Gerbang HIRED | Tipe tahap `offering`: keluar dari tahap (selain ke terminal penolakan) butuh offer `signed`, data karyawan tersimpan, semua tugas wajib selesai. Kandidat menolak tidak menolak lamaran otomatis |
| O4 | Data karyawan | Form tetap; nomor rekening/BPJS/NPWP terenkripsi, tampil 4 digit terakhir; nomor lengkap hanya `onboarding.reveal` + alasan + audit |

### Keputusan desain

| # | Keputusan | Isi |
|---|---|---|
| D1 | Dokumen dibekukan tanpa NIK | Offering Letter + PKWT/PKWTT dirender saat offer dibuat dan disimpan apa adanya (template terbit ulang tidak mengubah offer berjalan). `{{nik}}` sengaja tidak dirender: diisi saat dibuka (staf tersamar, kandidat lengkap, `identity.reveal` + alasan lengkap), sehingga NIK tidak tersimpan dua kali dalam teks biasa. Nilai berisi `{{` dinetralkan agar input tidak bisa menyisipkan placeholder |
| D2 | Nomor dialokasikan sebelum render | `NextOfferNumber` (pola nomor PTK 0032, tahun menurut zona waktu organisasi) dipanggil di transaksi pembuatan supaya `{{nomor}}` ada di dokumen; trigger nomor di DB tetap ada untuk insert tanpa nomor |
| D3 | Satu offer berjalan | Indeks unik parsial atas status `pending_approval/issued/accepted/signed`; ubah isi = tarik lalu buat baru (riwayat utuh, tanpa edit diam-diam) |
| D4 | Empat mata di dua tempat | Template: penerbit <> penyunting draf terakhir; offer: penyetuju <> pembuat. Keduanya dijaga handler (409) **dan** CHECK DB |
| D5 | Kedaluwarsa dihitung, bukan status | Lewat `respond_by` (tanggal DB) offer tampil kedaluwarsa dan kandidat mendapat 409 `offer_expired`; tidak ada sweeper/status baru. HR menarik lalu membuat ulang bila perlu |
| D6 | Kunci enkripsi bersama, AAD terpisah | `identity.SealValue/OpenValue` memakai kunci NIK dengan AAD gabungan purpose, organisasi, dan versi kunci; purpose `nik` ditolak sehingga ciphertext onboarding tidak bisa dibuka sebagai NIK atau sebaliknya (diuji). Tanpa kunci/konfigurasi baru |
| D7 | Tugas disalin saat menerima | Master tugas per track disalin ke `onboarding_tasks` saat kandidat menerima, agar perubahan master tidak mengubah onboarding berjalan |
| D8 | Email tanpa data sensitif | `offer_issued`/`offer_withdrawn` hanya memuat posisi dan batas jawaban, tanpa gaji dan NIK (diuji di integrasi) |
| D9 | Ringkasan untuk recruiter/HM | `OfferSummary` di detail lamaran (status, nomor, gerbang) tanpa ketentuan dan dokumen; rincian hanya `offers.manage`/`offers.approve` |
| D10 | Antrean tanpa sweep | Offer tampil di `/approvals/queue` dengan umur/SLA; pengingat/eskalasi otomatis `SweepApprovalSLA` belum mencakup offer (dicatat di asumsi) |

### Yang dibuat dan diubah

| File | Jenis | Isi |
|---|---|---|
| `backend/db/migrations/0034_offering_onboarding.up.sql` | Baru | Draf + versi template, `offer_counters`, `offers`, `onboarding_task_templates`, `onboarding_tasks`, `onboarding_profiles`; CHECK tipe tahap + `offering`; enam izin, tiga untuk HR Admin |
| `backend/db/queries/offers.sql`, `workflow.sql` (`OfferGateSatisfied`), `admin.sql` (allowlist audit), `backend/sqlc.yaml` (kolom rahasia `json:"-"`), `backend/db/sqlc/*` | Baru / diubah / generate | Template, offer, onboarding, gerbang |
| `backend/internal/identity/seal.go` (+ `seal_test.go`) | Baru | Enkripsi nilai sensitif non-NIK dengan AAD bertujuan |
| `backend/internal/recruitment/offers.go`, `onboarding.go` (+ `offers_test.go`) | Baru | Validasi murni template/offer/onboarding, render, handler template, offer, keputusan, tarik, tanda tangan, reveal, jawaban kandidat, data karyawan, checklist, master tugas |
| `backend/internal/recruitment/{applications,approvals}.go` | Diubah | `offer` di detail lamaran, `offers` + `onboarding` di timeline kandidat, offer di antrean persetujuan |
| `backend/internal/workflow/{engine,definition}.go` | Diubah | Tipe `offering` dan gerbang `offer_required` |
| `backend/internal/app/{router,seed,seed_track}.go`, `seed_offer.go` (baru), `auth/authz.go`, `notify/{handlers,templates}.go`, `privacy/{privacy,export}.go` | Diubah / baru | Rute, izin, template contoh + 7 tugas onboarding, tipe tahap template track, dua template email, anonimisasi + ekspor |
| `backend/internal/app/offer_test.go` | Baru | 2 test integrasi |
| `contracts/openapi.yaml`, `frontend/src/lib/api-types.ts` | Diubah / generate | Operasi staf + kandidat, schema offer/template/onboarding, `offer` di `ApplicationDetail`, `offers`/`onboarding` di `Timeline`, jenis antrean `offer` |
| `frontend/src/features/backoffice/offers.tsx`, `offerTemplates.tsx`, `frontend/src/features/candidate/offerView.tsx`, `frontend/src/lib/print.ts` | Baru | Bagian Offering + onboarding di detail lamaran, halaman Template kontrak + tugas onboarding, penawaran + data karyawan kandidat, cetak satu elemen (dipakai juga surat MCU) |
| `frontend/src/features/backoffice/{applications,approvals,routes,workflows}.tsx`, `features/candidate/{routes,mcuLetter}.tsx`, `src/index.css` | Diubah | Penempatan, menu *Template kontrak*, jenis antrean, label tipe tahap, CSS cetak umum |
| `tests/e2e/offer.spec.ts` | Baru | 5 E2E (termasuk kandidat di 390 px) |
| `docs/product/{modules,authorization,assumptions,privacy}.md`, `docs/architecture/erd.md`, `docs/handover/{user-guide,uat-template}.md`, `docs/PEMBAGIAN-KERJA-2.md`, `docs/STATUS.md`, file ini | Diubah | Termasuk UAT 39-41 |

### Hasil verifikasi

| Pemeriksaan | Hasil |
|---|---|
| Unit `TestValidateContractTemplate`, `TestRenderContractKeepsNIKAndBlocksInjection`, `TestValidateOffer`, `TestValidateOnboarding`, `identity` seal | lulus |
| Integrasi DB riil `TestOfferFlowOnboardingAndGate` (403/404, `profile_incomplete`, nomor, `offer_open`, dokumen tanpa NIK, NIK tersamar/lengkap, antrean + event tanpa gaji/NIK, konfirmasi idempoten, salin 4 tugas, enkripsi + pertahankan nilai lama + reveal diaudit, gerbang sebelum/sesudah syarat, hired), `TestOfferTemplatesDeclineExpiryWithdrawAndPrivacy` (template seed valid, `stale_version`, `same_author`, versi immutable, `same_approver`, tolak beralasan, tarik sebelum terbit tanpa email, kandidat menolak tanpa auto-reject, kedaluwarsa, tarik sesudah terbit + email, tolak dari tahap offering, ekspor DSAR, anonimisasi) | 2 lulus |
| `check-all.ps1 -SkipE2E` | Putaran pertama 9/10: `gofmt` gagal di `db/sqlc/offers.sql.go` karena komentar SQL berisi `('')` diubah gofmt menjadi kutip tipografis. Komentar diganti, `sqlc generate` ulang; `gofmt -l` kosong, `sqlc diff` manual exit 0. Gerbang lain lulus termasuk go test DB riil (11 paket ber-test ok, 154 fungsi test), Vitest 52, build frontend |
| Playwright penuh tanpa `cv.spec.ts` (DB `ats_e2e`) | 66 lulus (61 sebelumnya + 5 `offer.spec.ts`) |
| `test-upgrade.ps1 -FromRef main` | Skema 22 ke 27, dirty=false, data utuh (9,8,2,4); DB uji dihapus sesudahnya. DB hasil upgrade tanpa template kontrak dan tugas onboarding (diisi pelanggan; membuat offer sebelum template terbit = 409 `template_missing`) |

### Rollback

Binary lama di skema 27 tetap jalan (tabel baru tidak dibaca, izin baru diabaikan). Batasnya: binary lama tidak mengenal tipe tahap `offering`, sehingga workflow yang memakai tipe itu ditolak saat divalidasi ulang dan gerbang tidak berlaku; offer, template, dan data karyawan tetap tersimpan.

### Catatan untuk Developer 1

- Tipe tahap workflow baru `offering` (CHECK `workflow_stages.type`, `workflow.StageTypes`, label editor) dan `seed_track.go` kini memberi tipe itu pada tahap `offering_pkwt`/`offering` template track. Test/E2E yang memindahkan lamaran keluar dari tahap offering tanpa offer bertanda tangan akan mendapat 409 `offer_required`.
- `frontend/src/lib/print.ts` + CSS `.printable.print-target` menggantikan CSS cetak khusus surat MCU; pakai ini bila butuh cetak satu elemen.

### Belum dikerjakan

- Merge berurutan 2-3, 2-2, 2-4, 2-5, 2-6 (tanpa PR dulu); sesudah masuk `main` semua branch tugas dihapus.
- TTE/PSrE, PDF bertanda tangan, unggah scan kontrak dan berkas onboarding, pengingat/eskalasi SLA untuk offer, ekspor ke HRIS (2-7).

---

## Pengerjaan 23: Pekerjaan 2-7, migrasi kandidat diterima ke HRIS (2026-12-02, Claude untuk Developer 2)

### Status

Selesai dan diuji di branch `feat/2-7-migrasi-hris`, **bertumpuk di atas `feat/2-6-offering-onboarding`** (rantai 2-3, 2-2, 2-4, 2-5, 2-6), migrasi `0035_migrasi_hris`; migrasi berikutnya `0036`. Urutan merge: 2-3, 2-2, 2-4, 2-5, 2-6, 2-7. Sumber: `docs/PEMBAGIAN-KERJA-2.md` 2-7; BRD 7.7 (integrasi HRIS), K-10, UAT-14, Lampiran D (Onboarding/HRIS). Belum di-commit (menunggu perintah pemilik).

### Keputusan bisnis (disetujui pemilik)

| # | Keputusan | Isi |
|---|---|---|
| H1 | Jalur integrasi | Berkas CSV + API tarik bertoken (HRIS mengambil data dan melaporkan hasil). Tanpa konektor dorong |
| H2 | Kandidat yang dimigrasi | Hanya lamaran `hired`; status migrasi tampil terpisah dan tidak mengubah status lamaran |
| H3 | Persetujuan | Batch dibuat `hris.manage` (HR Admin), disetujui orang lain `hris.approve` (empat mata) sebelum berkas/API tersedia; membatalkan migrasi tercatat juga `hris.approve` + alasan |
| H4 | Data pribadi lengkap | Berkas/API memuat NIK, rekening, BPJS, NPWP lengkap; berkas dibuat saat diunduh dan tidak disimpan; setiap unduhan/tarikan diaudit dan dibatasi laju (limiter global + per pengguna/klien) |

### Keputusan desain

| # | Keputusan | Isi |
|---|---|---|
| D1 | Validasi semua-atau-tidak | Lamaran dikunci berurutan (id terurut, mencegah deadlock) lalu diperiksa: hired, tugas onboarding wajib selesai, field wajib mapping terisi, tidak di batch aktif, NIK kandidat belum dimigrasi lewat lamaran lain, tidak ganda. Satu gagal = 422 `hris_validation_failed` dengan `details.items` per kandidat; tidak ada baris yang ditulis |
| D2 | Referensi = id item | `hris_items.id` dipakai HRIS sebagai referensi transaksi dan kunci idempotensi. Hasil sama = `unchanged`; berhasil tidak dapat diganti (409 `already_migrated`, koreksi lewat pembatalan beralasan); gagal boleh menjadi berhasil (HRIS mencoba ulang dengan ref yang sama). Satu aturan (`applyHRISResult`) untuk impor CSV, API, dan isian manual |
| D3 | Invarian di database | CHECK empat mata batch; satu item aktif per lamaran (indeks unik parsial `queued`/`migrated`); employee ID unik tanpa membedakan huruf besar/kecil di antara item `migrated` (`lower(employee_id)`); berhasil wajib employee ID, gagal wajib pesan. Balapan yang lolos dari pemeriksaan handler tetap ditolak indeks dan diterjemahkan ke 409 |
| D4 | Mapping berversi tanpa tabel baru | `system_settings` kunci `hris.mapping` + `system_setting_history` + `expectedVersion`; divalidasi endpoint sendiri dan tidak masuk `settings.Specs` (tidak tampil di halaman Pengaturan umum). Batch menyimpan salinan mapping, jadi perubahan format tidak mengubah batch berjalan |
| D5 | Penyederhanaan izin | Rencana awal menyebut izin terpisah untuk mapping dan token; dipakai izin yang sudah ada: mapping = `settings.manage`, token = `credentials.manage`. Izin baru hanya `hris.manage` dan `hris.approve` |
| D6 | Token integrasi | `atsh_` + 32 byte acak (base64url); hanya SHA-256 yang disimpan, 4 karakter terakhir sebagai penanda; tampil sekali; dicek ke DB setiap permintaan sehingga pencabutan seketika. Rute `/integrations/hris` tanpa sesi; CSRF lolos karena tanpa sesi dan tanpa Origin. Audit aktor `system` dengan id klien |
| D7 | Tanpa Redis = 503 | Berkas dan API memakai `RequireGlobalLimiter(STRICT_SENSITIVE_LIMITS)` seperti ekspor data pribadi. Tanpa Redis dan strict (bawaan) fitur menolak; dicatat di asumsi, manual admin, dan runbook. Test Go mengganti server ke non-strict (`e.withoutStrictLimits`); E2E memverifikasi 503 |
| D8 | Tanpa kunci data karyawan tambahan | Rencana awal menambah kunci `hris_locked` di simpan data karyawan; ternyata aturan 2-6 sudah menolak perubahan sesudah lamaran tidak aktif (`application_inactive`), dan hanya lamaran hired yang bisa masuk batch. Kunci tambahan tidak pernah tercapai, jadi dihapus (KISS); test integrasi membuktikan kunci yang ada |
| D9 | Item tetap tampil di tarikan | API tarik tidak punya status "sedang diambil": item antre tampil terus sampai hasilnya dilaporkan. HRIS wajib memakai `ref` untuk mencegah data ganda (didokumentasikan di kontrak dan manual admin) |
| D10 | Privasi | Anonimisasi membatalkan item antre dan menghapus pesan galat (`[dihapus]` untuk item gagal agar CHECK tetap sah); employee ID item yang sudah pindah dipertahankan sebagai tautan ke HRIS. DSAR memuat bagian `migrasi_hris` |

### Yang dibuat dan diubah

| File | Jenis | Isi |
|---|---|---|
| `backend/db/migrations/0035_migrasi_hris.up.sql` | Baru | `hris_batch_counters`, `hris_batches`, `integration_clients`, `hris_items`, indeks unik parsial, izin `hris.manage` (HR Admin) dan `hris.approve` |
| `backend/db/queries/hris.sql`, `admin.sql` (allowlist detail audit `hris.%`, `integration.%`), `backend/sqlc.yaml` (`token_hash` `json:"-"`), `backend/db/sqlc/*` | Baru / diubah / generate | Sumber data per lamaran, daftar siap, batch, item, hasil, klien integrasi |
| `backend/internal/recruitment/hris.go`, `hris_integration.go` (+ `hris_test.go`) | Baru | Katalog field, validasi mapping, perakitan baris + CSV, parser hasil, `applyHRISResult`, handler staf, middleware token, API tarik + hasil, pengelolaan token |
| `backend/internal/recruitment/applications.go`, `internal/auth/authz.go`, `internal/app/{router,seed}.go`, `internal/privacy/{privacy,export}.go` | Diubah | `hris` di detail lamaran, dua izin, rute staf + grup integrasi dengan limiter, anonimisasi + ekspor |
| `backend/internal/app/hris_test.go` | Baru | 2 test integrasi + helper `hiredApps`, `withoutStrictLimits`, `integ` |
| `contracts/openapi.yaml`, `frontend/src/lib/api-types.ts` | Diubah / generate | 14 operasi staf + 2 operasi tag `integrasi` dengan skema keamanan `hrisToken`, `hris` di `ApplicationDetail` |
| `frontend/src/features/backoffice/hris.tsx` | Baru | `/staf/hris`, `/staf/hris/:id`, `/staf/pengaturan-hris`, bagian *Migrasi HRIS* di detail lamaran |
| `frontend/src/features/backoffice/{routes,applications}.tsx` | Diubah | Menu *Migrasi HRIS* dan *Pengaturan HRIS*, penempatan ringkasan |
| `tests/e2e/hris.spec.ts` | Baru | 3 E2E |
| `docs/product/{modules,authorization,assumptions,privacy}.md`, `docs/architecture/erd.md`, `docs/handover/{user-guide,admin-manual,uat-template}.md`, `docs/operations/runbook.md`, `docs/PEMBAGIAN-KERJA-2.md`, `docs/STATUS.md`, file ini | Diubah | Termasuk UAT 42-44 |

### Hasil verifikasi

| Pemeriksaan | Hasil |
|---|---|
| Unit `TestValidateHRISMapping`, `TestHRISProblems`, `TestHRISCSV` (BOM, CRLF, netralisasi formula hanya di teks bebas, API tanpa netralisasi), `TestNormalizeAndParseHRISResults` | lulus |
| Integrasi DB riil `TestHRISMigrationFlow`: 403 recruiter, NIK tersamar di daftar/detail, mapping (403 HR, ref wajib, field ganda, `stale_version`, riwayat 2 versi), 422 semua-atau-tidak tanpa batch tercatat, nomor `HRIS/<tahun>/0001`, lamaran di batch aktif ditolak, empat mata (403 tanpa izin, `same_approver`, `stale_version`), 404 HR unit lain, kunci data karyawan sesudah hired, 503 tanpa limiter global, CSV (BOM, CRLF, kolom mapping batch, NIK + rekening lengkap, hanya item antre, audit), token (403 HR, tampil sekali, hash saja), API (401 tanpa/salah token, tarik 2 item, audit `system`), hasil (berhasil, `unchanged`, `already_migrated`, validasi pesan/employee ID, 404 ref asing, gagal), impor CSV (pratinjau tidak menyimpan, employee ID ganda beda huruf dan ref asing ditolak per baris, terapkan, batch `closed`), ringkasan di detail lamaran, token dicabut 401, pembatalan (403 HR, alasan pendek, kembali ke daftar siap), 7 jenis audit, anonimisasi membatalkan item antre. `TestHRISFailedThenRetryAndManual`: tolak batch beralasan membatalkan item, batch ulang `0002`, gagal lalu berhasil, `duplicate_employee_id`, hasil manual | 2 lulus |
| `check-all.ps1 -SkipE2E` | 10/10 lulus (gofmt, vet, go test DB riil 11 paket ber-test, build backend, kontrak + typecheck, lint, Vitest 52, build frontend); `sqlc diff` dilewati skrip, dijalankan manual dengan `tools/sqlc/sqlc.exe`: exit 0. Total 160 fungsi test Go |
| Playwright penuh tanpa `cv.spec.ts` (DB `ats_e2e`) | 69 lulus (66 sebelumnya + 3 `hris.spec.ts`). Putaran pertama 68/69: test menu mengharapkan daftar siap kosong, padahal `decision.spec.ts` sudah menerima satu kandidat lewat workflow standar tanpa offer. Test diubah: bila ada kandidat tak lengkap, dibuktikan daftar kekurangannya tampil dan batch ditolak utuh; bila spec dijalankan sendiri, daftar kosong. Kedua cabang lulus |
| `test-upgrade.ps1 -FromRef main` | Skema 22 ke 28, dirty=false, data utuh (9,8,2,4); DB uji dihapus sesudahnya |

### Rollback

Binary lama di skema 28 tetap jalan: tabel baru tidak dibaca, izin baru diabaikan, kunci `hris.mapping` di `system_settings` tidak dikenal binary lama dan tidak dibaca (halaman Pengaturan hanya membaca kunci di `settings.Specs`). Batch, item, dan token tetap tersimpan; API integrasi tidak tersedia selama binary lama berjalan (404), jadi HRIS harus menunda tarikan.

### Catatan untuk Developer 1

- Rute baru `/api/v1/integrations/hris/*` tanpa sesi dengan token Bearer; middleware sesi/CSRF tidak berubah.
- Lamaran hired dari `decision.spec.ts` kini tampil di daftar *Siap dimigrasi* (`hris.spec.ts` bergantung pada urutan alfabet ini secara opsional, tidak wajib).

### Belum dikerjakan

- Commit + push (menunggu perintah pemilik), lalu merge berurutan 2-3, 2-2, 2-4, 2-5, 2-6, 2-7 (tanpa PR dulu); sesudah masuk `main` semua branch tugas dihapus.
- Konektor dorong ke produk HRIS tertentu, format Excel, penempatan/rotasi MT, sinkronisasi balik data karyawan.

---

## Pengerjaan 24: Pekerjaan 2-8, rule engine diperluas dengan data kandidat, lowongan, histori, dan MCU (2026-12-02, Claude untuk Developer 2)

### Status

Selesai dan diuji di branch `feat/2-8-rule-engine`, **bertumpuk di atas `feat/2-7-migrasi-hris`** (rantai 2-3, 2-2, 2-4, 2-5, 2-6, 2-7), **tanpa migrasi**: migrasi terakhir tetap `0035`, berikutnya `0036`. Urutan merge: 2-3, 2-2, 2-4, 2-5, 2-6, 2-7, 2-8. Sumber: `docs/PEMBAGIAN-KERJA-2.md` 2-8; BRD K-01, 8.4. Belum di-commit (menunggu perintah pemilik).

### Kondisi sebelum pekerjaan ini

| Temuan | Bukti | Dampak |
|---|---|---|
| Allowlist rule hanya 5 field ujian/persetujuan | `internal/workflow/rules.go` | Syarat pendidikan, usia, domisili, histori, track tidak bisa dibuat tanpa coding (K-01) |
| Transisi manual tidak membawa fakta | `Transition` mengirim `Command` tanpa `Facts` | Syarat apa pun pada transisi manual selalu `guard_failed` |
| Event ujian hanya membawa fakta ujian | `app/worker.go` | Cabang otomatis tidak bisa memakai data kandidat |
| `input_summary` menyimpan semua fakta allowlist | `engine.go summarize` | Bila fakta pribadi ditambah tanpa pembeda, nilainya masuk tabel bukti yang tidak dapat dianonimkan |

### Keputusan (disetujui pemilik, R1 sampai R10)

| # | Keputusan | Isi |
|---|---|---|
| R1 | Sumber data kandidat | Snapshot profil saat melamar (`application_snapshots`), bukan profil terkini. Lowongan dan histori dihitung saat perintah dijalankan |
| R2 | Field baru | `job.track`, `education.level`, `education.gpa`, `education.major`, `education.meets_job_minimum`, `candidate.age`, `candidate.city`, `candidate.experience_months`, `history.category`, `history.former_employee`, `history.no_show_count`. Tambahan di luar daftar rencana: `mcu.fit_status`, karena `modules.md` (2-5) sudah menjanjikannya untuk 2-8 |
| R3 | Tipe `ordinal` | Jenjang SMA_SMK < D3 < S1_D4 < S2 < S3 dengan operator urutan; D4 setara S1, "Lainnya" tidak diakui (sama dengan `profileLevelRank`) |
| R4 | Tipe `text` | Domisili dan jurusan: eq/neq/in tanpa membedakan huruf besar/kecil dan spasi; tanpa "mengandung" atau regex; maks 100 karakter per nilai, maks 50 nilai |
| R5 | Data kosong | Tetap tidak memenuhi syarat apa pun (termasuk `neq`) |
| R6 | Pemuat fakta | `recruitment.RuleFacts` dipasang sebagai `Command.LoadFacts`; engine memanggilnya sesudah lamaran dikunci untuk manual/event/approval. Fakta dari caller (hasil ujian) tidak ditimpa. Paket `workflow` tetap tidak mengimpor `recruitment` |
| R7 | Privasi bukti | Field bertanda `personal`; `input_summary` hanya menyimpan nilai field nonpribadi, field pribadi yang dipakai rule dicatat namanya (`personalFieldsEvaluated`) |
| R8 | Penjelasan gagal | 409 `guard_failed` dengan `details.unmet` (field, label, operator, nilai syarat), tanpa nilai kandidat; dialog pindah tahap menampilkannya |
| R9 | Simulasi | Editor menerima *Data kandidat contoh*; hasil simulasi menyebutkan syarat yang gagal |
| R10 | Tanpa migrasi | Semua fakta dihitung dari data yang sudah ada |

### Keputusan desain tambahan

| # | Keputusan | Isi |
|---|---|---|
| D1 | Field per pemicu | Fakta ujian hanya ada pada event hasil ujian dan `approval.outcome` hanya pada pemicu approval. Rule lain yang memakainya tidak pernah terpenuhi, jadi validasi menolaknya (`rule_field_trigger`) dan editor hanya menawarkan field yang tersedia. Workflow tersimpan yang sudah memakai kombinasi itu (tidak ada di seed) akan tampil dengan temuan validasi saat dibuka |
| D2 | `mcu.fit_status` | Hasil terbaik yang masih berlaku (fit, lalu fit_restricted, lalu unfit), sama dengan gerbang tahap MCU (`McuGateSatisfied` = EXISTS hasil fit yang berlaku). Konsekuensi: hasil unfit yang lebih baru tidak membatalkan hasil fit lama yang masih berlaku; perilaku ini milik gerbang 2-5 dan dicatat untuk ditinjau HR/HSE |
| D3 | Kategori histori | Dihitung ulang saat transisi dengan evaluator 2-2 (`evaluateHistory`), bukan kategori saat melamar; no-show = jumlah alasan R-H3 dalam masa cooldown |
| D4 | Perhitungan | Usia = tahun penuh pada tanggal zona waktu organisasi. Pengalaman = bulan penuh dari periode yang digabung bila tumpang tindih; pengalaman tanpa tanggal selesai dan bukan saat ini tidak dihitung; tanpa pengalaman = fakta kosong. Jenjang/IPK/jurusan diambil dari riwayat jenjang tertinggi dengan IPK terbaik, lalu tahun lulus terbaru |
| D5 | Simulasi `manual` | Pesan dipisah: "transisi manual tidak tersedia" vs "syarat transisi manual belum terpenuhi" + `unmet` |

### Yang dibuat dan diubah

| File | Jenis | Isi |
|---|---|---|
| `backend/internal/workflow/rules.go` | Diubah | Katalog berlabel (`label`, `personal`, `triggers`), tipe `ordinal`/`text`, `NormalizeText`, `Unmet`, `RuleFields` |
| `backend/internal/workflow/{engine,service,definition}.go` | Diubah | `Command.LoadFacts`, `FactLoader`, `UnmetCond`/`DescribeUnmet`, `guard_failed` + `details.unmet`, ringkasan tanpa nilai pribadi, `unmet` di simulasi, validasi `rule_field_trigger` |
| `backend/internal/workflow/rules_test.go` | Baru | Unit: ordinal, teks, unmet, ringkasan, validasi pemicu, simulasi |
| `backend/internal/recruitment/rulefacts.go` (+ `rulefacts_test.go`) | Baru | `RuleFacts`, `profileFacts`, `ageOn`, `experienceMonths` |
| `backend/db/queries/recruitment.sql`, `backend/db/sqlc/*` | Diubah / generate | `GetApplicationRuleSource`, `LatestValidMcuFitStatus` |
| `backend/internal/recruitment/applications.go`, `backend/internal/app/worker.go` | Diubah | `LoadFacts = RuleFacts` untuk transisi staf dan event hasil ujian |
| `backend/internal/app/rule_engine_test.go` (baru), `mcu_test.go` | Test | `TestRuleEngineCandidateFacts`, asersi `mcu.fit_status` |
| `contracts/openapi.yaml`, `frontend/src/lib/api-types.ts` | Diubah / generate | Katalog field (tipe, label, personal, triggers), `UnmetCond`, `unmet` di simulasi, keterangan `guard_failed` |
| `frontend/src/features/backoffice/rules.tsx` | Baru | Label operator/nilai, `UnmetList`, `unmetOf` |
| `frontend/src/features/backoffice/{workflows,applications}.tsx` | Diubah | Editor syarat berlabel per pemicu dengan input nilai sesuai tipe; *Simulasi lamaran* + data kandidat contoh; dialog pindah tahap menampilkan syarat yang belum terpenuhi |
| `tests/e2e/rules.spec.ts` (baru), `tests/e2e/screens.spec.ts` | Test | 2 E2E; judul simulasi menjadi *Simulasi lamaran* |
| `docs/product/{modules,assumptions,privacy,plan}.md`, `docs/architecture/erd.md`, `docs/handover/{admin-manual,user-guide,uat-template}.md`, `docs/PEMBAGIAN-KERJA-2.md`, `docs/STATUS.md`, file ini | Diubah | Termasuk UAT 45-46 |

### Hasil verifikasi

| Pemeriksaan | Hasil |
|---|---|
| Unit `internal/workflow` (`TestOrdinalEducation`, `TestTextCaseInsensitive`, `TestUnmetAndRuleFields`, `TestSummarizeOmitsPersonalValues`, `TestRuleFieldTriggerValidation`, `TestSimulateReportsUnmet`) dan `internal/recruitment` (`TestAgeOn`, `TestExperienceMonthsMergesOverlap`, `TestProfileFacts`) | lulus |
| Integrasi DB riil `TestRuleEngineCandidateFacts`: katalog (ordinal, label, personal, triggers, operator text), simulasi menolak nilai ujian di transisi manual (`rule_field_trigger`), simulasi melaporkan hanya syarat usia, publish workflow bersyarat, lolos dengan domisili beda huruf/spasi, `input_summary` tanpa nilai pribadi, gagal usia dengan `details.unmet` tanpa nilai kandidat, snapshot tidak berubah walau profil diubah, dua syarat gagal (jenjang "Lainnya" + domisili), fakta lengkap (jenjang, jurusan, usia, histori HIJAU, eks-karyawan, no-show, pengalaman kosong), cabang event menurut pendidikan (SMK ke review, D3 ke interview), tanpa pemuat fakta jatuh aman ke cabang berikutnya. `TestMcuReferralResultAndGate`: `mcu.fit_status` unfit, tetap unfit saat hasil ulang kedaluwarsa, fit_restricted saat berlaku | lulus |
| `check-all.ps1 -SkipE2E` | 10/10 lulus (gofmt, vet, go test DB riil, build backend, kontrak + typecheck, lint, Vitest 52, build frontend). `sqlc diff` dijalankan manual dengan `tools/sqlc/sqlc.exe`: exit 0. Total 170 fungsi test Go |
| Playwright penuh tanpa `cv.spec.ts` (DB `ats_e2e`) | 71 lulus (69 sebelumnya + 2 `rules.spec.ts`) |
| `test-upgrade.ps1 -FromRef main` | Skema 22 ke 28, dirty=false, data utuh (9,8,2,4); DB uji dihapus sesudahnya |

### Rollback

Tanpa perubahan skema, jadi rollback = binary lama. Binary lama yang menjalankan workflow ber-field baru menilai syarat itu tidak terpenuhi (field tak dikenal), sehingga transisi tertahan, bukan lolos; cabang default tetap jalan. Workflow yang diterbitkan dengan field baru sebaiknya diaktifkan kembali ke versi lama (`rollback`) bila binary diturunkan. Ringkasan bukti yang sudah tertulis tetap sah dibaca binary lama.

### Catatan untuk Developer 1 (wilayah ujian)

- Worker event `exam.TopicReleased` kini memasang `LoadFacts: recruitment.RuleFacts`. `exam.ReleasedFacts` tidak diubah; fakta ujian tetap menang atas fakta lain. Rule pada cabang hasil ujian sekarang boleh memakai data kandidat.
- Validasi baru `rule_field_trigger`: field `assessment.*` hanya sah pada pemicu event. Workflow ujian yang memakai nilai ujian di transisi manual (tidak ada di seed) akan menampilkan temuan validasi.
- Rule perangkat dan sesi ujian (BRD 8.4) tetap di wilayah ujian dan tidak dibuat di sini.

### Belum dikerjakan

- Commit + push (menunggu perintah pemilik), lalu merge berurutan sampai 2-8 (tanpa PR dulu); sesudah masuk `main` semua branch tugas dihapus.
- Editor grup syarat bertingkat ("salah satu dari kelompok syarat"); struktur `any` tetap tersimpan tetapi hanya dapat dibaca di formulir.
- Master kota/jurusan, persetujuan sebelum publish workflow, publish terjadwal, tahap paralel.

---

## Pengerjaan 25: Rantai pekerjaan 2-3 sampai 2-8 disusun ulang di atas `main` Assessment, migrasi diberi nomor ulang `0030` sampai `0035` (2026-12-02, Claude untuk Developer 2)

### Status

Selesai dan lulus semua gerbang di lokal. Rantai tujuh commit kini berbasis `main` `54b133a` (merge `feat/1-assessment`). Branch `feat/2-*` dipindahkan ke commit baru dan di-push per branch ke `origin` dengan `--force-with-lease` (riwayat branch tugas berubah). **Belum di-merge:** keputusan pemilik (2026-12-02), merge ke `main` ditahan sampai seluruh pekerjaan Developer 2 selesai.

### Latar

`main` menerima Pekerjaan 1 Assessment (Developer 1) pada 2026-12-02 12.43 dengan migrasi `0023` sampai `0029`. Rantai 2-x memakai `0023` sampai `0028`. golang-migrate hanya mencatat versi tertinggi, jadi DB yang sudah di versi 29 akan **melewati** migrasi 2-x tanpa galat. Indeks daily report juga bentrok: Pengerjaan 11 sampai 15 sudah dipakai Developer 1. Sesuai aturan nomor migrasi di `PEMBAGIAN-KERJA-2.md` bagian 2, nomor milik branch yang belum di-merge yang diganti.

### Pemetaan

| Pekerjaan | Commit lama | Commit baru | Migrasi lama | Migrasi baru | Pengerjaan lama | Pengerjaan baru |
|---|---|---|---|---|---|---|
| 2-3 | `ec51d33` | `92459c1` | `0023_sla_delegasi` | `0030_sla_delegasi` | 11 | 16 |
| 2-2 | `fcacdfa` | `788ffb2` | `0024_histori_need_review` | `0031_histori_need_review` | 12 | 17 |
| 2-4 | `c49a722` | `a6df736` | `0025_ptk_lanjutan` | `0032_ptk_lanjutan` | 13 | 18 |
| 2-5 | `45b458e` | `7c887e6` | `0026_mcu` | `0033_mcu` | 14 | 19 |
| 2-6 | `0ddd84f` | `8e0347b` | `0027_offering_onboarding` | `0034_offering_onboarding` | 15 | 20 |
| 2-7 | `74aae9e` | `70b28bb` | `0028_migrasi_hris` | `0035_migrasi_hris` | 16 | 21 |
| 2-8 | `dd9cc14` | `33ed03c` | (tanpa migrasi) | (tanpa migrasi) | 17 | 22 |

Migrasi berikutnya `0036`. Hash lama masih ada di `origin/feat/2-*` sampai branch itu ditimpa, dan di bundle cadangan lokal Developer 2. Bagian Pengerjaan 18 sampai 24 ditulis sebelum penyusunan ulang: hash commit, basis `99ba892`, dan hasil uji upgrade di dalamnya adalah catatan saat itu; nomor migrasi dan rujukan antarbagian sudah disesuaikan.

### Cara

1. **Nomor baru di atas basis lama.** Lewat plumbing git (`read-tree`, `hash-object`, `commit-tree`; working tree tidak disentuh): file migrasi diganti nama, rujukan nomor migrasi dan nomor pengerjaan diganti hanya pada baris milik rantai 2-x di dokumen `.md`, komentar SQL (`--`), dan komentar Go (`//`). Kode program tidak berubah (diff ke rantai lama hanya rename + 81 baris teks).
2. **Cherry-pick ke `main` per commit.** Berkas hasil generate (`db/sqlc`, `api-types.ts`) dibangkitkan ulang, bukan digabung tangan. Setiap commit lolos `sqlc generate`, `gofmt`, `go build`, `go vet`, `gen:api`, dan typecheck sebelum dilanjutkan. Jumlah berkas dan baris tiap commit sama dengan commit aslinya, kecuali 2-8 (lihat perubahan semantik).

| Berkas berkonflik | Penyelesaian |
|---|---|
| `auth/authz.go`, `settings/handler.go`, `candidate/routes.tsx`, `contracts/openapi.yaml` | Keduanya dipertahankan (izin `ai.interpretation` + izin 2-x; saklar AI + SLA; impor kartu peserta + surat MCU; skema Assessment + skema HRIS) |
| `app/seed.go` | HR Admin memegang izin AI dari `main` dan izin baru 2-x |
| `docs/architecture/erd.md` | Baris migrasi 2-x di atas baris Assessment |
| `docs/STATUS.md` | Baris kedua pihak dipertahankan; paragraf *Migrasi terakhir* ditulis ulang per commit |
| `docs/handover/admin-manual.md`, `user-guide.md` | Bagian Interpretasi AI dan kartu peserta tetap; bagian HRIS dan kalimat workflow 2-8 ditambahkan |
| `docs/daily-report-working.md` | Pengerjaan 11 sampai 15 milik Developer 1 tidak diubah; bagian 2-x disambung sebagai 16 sampai 22 |

### Perubahan semantik

- `app/worker.go` (commit 2-8): event hasil **battery** dari `main` kini juga memasang `LoadFacts: recruitment.RuleFacts`, sama dengan event hasil ujian. Tanpa ini syarat data kandidat pada cabang hasil battery selalu tidak terpenuhi. `exam.ReleasedFacts` dan paket `internal/exam` tidak diubah.

### Hasil verifikasi (di ujung rantai)

| Pemeriksaan | Hasil |
|---|---|
| Test Go DB riil penuh di keadaan 2-4 dan 2-8 | Semua paket lulus (`internal/app` 220 s dan 270 s), termasuk test Assessment Developer 1 dengan aturan PTK 2-4 |
| `check-all.ps1 -SkipE2E` | 10/10 lulus (Vitest 66); `sqlc diff` manual exit 0 |
| Playwright penuh tanpa `cv.spec.ts` (DB `ats_e2e` dibuat ulang) | 78 lulus (71 rantai 2-x + 7 spec Assessment) |
| `test-upgrade.ps1 -FromRef origin/main` | Skema 29 ke 35, dirty=false, data utuh (9,8,2,4); DB uji dihapus |

### Operasional

- DB yang pernah menjalankan nomor lama (versi 23 sampai 28 dengan isi 2-x) **wajib dibuat ulang**; `migrate up` tidak akan memperbaikinya. Di laptop Developer 2 hanya `ats_test` dan `ats_e2e` (sudah dibuat ulang); tidak ada `ats_dev`/`ats_demo_dev`.
- `main` lokal yang masih di `99ba892` membuat `test-upgrade -FromRef main` berangkat dari versi 22; pakai `origin/main` atau perbarui `main` dulu.

### Catatan untuk Developer 1

- Nomor migrasi 2-x sekarang `0030` sampai `0035`; berikutnya `0036`. Catatan di `CLAUDE.md` (`main`) bahwa cabang Developer 2 masih memakai `0023` sampai `0028` akan basi setelah merge.
- Event battery memuat fakta kandidat (di atas). Validasi `rule_field_trigger`: field `assessment.*` hanya sah pada pemicu event.
- PTK baru wajib JD, kualifikasi, dan lama kontrak (PKWT); kebutuhan >= 10 butuh level Manajemen. Test Assessment yang ada tetap lulus.
- Riwayat `origin/feat/2-*` ditulis ulang. Salinan lokal lama branch itu disamakan dengan `git fetch origin` lalu `git switch feat/2-x && git reset --hard origin/feat/2-x` (jangan `git pull`: itu menggabungkan riwayat lama dan baru).

### Rollback

Branch tugas (sudah ditimpa di `origin`): ambil hash lama dari bundle cadangan (`git fetch <bundle> 'refs/heads/*:refs/remotes/lama/*'`), lalu `git push --force-with-lease origin <hash lama>:refs/heads/feat/2-x`. Sesudah merge: `git revert -m 1 <merge>` per pekerjaan, mulai dari yang terakhir; migrasi tidak di-rollback (binary lama kompatibel dengan skema baru).

### Belum dikerjakan

- Merge berurutan ke `main` (`--no-ff`, 2-3 sampai 2-8) **sesudah seluruh pekerjaan Developer 2 selesai** (keputusan pemilik 2026-12-02), lalu hapus branch tugas lokal dan remote.
- Pekerjaan Developer 2 berikutnya bertumpuk di atas `feat/2-8-rule-engine`; migrasi berikutnya `0036`. Bila `main` bergerak lagi sebelum merge, rantai disusun ulang dengan cara yang sama.
- Memberi tahu Developer 1 sebelum merge.

---

## Pengerjaan 26: Pekerjaan 2-10 bagian a, hak subjek data, consent log, pembekuan akun (2026-12-02, Claude untuk Developer 2)

_Bagian ini juga menjadi tempat pencatatan 2-10 bagian b sampai e; nomor pengerjaan berikutnya disambung di bawahnya._

### Status

Bagian a selesai dan lulus gerbang, di-commit `2d908bd` dan di-push ke `origin/feat/2-10-privasi-kepatuhan` (di atas `feat/2-8-rule-engine` `56124b9`; persetujuan pemilik 2026-12-02). Bagian b di Pengerjaan 27. Migrasi `0036_hak_subjek_data`; migrasi berikutnya `0037`. Pekerjaan 2-9 belum dikerjakan; urutan 2-10 sebelum 2-9 adalah keputusan pemilik (2026-12-02).

### Rencana 2-10 (satu commit per bagian)

| Bagian | Isi | Migrasi |
|---|---|---|
| a | Permintaan hak subjek data (DSAR), consent log, pembekuan akun (BRD 7.5, UAT-21, K-06) | `0036` |
| b | Koreksi NIK berapproval empat mata (UAT-16, K-06; tertunda dari 2-2) | `0037` |
| c | Status pengiriman email (bounce/complaint/deferred), kirim ulang per kandidat, ringkasan per template (BRD 2.5, K-09) | `0038` |
| d | Talent pool dapat dicari staf + undang melamar; pengumuman dikirim lewat email/WhatsApp (UAT-11/32/34) | `0039` |
| e | SBOM (CycloneDX) dan dokumen kesiapan VAPT (K-27) | tanpa |

### Keputusan desain bagian a

| No | Keputusan | Alasan |
|---|---|---|
| P1 | Permintaan = baris `data_subject_requests` dengan status `submitted -> in_progress -> completed/rejected` (+ `cancelled` oleh kandidat), satu terbuka per jenis (indeks unik parsial) | BRD 7.5 meminta jejak permintaan, verifikasi, respons, hasil dalam satu tempat; indeks unik mencegah dobel klik dan balapan tanpa lock tambahan |
| P2 | Verifikasi portal = sesi akun yang emailnya terverifikasi (`email_unverified` 409); jalur petugas wajib catatan verifikasi dokumen | Pemohon harus terbukti pemilik data; akun tanpa email terverifikasi bisa dibuat siapa saja dengan NIK orang lain |
| P3 | Tenggat `privacy.dsar_due_hours` (bawaan 72, 24..720) lewat registry pengaturan berversi | Nilai hukumnya keputusan Legal; dibekukan per permintaan saat diajukan (`due_at`) agar perubahan pengaturan tidak menggeser tenggat yang sudah berjalan |
| P4 | Penghapusan hanya `fulfilled`, anonimisasi di transaksi yang sama dengan penutupan | Tidak ada status "dipenuhi tapi data masih ada"; gagal (lamaran aktif, legal hold) = 409 dan petugas menolak beralasan |
| P5 | Akses dipenuhi = unduhan mandiri 7 hari (`export_until`), memakai `privacy.Export` yang sama dengan petugas | Salinan tidak dikirim lewat email (lampiran PII); satu sumber isi ekspor |
| P6 | Email penutupan hanya berisi judul + tautan, tanggapan dibaca di portal | Tanggapan bisa memuat data pribadi; email bukan kanal aman |
| P7 | Consent log = `consent_events` append-only untuk pemberitahuan privasi dan WhatsApp, digabung dengan `talent_pool_consents` yang sudah ada (UNION di query) | Tidak memindahkan tabel yang sudah dipakai binary lama; backfill dari audit registrasi dan `whatsapp_opt_in_at` tanpa mengarang persetujuan yang tidak berbukti |
| P8 | Pembekuan = `users.frozen_at` + cabut sesi; login ditolak | K-06 minta akun yang disalahgunakan bisa dihentikan tanpa menghapus data; kolom nullable, binary lama tetap jalan |
| P9 | Batas laju pengajuan dan unduhan 10/menit **per akun**, bukan per IP | Kandidat di pabrik/kantor/lokasi tes berbagi IP NAT; batas per IP 5/menit gagal di test integrasi sendiri |

### Berkas

| Lapisan | Berkas |
|---|---|
| Migrasi | `backend/db/migrations/0036_hak_subjek_data.up.sql` |
| SQL | `backend/db/queries/privacy.sql` -> `db/sqlc/privacy.sql.go` |
| Backend | `internal/privacy/requests.go` (baru), `privacy.go` (anonimisasi menutup permintaan terbuka, mencabut WA), `export.go` (bagian `persetujuan`, `permintaan_data`), `handler.go`; `notify/preferences.go` (consent WA dalam transaksi), `notify/handlers.go` + `templates.go` (template `data_request_closed`); `recruitment/candidates.go` (consent pemberitahuan saat daftar); `settings/handler.go`; `app/router.go` |
| Kontrak | `contracts/openapi.yaml`: 4 endpoint `/me`, 6 endpoint `/admin/privacy`, skema `DataSubjectRequest*`, `ConsentRecord` |
| Frontend | `features/candidate/privacy.tsx` (`/akun/privasi`), `features/backoffice/privacyRequests.tsx` (antrean + detail), `lib/privacyLabels.ts`, tautan di `PublicLayout.tsx` dan bagian Talent pool |
| Tes | `internal/app/data_subject_test.go` (`TestDataSubjectRequests`), `tests/e2e/privacy.spec.ts` (tes kedua) |
| Dokumen | `docs/product/privacy.md`, `modules.md`, `assumptions.md`, `docs/handover/user-guide.md`, `docs/STATUS.md` |

### Verifikasi (dijalankan 2026-12-02)

| Gerbang | Hasil |
|---|---|
| `TestDataSubjectRequests` (DB riil `ats_test`) | Lulus: email belum terverifikasi 409, duplikat 409, validasi 422, consent log 1/2/1 baris, HR berscope unit 403, versi basi 409, batal setelah diproses 409, unduhan 409 -> 200 -> 404 untuk kandidat lain, email `data_request_closed` terkirim, catatan manual tanpa verifikasi 422, tanda terlambat, penghapusan 422/409/ditolak lalu dipenuhi (anonim, uraian `[dihapus]`, permintaan lain ditolak, consent WA dicabut), consent log menolak UPDATE, pembekuan (sesi 401, login ditolak, 409 dua kali, aktif kembali, 409 akun anonim), 9 aksi audit ada |
| `check-all.ps1 -SkipE2E` | 9/10 di putaran pertama (gofmt berkas test); sesudah `gofmt -w`: `gofmt -l` kosong. go vet, go test DB riil, build, typecheck + kontrak, lint, Vitest, build frontend lulus |
| `sqlc diff` (`tools/sqlc/sqlc.exe`) | Bersih |
| Playwright (tanpa cvworker dan `cv.spec.ts`) | 79 lulus (6,2 menit) |
| `test-upgrade.ps1 -FromRef origin/main` | Skema 29 -> 36, data utuh (users, jobs, identities, workflow_versions = 9, 8, 2, 4). Backfill consent di DB itu 0 baris: kandidat seed dibuat tanpa audit registrasi, jadi tidak ada persetujuan yang dikarang |

### Catatan

- Kandidat tanpa bukti registrasi di audit (data seed, impor lama) tampil "Belum pernah disetujui" untuk pemberitahuan privasi. Itu benar secara bukti; bila pelanggan punya bukti di luar sistem, dicatat manual oleh petugas, bukan diisi otomatis.
- Jalur langsung **Anonimkan data** dan **Unduh data (JSON)** di back office tetap ada (penghapusan atas dasar lain, misalnya retensi atau perintah hukum).
- Belum: uji manual UAT-21 oleh pemilik di peramban; teks final versi persetujuan WhatsApp dan tenggat 72 jam menunggu Legal (`assumptions.md`).

---

## Pengerjaan 27: Pekerjaan 2-10 bagian b, koreksi NIK berapproval empat mata (2026-12-02, Claude untuk Developer 2)

### Status

Selesai dan lulus gerbang, di-commit `73b7a15` dan di-push ke `origin/feat/2-10-privasi-kepatuhan` (di atas bagian a `2d908bd`). Migrasi `0037_koreksi_nik`; migrasi berikutnya `0038`. Menutup UAT-16 yang tertunda dari 2-2.

### Keputusan desain

| No | Keputusan | Alasan |
|---|---|---|
| N1 | Koreksi = baris `nik_corrections` `pending -> approved/rejected/cancelled`, satu `pending` per kandidat (indeks unik parsial), `expectedVersion` | Pola sama dengan amandemen PTK dan offer; indeks unik menutup dobel klik tanpa lock tambahan |
| N2 | Empat mata dijaga dua lapis: 409 `same_approver` di handler dan CHECK DB `decided_by <> requested_by` | Test membuktikan UPDATE langsung yang melanggar ditolak database |
| N3 | NIK baru terenkripsi (kunci yang sama dengan `candidate_identities`) hanya selama `pending`; setelah diputus/dibatalkan ciphertext dan blind index dihapus, tersisa 4 digit terakhir lama/baru | Minimisasi: tabel koreksi bukan salinan kedua data identitas. CHECK `nik_corrections_sealed_pending` memaksanya |
| N4 | Snapshot lamaran tidak diubah | Snapshot adalah bukti proses saat melamar; NIK berlaku dibaca dari `candidate_identities` (reveal dan profil) |
| N5 | NIK milik akun lain ditolak `nik_in_use` saat mengajukan **dan** dicek lagi saat menyetujui (plus tangkap unique violation) | Tidak ada merge akun otomatis; dua akun ber-NIK sama = kasus verifikasi identitas manual (`identity_claims`) |
| N6 | Jalur tanpa lamaran `/candidates/{id}/nik-corrections`, hanya scope seluruh organisasi; `application_id`/`unit_id` nullable (CHECK keduanya NULL bersamaan) | Akun yang NIK-nya bentrok saat daftar tidak punya identitas, sehingga apply 409 `identity_pending` dan tidak punya lamaran untuk dijadikan scope. Tanpa unit, hanya pemegang scope organisasi yang wajar memutus |
| N7 | Disetujui = identitas diganti (atau dibuat bila belum ada) berstatus `verified`, klaim terbuka diselesaikan, evaluasi histori ulang (`OpenHistoryReview`) untuk lamaran aktif tanpa kasus bila NIK baru cocok eks-karyawan yang berbeda dari kecocokan lama; ringkasan di `reconciliation` | Koreksi NIK tidak boleh menjadi jalan menghindari pemeriksaan histori eks-karyawan |
| N8 | `identity.correct` bawaan HR Admin (per unit); `identity.correct_approve` bawaan hanya Super Admin (trigger 0015), pelanggan memberikannya lewat peran kustom HR Manager | Sama dengan pola `hris.approve` dan `history.review_restricted` |
| N9 | Email `nik_corrected` tanpa nilai NIK; audit `identity.correction_*` tanpa nilai NIK, hanya id koreksi, id lamaran, rekonsiliasi | Email dan audit bukan kanal untuk identifier pribadi |
| N10 | Anonimisasi membatalkan koreksi menunggu dan mengosongkan alasan, bukti, 4 digit | Alasan dan bukti bisa memuat data pribadi |

### Berkas

| Lapisan | Berkas |
|---|---|
| Migrasi | `backend/db/migrations/0037_koreksi_nik.up.sql` |
| SQL | `backend/db/queries/nik_corrections.sql` -> `db/sqlc/nik_corrections.sql.go`; `sqlc.yaml` (`json:"-"` untuk lima kolom rahasia) |
| Backend | `internal/recruitment/nikcorrection.go` (baru), `approvals.go` (item antrean `nik_correction`), `auth/authz.go` (dua izin), `app/seed.go`, `app/router.go`, `notify/handlers.go` + `templates.go` (`nik_corrected`), `privacy/privacy.go` (anonimisasi) |
| Kontrak | `contracts/openapi.yaml`: 7 operasi, skema `NikCorrection*`, `NikReconciliation`, `NikQueueDetail`, `kind: nik_correction` |
| Frontend | `features/backoffice/nikCorrections.tsx` (baru, dipakai detail lamaran dan detail kandidat di Privasi data), `approvals.tsx` (`NikDecision`) |
| Tes | `internal/app/nik_correction_test.go` (`TestNikCorrectionFourEyes`), `tests/e2e/nik-correction.spec.ts` |
| Dokumen | `docs/product/privacy.md`, `modules.md`, `assumptions.md`, `authorization.md`, `docs/architecture/erd.md`, `docs/handover/user-guide.md`, `admin-manual.md`, `docs/STATUS.md` |

### Verifikasi (dijalankan 2026-12-02)

| Gerbang | Hasil |
|---|---|
| `TestNikCorrectionFourEyes` (DB riil `ats_test`) | Lulus: recruiter 403; validasi NIK/alasan/bukti 422; NIK sama 422; NIK akun lain 409; pending ganda 409; item hanya di antrean pemutus yang sah (bukan pengaju, bukan HR berscope unit); HR memutus 403; versi basi 409; tolak tanpa catatan 422; setuju -> identitas `5199` `verified`, snapshot tetap `5101`, reveal NIK baru, kolom rahasia baris koreksi kosong, email `nik_corrected` terkirim; putus dua kali 409; pengaju memutus 409 `same_approver`; UPDATE langsung melanggar CHECK; rekonsiliasi eks-karyawan membuka Need Review (1 dari 1 lamaran); akun klaim (apply 409 `identity_pending`) dikoreksi lewat jalur kandidat, HR berscope unit 404, disetujui peran kustom HR Manager, klaim selesai, lalu bisa melamar; anonimisasi mengosongkan baris koreksi; audit tanpa nilai NIK |
| `check-all.ps1 -SkipE2E` | 10/10 lulus (sqlc diff dijalankan terpisah) |
| `sqlc diff` (`tools/sqlc/sqlc.exe`) | Bersih |
| Playwright (tanpa cvworker dan `cv.spec.ts`) | 80 lulus (5,9 menit), termasuk `nik-correction.spec.ts` |
| `test-upgrade.ps1 -FromRef origin/main` | 29 ke 37, data utuh (users, jobs, identities, workflow_versions = 9, 8, 2, 4) |

### Catatan

- Kandidat tidak dapat mengajukan koreksi NIK sendiri dari portal (BRD: koreksi NIK lewat petugas sesudah memeriksa dokumen asli). Permintaan koreksi dari portal (bagian a) tetap jalan masuknya; petugas lalu mengajukan koreksi NIK dari detail lamaran.
- Belum: uji manual UAT-16 oleh pemilik di peramban; siapa pemutus di pelanggan (Super Admin atau peran kustom HR Manager) dicatat di `assumptions.md`.

---

## Pengerjaan 28: Pekerjaan 2-10 bagian c, status penyedia email, kirim ulang, ringkasan per template (2026-12-02, Claude untuk Developer 2)

### Status

Selesai dan lulus gerbang, di-commit `e55b33f` dan di-push ke `origin/feat/2-10-privasi-kepatuhan` (di atas bagian b `73b7a15`). Migrasi `0038_status_email`; migrasi berikutnya `0039`. Menutup BRD 2.5 (status delivery, retry per kandidat), K-02 (kirim ulang per kandidat), K-09 (laporan delivery/bounce/complaint), UAT-11 (status tampak, retry berfungsi, histori tercatat).

### Keputusan desain

| No | Keputusan | Alasan |
|---|---|---|
| C1 | `status` (hasil kirim ATS) dipisah dari `provider_status` (laporan penyedia), kolom baru nullable | Expand-only; binary lama tetap membaca `status` yang sama dan logika dedup/ambigu worker tidak berubah |
| C2 | `provider_status` hanya naik peringkat (deferred < delivered < bounced < complaint), rincian di `email_delivery_events` append-only dengan dedup `external_id` | Webhook datang tidak berurutan dan bisa dikirim ulang penyedia; histori UAT-11 lengkap |
| C3 | Webhook memakai `integration_clients` + kolom `purpose` dan prefiks token `atse_` | Tanpa rahasia baru di `.env`; token HRIS (berisi akses PII) tidak bisa mengirim event email dan sebaliknya; binary lama (rollback) hanya menerima `atsh_` sehingga token email tidak pernah membuka API HRIS |
| C4 | Format event umum; adaptor format asli penyedia dibuat saat penyedia dipilih | Penyedia belum diputuskan pelanggan; pemetaan awal SES/Mailgun/Brevo di `docs/operations/email-deliverability.md`, ditandai wajib dicek ulang |
| C5 | Kode bounce hanya disimpan bila berpola tanpa spasi dan `@`; dari teks diagnostik hanya kode SMTP diperluas | Teks diagnostik penyedia memuat alamat email penerima; tabel event append-only tidak boleh menyimpan PII yang tidak bisa dianonimkan |
| C6 | Catat status manual (Super Admin) | Instalasi SMTP biasa tidak punya webhook; bounce datang sebagai DSN ke kotak pengirim |
| C7 | Kirim ulang = event outbox `notify.resend`, worker menjalankan ulang handler event asal dengan ID baru dan penanda konteks sehingga hanya template itu yang dikirim; inbox dan WhatsApp tidak digandakan; alamat = email akun saat ini; baris baru `resend_of`/`resent_by` | Tidak menyimpan isi email (bisa memuat tautan/data pribadi); satu jalur render; dedup `processed_events` tetap berlaku |
| C8 | Ditolak: template tautan sekali pakai, `pending`, kirim ulang sudah diantre, `complaint`, akun anonim | Tautan lama sudah tidak berlaku; mengirim ke pelapor spam merusak reputasi domain |
| C9 | `deliveries.resend` (HR Admin per unit) untuk email kandidat dari detail lamaran; Komunikasi (`settings.manage`) untuk semua | "Retry per kandidat" BRD 2.5 dikerjakan HR, bukan hanya Super Admin |
| C10 | Ringkasan per template + kanal dengan periode 7/30/90 hari (`days` 1..365) | K-09 meminta laporan delivery/bounce/complaint terukur per batch |

### Berkas

| Lapisan | Berkas |
|---|---|
| Migrasi | `backend/db/migrations/0038_status_email.up.sql` |
| SQL | `backend/db/queries/email_status.sql` (baru), `hris.sql` (daftar klien per tujuan) |
| Backend | `internal/notify/status.go` (baru: event penyedia, kirim ulang, nama template), `notify/handlers.go` (topik `notify.resend`, penanda konteks), `recruitment/email_status.go` (baru: webhook, riwayat + kirim ulang per lamaran), `recruitment/hris_integration.go` (klien per tujuan, `EmailEventsAuth`), `settings/email_status.go` (baru: ringkasan, rincian, catat manual, kirim ulang), `auth/authz.go`, `app/seed.go`, `app/router.go` |
| Kontrak | `contracts/openapi.yaml`: 9 operasi, skema `CandidateDelivery`, `DeliverySummaryItem`, `DeliveryEvent`, skema keamanan `emailEventsToken`/`emailEventsBasic` |
| Frontend | `features/backoffice/deliveries.tsx` (baru), `admin.tsx` (Komunikasi), `applications.tsx`, `hris.tsx` (`ClientsSection` berparameter, dipakai ulang) |
| Tes | `internal/app/email_status_test.go` (`TestEmailDeliveryStatusAndResend`), `tests/e2e/email-status.spec.ts` |
| Dokumen | `docs/operations/email-deliverability.md` (baru), `docs/product/modules.md`, `assumptions.md`, `authorization.md`, `docs/architecture/erd.md`, `docs/handover/user-guide.md`, `admin-manual.md`, `docs/STATUS.md` |

### Verifikasi (dijalankan 2026-12-02)

| Gerbang | Hasil |
|---|---|
| `TestEmailDeliveryStatusAndResend` (DB riil `ats_test`) | Lulus: HR membuat token 403; token HRIS ke webhook 401 dan token email ke API HRIS 401; tanpa token 401; satu event tidak sah = 422 tanpa baris tercatat; delivered diterima; Basic auth; deferred terlambat tidak menurunkan status; duplikat dan `messageId` asing dihitung; bounce dari teks diagnostik tersimpan `5.1.1` tanpa alamat; riwayat email tanpa alamat, `canResend` HR true/recruiter false; recruiter kirim ulang 403; template verifikasi 409; email kandidat lain lewat lamaran ini 404; kirim ulang 202, ganda 409, sesudah worker baris baru `sent` ke alamat saat ini tanpa inbox ganda; kirim ulang dari baris kirim ulang merender event asal; catat manual HR 403, kode berisi spasi/@ 422, complaint menghentikan kirim ulang (409); rincian 4 event; ringkasan per template; UPDATE event ditolak; audit ada. `TestHRIS*` tetap lulus |
| `check-all.ps1 -SkipE2E` | 10/10 lulus (sqlc diff dijalankan terpisah) |
| `sqlc diff` (`tools/sqlc/sqlc.exe`) | Bersih |
| Playwright (tanpa cvworker dan `cv.spec.ts`) | 81 lulus (6,3 menit), termasuk `email-status.spec.ts` (token dibuat lewat UI, webhook bounce, status tampil di Komunikasi dan detail lamaran, HR kirim ulang) dan `hris.spec.ts` (komponen token dipakai ulang) |
| `test-upgrade.ps1 -FromRef origin/main` | 29 ke 38, data utuh (users, jobs, identities, workflow_versions = 9, 8, 2, 4) |

### Catatan

- Adaptor format asli penyedia belum dibuat (penyedia belum dipilih). Sampai itu, webhook butuh relay kecil yang memetakan format penyedia ke format umum; pemetaan awal di dokumen operasional.
- Fallback SMS/WhatsApp untuk pengingat H-1 (K-02) tetap opsional dan di luar bagian ini; WhatsApp yang ada tidak dikirim ulang dari tombol ini.
- Belum: uji manual UAT-11 oleh pemilik dengan penyedia nyata; SPF/DKIM/DMARC dikerjakan TI pelanggan.

---

## Pengerjaan 29: Pekerjaan 2-10 bagian d, talent pool untuk staf dan pengumuman lewat email/WhatsApp (2026-12-02, Claude untuk Developer 2)

### Status

Selesai dan lulus gerbang, di-commit `2df792c` dan di-push ke `origin/feat/2-10-privasi-kepatuhan` (di atas bagian c `e55b33f`). Migrasi `0039_talent_pool_pengumuman`; migrasi berikutnya `0040`. Menutup sisa BRD 7.5 dan UAT-23 (talent pool dapat dimanfaatkan, tetap atas persetujuan terpisah) dan BRD 2.1/2.5 (pengumuman dikirim lewat email sebagai kanal utama).

### Keputusan desain

| No | Keputusan | Alasan |
|---|---|---|
| D1 | Daftar talent pool terlihat oleh `talentpool.use` berscope apa pun; undangan hanya ke lowongan dalam scope | Teks persetujuan `2026-11-v1` menyebut "tim rekrutmen organisasi ini", jadi pool adalah objek tingkat organisasi; lowongan tetap dijaga scope |
| D2 | Data tampil minimal (nama, kota, jenjang, ringkasan lamaran), tanpa NIK/email/telepon; kontak hanya lewat undangan sistem | Minimisasi data; undangan tercatat dan email berasal dari alamat akun |
| D3 | `talentpool.use` untuk HR Admin dan Recruiter | Recruiter yang paling sering mencari kandidat; pelanggan dapat mencabutnya dari peran |
| D4 | Pencarian diaudit (filter + jumlah hasil, tanpa nama), undangan diaudit | Akses ke data pribadi dapat ditelusuri tanpa menulis data pribadi ke audit |
| D5 | Persetujuan, lowongan, dan status akun diperiksa ulang di worker sebelum kirim | Mencabut persetujuan atau menutup lowongan sesudah undangan diantre tidak menghasilkan pesan |
| D6 | Satu undangan per kandidat per lowongan (`UNIQUE`), append-only | Mencegah spam ke kandidat; bukti kontak tidak dapat diubah |
| D7 | Pengumuman dikirim hanya ke kandidat dengan lamaran **berjalan** pada sasaran, dipilih saat terbit (`notify`), sekali | Mengirim ke semua akun terdaftar butuh persetujuan pemasaran terpisah; hubungan lamaran yang berjalan adalah dasar pemrosesan yang jelas |
| D8 | Satu event outbox per penerima lewat satu `INSERT ... SELECT` di transaksi terbit, `available_at = max(now, visible_from)` | Atomik dengan terbit; retry dan dedup per penerima memakai jalur worker yang ada; pengumuman terjadwal tidak terkirim lebih awal |
| D9 | Worker melewati pengumuman yang ditarik/kedaluwarsa | Penarikan menghentikan pesan yang belum terkirim; email yang sudah terkirim tidak dapat ditarik (dinyatakan di UI) |
| D10 | Template `announcement` memakai placeholder baru `{{isi}}`; WhatsApp hanya ringkas + tautan | Isi panjang tidak cocok untuk WhatsApp; teks tetap polos |

### Berkas

| Lapisan | Berkas |
|---|---|
| Migrasi | `backend/db/migrations/0039_talent_pool_pengumuman.up.sql` |
| SQL | `backend/db/queries/talentpool_staff.sql` (baru) |
| Backend | `internal/recruitment/talentpool_staff.go` (baru), `recruitment/announcements.go` (`notify` saat terbit), `internal/notify/broadcast.go` (baru), `notify/handlers.go` (template, `candidateNotice`), `notify/whatsapp.go`, `notify/templates.go`, `auth/authz.go`, `app/seed.go`, `app/router.go` |
| Kontrak | `contracts/openapi.yaml`: 2 operasi baru, `notify` pada terbit, skema `TalentPoolMember`, `TalentPoolInvitation`, `Announcement.notifiedAt/notifiedCount` |
| Frontend | `features/backoffice/talentPool.tsx` (baru), `announcements.tsx` (dialog terbit), `routes.tsx` (menu Talent pool) |
| Tes | `internal/app/talentpool_broadcast_test.go` (`TestTalentPoolStaffSearchAndInvite`, `TestAnnouncementEmailBroadcast`), `tests/e2e/talent-pool.spec.ts`, `announcement.spec.ts` (dialog terbit) |
| Dokumen | `docs/product/modules.md`, `assumptions.md`, `authorization.md`, `privacy.md`, `docs/architecture/erd.md`, `docs/handover/user-guide.md`, `docs/STATUS.md` |

### Verifikasi (dijalankan 2026-12-02)

| Gerbang | Hasil |
|---|---|
| `TestTalentPoolStaffSearchAndInvite` (DB riil `ats_test`) | Lulus: examiner dan kandidat 403; anggota = opt-in terakhir (yang mencabut dan yang tidak pernah setuju tidak tampil); hasil tanpa email/NIK/telepon; lamaran terakhir dan jenjang benar; filter track, jenjang, kata kunci; `%` diperlakukan harfiah; validasi track/jenjang 422; undangan ke lowongan unit lain 422, lowongan ditutup 409 `job_not_open`, sudah melamar 409, bukan anggota 404, ganda 409; recruiter TI hanya ke lowongannya; persetujuan dicabut sebelum worker = undangan tidak terkirim; email + inbox undangan; `invitedJobIds`; audit cari dan undang; UPDATE undangan ditolak |
| `TestAnnouncementEmailBroadcast` | Lulus: sasaran lowongan hanya pelamar aktif (yang menarik lamaran dan pelamar lowongan lain tidak), `notifiedCount` = jumlah pelamar aktif, inbox memuat isi; sasaran track; tanpa `notify` tidak diantre; terjadwal tertahan sampai waktu tampil; ditarik sebelum worker tidak terkirim; audit memuat jumlah penerima |
| Test lama pengumuman/talent pool/status email | `TestAnnouncementValidationAndAccess`, `TestAnnouncementVisibility`, `TestTalentPoolConsent`, `TestEmailDeliveryStatusAndResend` tetap lulus |
| `check-all.ps1 -SkipE2E` | 10/10 lulus (2026-12-03, run ulang); run pertama gagal di TestDefaultTemplatesValid karena SampleVars belum memuat placeholder isi, sudah diperbaiki |
| `sqlc diff` (`tools/sqlc/sqlc.exe`) | Bersih |
| Playwright (tanpa cvworker dan `cv.spec.ts`) | 82 lulus (6,4 menit), termasuk `talent-pool.spec.ts` (cari, undang, email undangan terkirim; pengumuman lowongan dengan kirim email sampai ke pelamar) |
| `test-upgrade.ps1 -FromRef origin/main` | 29 ke 39, data utuh (users, jobs, identities, workflow_versions = 9, 8, 2, 4) |

### Catatan

- Email yang sudah terkirim tidak dapat ditarik; penarikan hanya menghentikan pesan yang belum terkirim.
- Pengumuman ke seluruh akun terdaftar (bukan pelamar aktif) sengaja tidak disediakan; butuh dasar persetujuan pemasaran yang diputuskan pelanggan.
- Belum: uji manual UAT-23 oleh pemilik; masa simpan data talent pool menunggu keputusan pelanggan (`privacy.md`).

---

## Pengerjaan 30: Pekerjaan 2-10 bagian e, SBOM CycloneDX, pindai kerentanan dan rahasia, paket kesiapan VAPT (2026-12-03, Claude untuk Developer 2)

### Status

Selesai dan lulus gerbang di lokal, branch `feat/2-10-privasi-kepatuhan` di atas bagian d (`2df792c`), commit `fe37138`, di-push 2026-12-03. Tanpa migrasi; migrasi berikutnya tetap `0040`. Bagian terakhir Pekerjaan 2-10. Menutup BRD 7.3 (dependency scanning, secret management, patching, kesiapan VAPT), K-29 (SBOM), K-30 (kriteria VAPT dan defect closure), K-31 (pengungkapan seluruh komponen dan lisensi).

### Keputusan desain

| No | Keputusan | Alasan |
|---|---|---|
| E1 | SBOM CycloneDX 1.5 dibuat oleh `ops/tools/dependency-inventory.mjs` yang sudah ada, dari daftar komponen yang sama dengan `dependencies.md` | Satu sumber, Markdown dan SBOM tidak bisa berbeda; tanpa biner tambahan (`syft`, `cyclonedx-gomod`) yang harus diunduh dan dipelihara |
| E2 | Komponen Go = `go list -deps` target linux/amd64 dengan CGO mati (sama dengan `build-release.sh`), termasuk `std`; hash dari `go.sum` (h1), hash npm dari `integrity` lockfile | SBOM menggambarkan yang benar-benar terhubung ke artefak rilis, bukan seluruh grafik modul |
| E3 | Setiap tarball rilis memuat `sbom.cdx.json` miliknya (`build-release.sh`); salinan di `docs/handover/` adalah potret saat serah terima | Pelanggan dan penguji VAPT menerima SBOM yang cocok dengan biner yang dijalankan |
| E4 | Pemindai rahasia sendiri (`ops/tools/secret-scan.mjs`, 13 pola berkeyakinan tinggi, `--history`, `--self-test`) dipasang di `check-all.ps1` | `gitleaks` tidak ada di mesin ini; pola sempit tanpa positif palsu lebih berguna sebagai gerbang daripada pola umum yang bising. Keluaran hanya lokasi + panjang + 8 hex SHA-256, nilai tidak pernah tercetak |
| E5 | DSN ke database lokal sekali pakai (`localhost`, nama berakhiran `_test/_e2e/_load/_dev`) = peringatan, bukan gagal | Rahasia dev yang tidak berlaku di server mana pun, berkasnya milik Developer 1; tetap terlihat dan masuk register (INT-10) |
| E6 | Semua kerentanan Go yang terjangkau dan semua temuan npm produksi ditutup sekarang dengan versi perbaikan minimum: `toolchain go1.26.11` (tetap seri 1.26), pgx v5.9.2, x/net v0.62.0 (ikut x/crypto v0.58.0), react-router 7.18.7 | K-30: Critical/High wajib ditutup sebelum go-live; kenaikan patch/minor dibuktikan gerbang penuh. `go get` per modul, bukan `go mod tidy` (mengubah `asynq // indirect`) |
| E7 | Alat pengembangan: yang bisa diperbaiki dalam seri yang sama dinaikkan (vite 6.4.6, vitest 3.2.7, `npm audit fix` untuk cross-spawn); yang butuh major (vitest 5, Playwright 1.65, Tailwind/tar, typescript-eslint) masuk register INT-06 sampai INT-08 dengan target sebelum go-live | Tidak ikut artefak rilis; mengubah alat bersama tanpa kesepakatan Developer 1 berisiko memecah E2E/Vitest kedua developer |
| E8 | `govulncheck` dan `npm audit` tidak dimasukkan ke `check-all.ps1`, tetapi wajib sebelum setiap rilis dan sebelum VAPT (kriteria masuk) | Keduanya butuh internet dan hasilnya berubah setiap hari mengikuti basis data kerentanan; check-all harus deterministik dan bisa offline |
| E9 | Inventaris memuat komponen yang dipasang terpisah (PostgreSQL, Nginx, Valkey/Redis, ClamAV, Poppler, Tesseract, LibreOffice, Ollama, SMTP, WhatsApp) | K-31 meminta seluruh runtime/service diungkap. Redis 8 (dipakai skrip dev) berlisensi RSALv2/SSPLv1/AGPLv3; disarankan Valkey (BSD-3-Clause) untuk produksi, diserahkan ke Legal |

### Berkas

| Lapisan | Berkas |
|---|---|
| Alat | `ops/tools/dependency-inventory.mjs` (SBOM + komponen eksternal), `ops/tools/secret-scan.mjs` (baru) |
| Gerbang dan rilis | `ops/windows/check-all.ps1` (pindai rahasia), `ops/linux/build-release.sh` (SBOM di tarball) |
| Dependency | `backend/go.mod`, `backend/go.sum`, `frontend/package.json`, `frontend/package-lock.json` |
| Dokumen | `docs/handover/vapt-readiness.md` (ditulis ulang: aturan main, lingkup termasuk API bertoken, akun uji seed, checklist 2-x, kriteria masuk/keluar K-30, target perbaikan per severity, register, pindai internal, cara mengulang), `docs/handover/sbom.cdx.json` (baru), `docs/handover/dependencies.md` (dibangkitkan ulang), `known-issues.md`, `handover.md`, `docs/security/asvs-mapping.md` (A06), `docs/operations/windows-dev.md`, `README.md`, `docs/PEMBAGIAN-KERJA-2.md`, `docs/STATUS.md` |

### Verifikasi (dijalankan 2026-12-03)

| Gerbang | Hasil |
|---|---|
| `govulncheck` v1.10.0 (DB 2026-11-24), GOOS=linux dan windows | Sebelum: 34 kerentanan terjangkau (33 melibatkan stdlib go1.26.0, 7 x/net, 1 pgx). Sesudah: 0 terjangkau, 0 di paket yang diimpor, 1 di modul yang tidak diimpor (x/crypto GO-2026-5932, perbaikan belum dirilis) |
| `npm audit --omit=dev` | Sebelum 1 High (react-router), sesudah 0 |
| `npm audit` (semua) | 16 menjadi 13 (2 Critical, 3 High, 8 Moderate), seluruhnya alat pengembangan, ditriase INT-06 sampai INT-08 |
| `secret-scan.mjs --self-test` | Lulus: 13 aturan terdeteksi, 6 placeholder diabaikan, DSN lokal = peringatan |
| `secret-scan.mjs` dan `--history` (82 commit, semua ref) | Bersih; 3 peringatan DSN lokal (INT-10). Dua temuan awal adalah placeholder (`user:pass` di komentar, `sandi-aplikasi-16-karakter` di panduan; dicocokkan lewat hash, nilai tidak dicetak) |
| SBOM | 91 komponen (Go 42 termasuk `std` go1.26.11, npm 49), semua berlisensi SPDX, 90 berhash; mode `--sbom` untuk rilis tidak menyentuh dokumen |
| Frontend sesudah kenaikan | typecheck, lint, Vitest 66/66, build lulus |
| `check-all.ps1 -SkipE2E` (termasuk pindai rahasia) | 11/11 lulus (termasuk pindai rahasia) |
| `sqlc diff` (`tools/sqlc/sqlc.exe`) | Bersih |
| Playwright (tanpa cvworker dan `cv.spec.ts`) | 82 lulus (6,3 menit; run pertama 81 lulus + 1 gagal: test pertama suite, admin.spec.ts, email verifikasi melewati batas tunggu 15 detik saat stack baru menyala; spec itu diulang sendiri 3 kali lulus, lalu suite penuh diulang dan lulus semua) dengan pgx v5.9.2, go1.26.11, react-router 7.18.7 |
| `test-upgrade.ps1 -FromRef origin/main` | 29 ke 39, data utuh (users, jobs, identities, workflow_versions = 9, 8, 2, 4) |

### Untuk Developer 1

- `backend/go.mod` kini memuat `toolchain go1.26.11`: build pertama mengunduh toolchain itu otomatis (sekitar 70 MB); mesin tanpa internet memasang go1.26.11 langsung.
- `react-router` 7.18.7, `vite` 6.4.6, `vitest` 3.2.7 berlaku juga untuk modul ujian; seluruh spec ujian ada di Playwright penuh yang lulus.
- Usulan paket pembaruan alat pengembangan bersama sebelum go-live (INT-06 sampai INT-08): vitest 5, Playwright 1.65 (unduh ulang browser), Tailwind 4 terbaru, typescript-eslint 8.74. Juga INT-10: nilai bawaan DSN di `frontend/playwright.config.ts` dan `tests/load/run-load.ps1` diganti variabel wajib. Keduanya menunggu kesepakatan karena mengubah alur kerja bersama.

### Catatan

- SBOM belum divalidasi dengan validator skema resmi CycloneDX (tidak terpasang); skrip memeriksa struktur minimal (purl unik dan berformat, versi terisi). Validasi resmi: `cyclonedx validate --input-file sbom.cdx.json` di mesin pelanggan.
- Hasil pindai kerentanan berlaku untuk tanggal pindai; pindai diulang tiap rilis (`vapt-readiness.md` bagian 9).
- Belum: VAPT oleh pihak ketiga (butuh staging, Pekerjaan 2-1).

---

## Pengerjaan 31: Pekerjaan 2-9, track sebagai master data yang dapat ditambah admin (2026-12-03, Claude untuk Developer 2)

### Status

Selesai dan lulus gerbang di lokal, branch `feat/2-9-track-master-data` di atas 2-10 bagian e (`fe37138`), commit `17116ed`, di-push 2026-12-03; sesudah penyusunan ulang Pengerjaan 32 menjadi `b328f89`. Migrasi `0040_track_master`; migrasi berikutnya `0041`. Menutup BRD Bab 3 ("Track: jenis jalur rekrutmen, minimal OPERATOR, STAFF/PROFESSIONAL, dan MT_S1_D4"): daftar track kini dapat ditambah admin tanpa rilis.

### Rencana perubahan bentuk data (untuk Developer 1, sebelum merge)

| Sebelum | Sesudah (0040) | Dampak ke kode lain |
|---|---|---|
| CHECK `track IN ('OPERATOR','STAFF','MT_S1_D4')` di `requisitions`, `job_openings`, `workflows`, `announcements.target_track`, `former_employees.affected_track` | Tabel `tracks` (PK `(org_id, code)`) + FK komposit `(org_id, kolom) -> tracks` (`NOT VALID` lalu `VALIDATE`). Tiga kode lama diisi untuk setiap organisasi; organisasi baru mendapatkannya lewat trigger | `job_openings.track` dapat berisi kode baru (mis. `SUPERVISOR`). Kode yang membaca track lowongan untuk ujian harus menerima kode di luar tiga nilai |
| Aturan MT di kode (`track == "MT_S1_D4"`) | Atribut `tracks.min_education` dan `tracks.requires_track_workflow` (MT: `S1_D4`, `true`) | Perilaku tiga track bawaan sama persis (test lama lulus tanpa diubah, kecuali dua unit test yang memakai kode berformat sah sebagai contoh "tidak dikenal") |
| Label program offer di peta kode | `tracks.program_label` lewat `OfferContext` | Tidak ada |
| Pengaturan `history.cooldown_months.<TRACK>`, `ai.enabled.psikotes.<TRACK>` statis untuk tiga track | Kunci dibangkitkan per track master (termasuk nonaktif). Nilai lama tetap terbaca | `exam/ai.go` tetap membaca `ai.enabled.psikotes.<track>`; untuk track baru kuncinya kini ada dan bawaan mati |
| Field rule `job.track` dengan Values tetap | Values kosong di katalog statis (validasi = pola kode); `GET /workflows/{id}` mengisi pilihan dari master | Rule lama dengan tiga kode tetap sah |
| `assessment_batteries.track` CHECK tiga nilai | **Tidak diubah** (wilayah Developer 1) | Battery tidak dapat diberi label track tambahan; battery tanpa track tetap dipakai. Bila Developer 1 ingin label track tambahan: ganti CHECK dengan FK yang sama di migrasi berikutnya dan validasi `exam/battery.go:209` lewat master |

Rollback: binary sebelum 0040 tetap berjalan di skema 0040 selama tidak ada track tambahan yang dipakai (tiga kode lama tetap ada, kolom tidak berubah). Bila track tambahan sudah dipakai, binary lama menolak kode itu di validasi aplikasi, tetapi data tetap utuh.

### Keputusan desain

| No | Keputusan | Alasan |
|---|---|---|
| T1 | Tabel `tracks` per organisasi dengan PK komposit, FK komposit di tabel pemakai | Pola yang sama dengan `job_openings_requisition_track_fk`; DB menjadi penjaga terakhir untuk kode di luar master |
| T2 | Kode tidak dapat diubah, track tidak dapat dihapus, hanya nonaktif | Kode tersimpan di data bukti (snapshot, audit, `transition_history`); mengubah atau menghapus akan memutus histori |
| T3 | Aturan MT menjadi atribut (`min_education`, `requires_track_workflow`), bukan tabel aturan umum | KISS: hanya dua aturan yang memang bergantung pada track; aturan lain lewat rule engine workflow (2-8) |
| T4 | `requires_track_workflow` hanya dapat dinyalakan bila sudah ada workflow khusus track itu | Workflow ber-track saat ini hanya dari seed; tanpa penjaga ini lowongan track tersebut tidak akan pernah dapat dibuat |
| T5 | Track nonaktif: ditolak untuk data baru (PTK, lowongan, pengumuman, template kontrak, tugas onboarding) dan saat terbit (409 `track_inactive`); diterima filter, laporan, data histori eks-karyawan | Menutup jalur baru tanpa merusak lowongan tayang, lamaran, dan laporan lama |
| T6 | Validasi murni (`jobReq.validate`, `validateFormer`, `validateContractTemplate`, `normalize`) hanya memeriksa pola kode; keberadaan di master diperiksa handler (`trackOK`) | Fungsi murni tetap tanpa DB dan teruji unit; satu pola kode di `platform.TrackCodePattern` (sama dengan CHECK) |
| T7 | `GET /tracks` publik memuat track nonaktif dengan flag `active` | Portal dan back office butuh label untuk data lama; tidak ada data pribadi |
| T8 | Izin `settings.manage` (tanpa izin baru) | Track adalah master data organisasi seperti unit/lokasi yang sudah di bawah izin ini; menghindari migrasi izin dan perubahan matriks peran |
| T9 | Frontend: hook `useTracks()` dengan cache modul satu permintaan per muat halaman, dimuat ulang setelah admin menyimpan; `trackLabel` statis tetap ada sebagai cadangan dan untuk halaman modul ujian | Satu sumber label; halaman Developer 1 (`battery.tsx`, `testsReport.tsx`) tidak disentuh |
| T10 | Laporan hasil tes (`reporting/tests.go`, Developer 1) tetap memakai tiga track | Filter laporan itu terkait battery yang tetap tiga track |

### Berkas

| Lapisan | Berkas |
|---|---|
| Migrasi dan query | `backend/db/migrations/0040_track_master.up.sql`, `backend/db/queries/tracks.sql` (baru), `backend/db/queries/offers.sql` (`track_program_label`), hasil sqlc |
| Backend | `internal/platform/tracks.go` (pola kode + `TrackCodes`), `internal/recruitment/tracks.go` (`trackOK`, `formerTrackKnown`), `internal/settings/tracks.go` (API publik dan admin), `recruitment/{requisitions,jobs,announcements,applications,talentpool_staff,historyhandlers,offers,onboarding}.go`, `reporting/mpp.go`, `workflow/{rules,handler}.go`, `settings/handler.go` (kunci per track), `app/router.go` |
| Kontrak | `contracts/openapi.yaml`: `Track` jadi pola, skema `TrackPublic/TrackRecord/TrackAdmin/TrackInput`, `GET /tracks`, `GET|POST /admin/tracks`, `PUT /admin/tracks/{code}` |
| Frontend | `src/lib/tracks.ts` (baru), `features/backoffice/tracks.tsx` (baru, `/staf/track`), pemakai label/pilihan track di back office dan portal |
| Tes | `internal/app/track_master_test.go` (baru, 4 test), `tests/e2e/track-master.spec.ts` (baru) |
| Dokumen | `erd.md` (0040), `modules.md`, `authorization.md`, `assumptions.md`, `admin-manual.md`, `known-issues.md`, `PEMBAGIAN-KERJA-2.md`, `STATUS.md` |

### Verifikasi (dijalankan 2026-12-03)

| Gerbang | Hasil |
|---|---|
| Test integrasi baru (`TestTrackMasterDefaults`, `TestTrackMasterAdminCRUD`, `TestTrackMasterNewTrackUsable`, `TestTrackMasterMTRuleFromAttributes`) + test track lama (`TestTrackValidation`, `TestJobWorkflowMatchesTrack`, `TestPublishRequiresApprovedRequisition`) | 7 lulus |
| `go test ./... -count=1 -p 1` (PostgreSQL riil `ats_test`) | Semua paket lulus (`internal/app` 300 detik) |
| `check-all.ps1 -SkipE2E` | 11/11 lulus (pindai rahasia, gofmt, vet, go test, build backend, typecheck + kontrak, lint, Vitest 66/66, build frontend); `sqlc diff` dilewati skrip karena sqlc tidak di PATH |
| `tools/sqlc/sqlc.exe diff` | Bersih |
| Playwright (tanpa cvworker dan `cv.spec.ts`) | 83 lulus (6,3 menit), termasuk `track-master.spec.ts` baru |
| `test-upgrade.ps1 -FromRef origin/main` | 29 ke 40, data utuh (users, jobs, identities, workflow_versions = 9, 8, 2, 4); FK baru tervalidasi atas data seed lama |
| Sesudah gerbang: hapus helper `platform.TrackChoiceMsg` yang tidak terpakai | build, vet, unit `platform`/`recruitment`/`workflow` lulus |

### Untuk Developer 1

- Sesudah merge, `job_openings.track` dapat berisi kode selain tiga kode lama. Kode ujian yang mencocokkan track lowongan (battery, AI interpretasi, laporan hasil tes) tetap benar untuk tiga track lama; untuk track tambahan battery dibuat tanpa label track dan pengaturan AI-nya `ai.enabled.psikotes.<KODE>` (bawaan mati).
- `assessment_batteries.track`, `exam/battery.go:209`, `frontend/src/features/backoffice/battery.tsx`, `reporting/tests.go` tidak diubah. Bila ingin track tambahan di battery: satu migrasi (ganti CHECK dengan FK `(org_id, track) -> tracks(org_id, code)`, `NOT VALID` lalu `VALIDATE`), validasi lewat master (`platform.TrackCodes`), dan label dari `useTracks()`.
- `trackLabel` di `frontend/src/lib/format.ts` tetap ada (cadangan dan dipakai `testsReport.tsx`).

### Catatan

- Belum ada API membuat workflow baru, jadi track tambahan belum dapat diberi workflow khusus (tercatat di `known-issues.md`).
- Label nilai rule (`frontend/src/features/backoffice/rules.tsx`) menampilkan kode mentah untuk track tambahan pada pesan syarat gagal.

---

## Pengerjaan 32: Rantai pekerjaan 2-x disusun ulang di atas `main` `117f3cc` (perbaikan formulir lowongan dan bank soal Developer 1) (2026-12-03, Claude untuk Developer 2)

### Status

Selesai dan lulus gerbang di lokal. Rantai 15 commit 2-x kini berbasis `main` `117f3cc` (Pengerjaan 16 dan 17 milik Developer 1). Branch `feat/2-*` dipindahkan ke commit baru dan di-push per branch dengan `--force-with-lease`. **Tanpa perubahan nomor migrasi**: `main` tetap sampai `0029`, rantai 2-x tetap `0030` sampai `0040`, berikutnya `0041`. Merge ke `main` tetap ditahan sampai semua pekerjaan Developer 2 selesai.

### Latar

`main` menerima dua perbaikan Developer 1 sesudah penyusunan ulang Pengerjaan 25: `e4f60f3` (formulir lowongan: PTK wajib dipilih, track mengikuti PTK; dialog *Undang peserta* menyaring menurut jenis tahap `stageType`, bukan kunci tahap) dan `117f3cc` (kunci di daftar bank soal tampil dengan teks opsi). Keduanya menyentuh berkas yang juga diubah rantai 2-x (`jobs.tsx`, `applications.go`, `recruitment.sql`, `openapi.yaml`, `uat-template.md`, `track.spec.ts`, daily report). Tanpa migrasi baru.

### Pemetaan

| Pekerjaan | Commit lama | Commit baru | Pengerjaan lama | Pengerjaan baru |
|---|---|---|---|---|
| 2-3 | `92459c1` | `d624fca` | 16 | 18 |
| 2-2 | `788ffb2` | `15938d3` | 17 | 19 |
| 2-4 | `a6df736` | `0a8abb7` | 18 | 20 |
| 2-5 | `7c887e6` | `3f99da3` | 19 | 21 |
| 2-6 | `8e0347b` | `d6d9064` | 20 | 22 |
| 2-7 | `70b28bb` | `7fc9b1b` | 21 | 23 |
| 2-8 | `33ed03c` | `d37747c` | 22 | 24 |
| Dokumen penyusunan ulang | `17cd82b`, `56124b9` | `a89ec12`, `1a4ab79` | 23 | 25 |
| 2-10 a sampai e | `2d908bd`, `73b7a15`, `e55b33f`, `2df792c`, `fe37138` | `f7fa40f`, `52bb682`, `8435d67`, `09721d8`, `31a27e4` | 24 sampai 28 | 26 sampai 30 |
| 2-9 | `17116ed` | `b328f89` | 29 | 31 |

Hash lama ada di bundle cadangan lokal Developer 2 (dibuat sebelum penyusunan ulang). Bagian pengerjaan 2-x sebelum bagian ini menyebut hash lama; pakai tabel ini untuk hash yang berlaku. Penomoran pengerjaan di dokumen 2-x (`STATUS.md`, `PEMBAGIAN-KERJA-2.md`, `erd.md`, daily report) sudah digeser +2 di setiap commit.

### Cara

1. Cadangan `git bundle --all` dulu, lalu setiap commit di-cherry-pick ke `origin/main` berurutan. Berkas hasil generate (`db/sqlc`, `api-types.ts`) dibangkitkan ulang dari sumbernya, bukan digabung tangan.
2. Daily report disusun per commit dari versi commit lama: baris indeks dan bagian 16 dan 17 milik Developer 1 disisipkan utuh (tidak diubah), bagian 2-x digeser +2. Dibuktikan: selain penomoran, isi sama dengan versi lama.
3. Hanya satu konflik kode, di commit 2-9:

| Berkas | Penyelesaian |
|---|---|
| `frontend/src/features/backoffice/jobs.tsx` | Struktur Developer 1 dipakai utuh (PTK wajib, track `(otomatis)` dinonaktifkan, tombol simpan mati tanpa PTK, peringatan unit tanpa PTK disetujui). Dari 2-9 hanya: opsi track dari master (`tracks.all`, karena track warisan PTK bisa sudah dinonaktifkan) dan label PTK lewat `tracks.label`. Pemilih track manual `pilihTrack` dari 2-9 dibuang |

`applications.go` tergabung otomatis: filter `stageType` Developer 1 dan pemeriksaan track lewat master (2-9) sama-sama ada.

### Perubahan semantik

- `tests/e2e/undang-peserta.spec.ts` dan `tests/e2e/track.spec.ts` ("form lowongan kosong lagi"): body PTK dari Developer 1 ditambah `jobDescription`, `qualifications`, `contractMonths` (wajib sejak 2-4; tanpa itu 422). Dilipat ke commit 2-4 (`0a8abb7`), commit yang memperkenalkan aturan itu, agar setiap commit tetap hijau. Test Go `invite_stage_test.go` lulus tanpa diubah (helper sudah membawa field itu).

### Hasil verifikasi

| Pemeriksaan | Hasil |
|---|---|
| `go build` + `go vet` di setiap 15 commit | Semua lulus |
| Test Go `TestInvite*`, `TestTrack*`, `TestJob*` (termasuk `invite_stage_test.go` Developer 1) | 14 lulus |
| Spec E2E `undang-peserta`, `kunci-bank`, `track`, `track-master` | 9 lulus (sebelum perbaikan body PTK: 2 gagal 422) |
| `check-all.ps1 -SkipE2E` di ujung rantai | 11/11 lulus (`sqlc diff` dilewati skrip) |
| `tools/sqlc/sqlc.exe diff` | Bersih |
| Playwright penuh (tanpa cvworker dan `cv.spec.ts`) | 85 lulus (7,2 menit; 83 sebelumnya + 2 spec baru Developer 1) |
| `test-upgrade.ps1 -FromRef origin/main` | 29 ke 40, data utuh (users, jobs, identities, workflow_versions = 9, 8, 2, 4) |
| Isi pohon ujung baru dibanding ujung lama | Selisih = perubahan `main` (jumlah baris per berkas sama) + penomoran pengerjaan di dokumen + perbaikan dua spec |

### Untuk Developer 1

- Perbaikan `e4f60f3` dan `117f3cc` utuh di rantai 2-x. Sesudah merge, formulir lowongan menampilkan nama track dari master (`GET /tracks`), bukan `trackLabel` statis.
- Spec E2E baru yang membuat PTK lewat API perlu `jobDescription`, `qualifications`, dan `contractMonths` (untuk `contract`), atau PTK ditolak 422. PTK `headcount` >= 10 butuh persetujuan level Manajemen.

---

## Pengerjaan 33: Rantai pekerjaan Developer 2 (2-2 sampai 2-10) di-merge ke `main`, branch tugas dihapus (2026-12-03, Claude untuk Developer 2)

### Status

Atas permintaan pemilik (2026-12-03), sembilan branch pekerjaan Developer 2 di-merge ke `main` (basis `117f3cc`) dan di-push, lalu branch tugasnya dihapus dari laptop dan `origin`. Pekerjaan 2-1 (tempat demo VPS + domain) **belum dikerjakan** dan tidak termasuk. Migrasi di `main` kini sampai `0040_track_master`; **migrasi berikutnya `0041`**.

### Cara

1. Satu merge `--no-ff` per pekerjaan, berurutan sesuai tumpukan: 2-3, 2-2, 2-4, 2-5, 2-6, 2-7, 2-8 (termasuk dua commit dokumen penyusunan ulang Pengerjaan 25), 2-10 (bagian a sampai e), 2-9 (termasuk dokumen Pengerjaan 32 dan bagian ini). Pola sama dengan merge `fix/*` dan `feat/1-assessment` Developer 1. Tanpa konflik: setiap branch sudah berbasis `main` `117f3cc` (Pengerjaan 32).
2. Satu pekerjaan dapat dibatalkan utuh dengan `git revert -m 1 <merge pekerjaan itu>` (cari dengan `git log --merges --oneline main`). Membatalkan pekerjaan yang ditumpuki pekerjaan lain (mis. 2-3 sebelum 2-2) butuh revert berurutan dari yang terakhir. Migrasi tidak ikut terbatalkan: rollback = binary lama di skema baru (skema kompatibel mundur).
3. Pohon `main` sesudah merge terakhir identik dengan ujung `feat/2-9-track-master-data` yang lulus gerbang di Pengerjaan 32 (`git diff` kosong); sesudah gerbang hanya ada commit dokumen.
4. Branch dihapus dengan `git branch -d` (menolak bila belum ter-merge) dan `git push origin --delete` setelah dibuktikan setiap ujungnya leluhur `origin/main`. Riwayat lengkap tetap di `main`; bundle cadangan sebelum penyusunan ulang ada di laptop Developer 2.

### Hasil verifikasi

Gerbang dijalankan atas pohon yang sama di Pengerjaan 32: check-all 11/11, `sqlc diff` bersih, Playwright 85 lulus, `test-upgrade -FromRef origin/main` 29 ke 40 dengan data utuh. Tidak diulang karena pohonnya identik.

### Untuk Developer 1

- `git pull origin main` sebelum mulai kerja. `main` kini memuat semua pekerjaan Developer 2 kecuali 2-1; migrasi berikutnya `0041`.
- Hal yang menyentuh wilayah Developer 1: Pengerjaan 31 bagian "Rencana perubahan bentuk data" dan "Untuk Developer 1" (track sebagai master data; battery tetap tiga track), Pengerjaan 32 bagian "Untuk Developer 1" (body PTK di spec E2E wajib `jobDescription`, `qualifications`, `contractMonths`).
- Branch `feat/2-*` sudah tidak ada di `origin`. Bila masih ada salinan lokal: `git fetch --prune` lalu `git branch -D feat/2-...`.

---

## Pengerjaan 34: (belum diisi)

_Sesi atau agent yang mengerjakan pengerjaan berikutnya mengganti judul ini dengan judul pengerjaannya, mengisi indeks, dan menulis bagiannya di sini._
