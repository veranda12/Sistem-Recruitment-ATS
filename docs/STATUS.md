# Status Implementasi

Terakhir diperbarui: 2026-12-02. Dokumen ini mencatat hasil **aktual** yang dijalankan, bukan rencana.

## Lingkungan yang ditemukan (inventaris fase 1)

| Komponen | Versi / kondisi |
|---|---|
| OS | Windows 11 Home 10.0.26200 |
| Go | 2026-11-19: 1.24.5 windows/amd64. Sejak d64360d (2026-11-21) `backend/go.mod` meminta `go 1.26.0`; Go yang lebih lama mengunduh toolchain 1.26 otomatis (`GOTOOLCHAIN=auto`) |
| Node / npm | 24.22.1 / 11.19.1 |
| PostgreSQL | 17.5 (instance lokal port 5432, role `pos`) ; database proyek: `ats_dev`, `ats_test` |
| sqlc | 1.29.0 (binary rilis Windows) |
| golang-migrate CLI | v4.18.3 (`go install -tags postgres`); binary `cmd/migrate` memakai migrasi tertanam |
| Redis | 2026-11-19: tidak tersedia. 2026-11-21: Redis 8.10.3 (redis-windows, msys2, tanpa service) di `tools\redis`, dijalankan manual `ops\windows\redis-start.ps1`; tidak berjalan otomatis saat boot |
| Poppler | 24.08.0 (`C:\poppler-24.08.0`) |
| Tesseract | 5.5.0.20241111 + tessdata_fast ind/eng/osd commit 87416418 (`tools\tessdata`, SHA-256 terverifikasi) |
| LibreOffice | 26.2.5.2 (winget; 26.8.3.1 gagal diunduh 404) |
| ClamAV | 2026-11-23: 1.5.5 (zip resmi Cisco-Talos, SHA-256 cocok dengan digest rilis) di `D:\Tools\ClamAV`; signature `daily` + `bytecode`, `main.cvd` belum (rate limit CDN) |
| GCC | 2026-11-23: WinLibs 16.2.0 (MinGW-w64 UCRT) di `D:\Tools\WinLibs`, untuk `go test -race` |
| Git | 2026-11-19: repo belum ada, diinisialisasi lokal (`main`). Kini memiliki remote `origin` di GitHub (`veranda12/Sistem-Recruitment-ATS`) |

## Fase

| Fase | Status | Catatan |
|---|---|---|
| 1 Inventaris & rencana | Selesai | `docs/architecture/architecture.md`, `docs/architecture/adr/README.md`, `docs/product/assumptions.md`, `docs/product/plan.md` |
| 2 Foundation | Backend selesai; design system + 3 layout frontend selesai | config tervalidasi, logger JSON, `/healthz` `/readyz`, sesi + CSRF, RBAC scope, seed |
| 3 Vertical slice | Selesai: backend, UI, dan E2E Playwright lulus | karier -> registrasi -> profil -> apply -> recruiter -> transisi teraudit; workflow publish/simulate/rollback/approval |
| 4 Ujian | Selesai: protokol ujian, skoring, esai, rilis, monitoring, ruang ujian web, bank soal + impor CSV + versi paket. Belum: uji race lintas dua instance API (tidak ada staging) | commit 39cb841, b0b79f2, 90c3b4e |
| 5 Komunikasi, laporan, admin | Selesai | 3f10478, 1d287fe |
| 6-7 Verifikasi, setup Windows | Selesai (check-all 11/11, clean checkout, uji upgrade skema) | 4b7de38, 7f70641 |
| 8 Artefak Linux | Artefak dibangun; belum dijalankan di server Linux | 78df906 |
| 9 Backup/restore | Drill restore lulus | 7fc530c |
| 10 Handover | Dokumen selesai | e4fbb7e |
| Tambahan: MFA staf | Selesai + test integrasi | 8f416cd |
| Tambahan: uji beban 500 VU | Selesai, 0 selisih rekonsiliasi | `docs/operations/load-test-report.md` |
| Tambahan: pembacaan CV | Selesai: parser semua format, antrean + worker khusus, API review/apply, UI, fixture + evaluasi, benchmark | d64360d, 1a21dff, a218118; `docs/cv-parsing.md` |
| Putaran 2026-11-22/23 (semua kecuali SSO) | Selesai: hasil CV untuk staf, shortlist + penugasan recruiter, peran per lowongan, papan kanban + kalender interview, editor template email/WhatsApp, kanal WhatsApp (penyedia dev), log perilaku ujian, peran kustom, migrasi lamaran antarversi workflow, privasi (ekspor, anonimisasi, legal hold, retensi otomatis bawaan mati), koreksi perspektif foto CV, SMTP dengan login/TLS | ca1cb09 sampai af3d35d |
| Paket BRD ringan 1 sampai 5 (2026-11-27 sampai 2026-11-30) | Selesai: track/PTK/kuota/workflow sesuai track, pendidikan minimum + kategori histori, perangkat ujian + layar penuh + PIN sesi, pengumuman bertarget + talent pool, laporan MPP per PTK. Di `release/all-paket-ready`, belum di `main` | merge c0a1b18, a648a6f, d972a19, 2dd5f7a, 1c22ac0; rincian `docs/daily-report-working.md` Pengerjaan 1 sampai 8 |
| Paket 6 BRD: psikotes Kraepelin/Pauli digital (2026-11-30) | Selesai: soal Kraepelin di bank soal, deret per peserta dari seed attempt, timer kolom di perangkat + tanda tinjauan server, metrik kurva kerja tanpa lulus otomatis, rilis tanpa transisi workflow, UI ponsel dan halaman hasil staf. Di `main` (Paket 1–6 di-merge ke `main` 2026-11-30) | cbc5bbb; rincian `docs/daily-report-working.md` Pengerjaan 10 |
| Pekerjaan 2-3 Developer 2 (2026-12-01) | Selesai: SLA approval (lamaran per tahap workflow, PTK), pengingat + eskalasi sekali per entri tahap tanpa perpindahan otomatis, delegasi kewenangan atas nama dengan periode dan lingkup, antrean `/staf/persetujuan`, `/staf/delegasi`. Di `feat/2-3-sla-eskalasi`, belum di `main` | `docs/daily-report-working.md` Pengerjaan 18 |
| Pekerjaan 2-2 Developer 2 (2026-12-01) | Selesai: rule histori R-H1/R-H2/R-H3/R-H5 (Hijau/Kuning/Merah), Need Review yang menahan lamaran dengan SLA 48/72 jam + eskalasi, data eks-karyawan (input + impor CSV, NIK tanpa disimpan utuh), no-show beralasan, keberatan kandidat dengan buka kembali terbatas, generator UAT 500 NIK (500/500 sesuai). Di `feat/2-2-histori-need-review` (di atas 2-3), belum di `main` | `docs/daily-report-working.md` Pengerjaan 19 |
| Pekerjaan 2-4 Developer 2 (2026-12-01) | Selesai: nomor PTK otomatis, PKWT/PKWTT + lama kontrak, JD dan kualifikasi di PTK, approval HR lalu Manajemen (ambang kebutuhan, empat mata, SLA per level), amandemen tambah headcount, versi + notifikasi perubahan JD/kuota lowongan tayang. Di `feat/2-4-ptk-lanjutan` (di atas 2-2), belum di `main` | `docs/daily-report-working.md` Pengerjaan 20 |
| Pekerjaan 2-5 Developer 2 (2026-12-01) | Selesai: klinik MCU, rujukan + surat cetak untuk kandidat, hasil fit/fit dengan pembatasan/tidak fit tanpa diagnosis, gerbang tahap bertipe MCU (tanpa auto-reject), akses hasil hanya HR dengan audit setiap pembacaan, anonimisasi data kesehatan. Di `feat/2-5-mcu` (di atas 2-4), belum di `main` | `docs/daily-report-working.md` Pengerjaan 21 |
| Pekerjaan 2-6 Developer 2 (2026-12-02) | Selesai: template Offering Letter/PKWT/PKWTT berversi (terbit empat mata), offer dengan dokumen beku tanpa NIK tersimpan, persetujuan empat mata lewat antrean, konfirmasi elektronik kandidat (bukan TTE), pencatatan kontrak bertanda tangan basah, data karyawan terenkripsi (4 digit, reveal beralasan), checklist onboarding per track, gerbang tahap offering. Gerbang: check-all lulus sesudah perbaikan gofmt, Playwright 66 lulus, upgrade 22 ke 27. Di `feat/2-6-offering-onboarding` (di atas 2-5), belum di `main` | `docs/daily-report-working.md` Pengerjaan 22 |
| Pekerjaan 2-7 Developer 2 (2026-12-02) | Selesai: batch migrasi HRIS dari lamaran hired dengan validasi semua-atau-tidak, persetujuan empat mata, berkas CSV (dibuat saat unduh, diaudit) dan API tarik bertoken (hash SHA-256, dicabut seketika), hasil per item idempoten lewat impor CSV/API/manual, employee ID unik, pembatalan beralasan, mapping kolom berversi. Tanpa Redis + strict = 503. Gerbang: check-all 10/10, Playwright 69 lulus, upgrade 22 ke 28. Di `feat/2-7-migrasi-hris` (di atas 2-6), commit `70b28bb` (sesudah penyusunan ulang), di-push | `docs/daily-report-working.md` Pengerjaan 23 |
| Pekerjaan 2-8 Developer 2 (2026-12-02) | Selesai: rule workflow memakai data kandidat dari snapshot saat melamar (jenjang ordinal, IPK, jurusan, usia, domisili, pengalaman), track lowongan, histori (kategori, eks-karyawan, no-show), dan hasil MCU; field ujian/persetujuan dibatasi per pemicu; `guard_failed` menjelaskan syarat yang gagal; simulasi dengan data kandidat contoh; bukti transisi tanpa nilai pribadi. Tanpa migrasi. Gerbang: check-all 10/10, Playwright 71 lulus, upgrade 22 ke 28. Di `feat/2-8-rule-engine` (di atas 2-7), commit `33ed03c` (sesudah penyusunan ulang), di-push | `docs/daily-report-working.md` Pengerjaan 24 |
| Pekerjaan 2-10 bagian a Developer 2 (2026-12-02) | Selesai: permintaan hak subjek data dari portal kandidat dan dicatat petugas (akses dengan unduhan mandiri 7 hari, koreksi, penghapusan yang menganonimkan di transaksi yang sama, pembatasan), antrean bertenggat 72 jam, consent log append-only (pemberitahuan privasi, WhatsApp, talent pool), pembekuan akun. Gerbang: check-all lulus sesudah gofmt, `sqlc diff` bersih, Playwright 79 lulus, upgrade 29 ke 36. Di `feat/2-10-privasi-kepatuhan` (di atas 2-8), commit `2d908bd`, di-push | `docs/daily-report-working.md` Pengerjaan 26 |
| Pekerjaan 2-10 bagian b Developer 2 (2026-12-02) | Selesai: koreksi NIK berapproval empat mata (UAT-16): diajukan HR Admin dari detail lamaran (atau dari Privasi data untuk akun tanpa lamaran, scope organisasi) dengan alasan dan bukti dokumen, diputus orang lain di antrean Persetujuan (CHECK DB), NIK baru terenkripsi hanya selama menunggu, snapshot lamaran tetap, klaim identitas terbuka diselesaikan, evaluasi histori ulang bila NIK baru cocok eks-karyawan, email tanpa nilai NIK. Gerbang: check-all 10/10 lulus (sqlc diff dijalankan terpisah), `sqlc diff` bersih, Playwright 80 lulus, upgrade 29 ke 37, data utuh (users, jobs, identities, workflow_versions = 9, 8, 2, 4). Di `feat/2-10-privasi-kepatuhan`, commit `73b7a15`, di-push | `docs/daily-report-working.md` Pengerjaan 27 |
| Pekerjaan 2-10 bagian c Developer 2 (2026-12-02) | Selesai: status penyedia email (delivered/deferred/bounced/complaint, hanya naik) lewat webhook bertoken `atse_` atau dicatat manual, rincian append-only tanpa PII, kirim ulang per kandidat dari detail lamaran (HR Admin) dan dari Komunikasi ke alamat saat ini tanpa menggandakan inbox/WhatsApp, ringkasan per template 7/30/90 hari, dokumen deliverability (SPF/DKIM/DMARC, format webhook). Gerbang: check-all 10/10 lulus (sqlc diff dijalankan terpisah), `sqlc diff` bersih, Playwright 81 lulus, upgrade 29 ke 38, data utuh (users, jobs, identities, workflow_versions = 9, 8, 2, 4). Di `feat/2-10-privasi-kepatuhan`, commit `e55b33f`, di-push | `docs/daily-report-working.md` Pengerjaan 28 |
| Pekerjaan 2-10 bagian d Developer 2 (2026-12-02) | Selesai: talent pool untuk staf (`talentpool.use`: cari nama/kota, track, pendidikan; data terbatas tanpa NIK/email/telepon; undang melamar lowongan tayang dalam scope, sekali per lowongan; persetujuan diperiksa ulang saat kirim; diaudit) dan pengumuman lewat email/WhatsApp saat terbit ke kandidat dengan lamaran berjalan pada sasaran (mulai waktu tampil, berhenti bila ditarik). Gerbang: check-all 10/10 lulus (2026-12-03, run ulang); run pertama gagal di TestDefaultTemplatesValid karena SampleVars belum memuat placeholder isi, sudah diperbaiki, `sqlc diff` bersih, Playwright 82 lulus, upgrade 29 ke 39, data utuh (users, jobs, identities, workflow_versions = 9, 8, 2, 4). Di `feat/2-10-privasi-kepatuhan`, commit `2df792c`, di-push | `docs/daily-report-working.md` Pengerjaan 29 |
| Pekerjaan 2-10 bagian e Developer 2 (2026-12-03) | Selesai: SBOM CycloneDX 1.5 (91 komponen, juga di setiap tarball rilis), pemindai rahasia di check-all (berkas ter-track dan riwayat git bersih), pindai kerentanan dengan patch: govulncheck 34 terjangkau menjadi 0 (toolchain go1.26.11, pgx v5.9.2, x/net v0.62.0), `npm audit --omit=dev` 1 High menjadi 0 (react-router 7.18.7); alat pengembangan dengan perbaikan major ditriase ke register INT-06 sampai INT-08. Paket kesiapan VAPT ditulis ulang. Gerbang: check-all 11/11 lulus (termasuk pindai rahasia), `sqlc diff` bersih, Playwright 82 lulus, upgrade 29 ke 39, data utuh (users, jobs, identities, workflow_versions = 9, 8, 2, 4). Di `feat/2-10-privasi-kepatuhan`, commit `fe37138`, di-push | `docs/daily-report-working.md` Pengerjaan 30, `docs/handover/vapt-readiness.md` |
| Pekerjaan 2-9 Developer 2 (2026-12-03) | Selesai: track sebagai master data (`tracks`, migrasi `0040`, CHECK tiga nilai diganti FK komposit), halaman admin *Track rekrutmen* (`/staf/track`, `settings.manage`, versi + audit), daftar publik `GET /tracks`; aturan MT menjadi atribut (pendidikan minimal, wajib workflow khusus); track nonaktif ditolak untuk data baru dan saat terbit; pengaturan cooldown/AI, pilihan rule `job.track`, urutan MPP, dan label program offer dari master. Label track battery (modul ujian) tetap tiga nilai. Gerbang: check-all 11/11, `sqlc diff` bersih, Playwright 83 lulus, upgrade 29 ke 40, data utuh (users, jobs, identities, workflow_versions = 9, 8, 2, 4). Di `feat/2-9-track-master-data`, commit `b328f89` (sesudah penyusunan ulang), di-push | `docs/daily-report-working.md` Pengerjaan 31 |
| Rantai 2-x disusun ulang di atas `main` `117f3cc` (2026-12-03) | Perbaikan Developer 1 (PTK wajib di formulir lowongan, filter `stageType` dialog Undang peserta, kunci bank soal dengan teks opsi) masuk ke rantai; satu konflik (`jobs.tsx`: struktur Developer 1 + opsi track dari master); body PTK dua spec E2E Developer 1 dilengkapi field wajib 2-4. Tanpa perubahan nomor migrasi. Gerbang di ujung rantai: check-all 11/11, `sqlc diff` bersih, Playwright 85 lulus, upgrade 29 ke 40, data utuh (users, jobs, identities, workflow_versions = 9, 8, 2, 4) | `docs/daily-report-working.md` Pengerjaan 32 |
| Merge rantai Developer 2 ke `main` (2026-12-03) | Pekerjaan 2-2 sampai 2-10 di-merge ke `main` per pekerjaan (`--no-ff`, dapat di-revert per pekerjaan), branch `feat/2-*` dihapus. Pohon identik dengan ujung yang lulus gerbang di Pengerjaan 32. Pekerjaan 2-1 (tempat demo VPS + domain) belum dikerjakan | `docs/daily-report-working.md` Pengerjaan 33 |
| Rantai 2-x disusun ulang di atas `main` (2026-12-02) | Migrasi 2-x diberi nomor ulang `0030` sampai `0035` di atas Assessment `0023` sampai `0029`; event battery ikut memuat fakta kandidat. Gerbang di ujung rantai: check-all 10/10, Playwright 78 lulus, `test-upgrade -FromRef origin/main` 29 ke 35. Di-push per branch (`--force-with-lease`); merge ke `main` ditahan sampai pekerjaan Developer 2 selesai | `docs/daily-report-working.md` Pengerjaan 25 |

## Migrasi terakhir

`0040_track_master` (versi skema 40) dari Pekerjaan 2-9, di `main` sejak merge rantai Developer 2 (2026-12-03); migrasi berikutnya `0041`. Sebelumnya `0039_talent_pool_pengumuman` (versi skema 39; `0036` dari 2-10 bagian a (commit `2d908bd`), `0037` dari bagian b (commit `73b7a15`), `0038` dari bagian c (commit `e55b33f`), dan `0039` dari bagian d (commit `2df792c`) di `feat/2-10-privasi-kepatuhan`; bagian e tanpa migrasi. Sebelumnya `0035_migrasi_hris`, versi skema 35; `0023` sampai `0029` dari Pekerjaan 1 Assessment Developer 1 di `main`, `0030` (2-3), `0031` (2-2), `0032` (2-4), `0033` (2-5), `0034` (2-6), `0035` (2-7) dari Developer 2 di `feat/2-7-migrasi-hris`, belum di `main`). Nomor migrasi Developer 2 semula `0023` sampai `0028`; diberi nomor ulang saat rantai 2-x disusun ulang di atas `main` `54b133a` (2026-12-02). DB yang pernah menjalankan nomor lama (hanya DB uji lokal `ats_test`, `ats_e2e`) harus dibuat ulang, karena golang-migrate hanya mencatat versi tertinggi. `ats_dev` dan `ats_demo_dev`: jalankan `backend\bin\migrate.exe up` lalu restart.

## Hasil uji aktual

Perintah (dari `backend/`):

```
go build ./... && go vet ./...
go test ./internal/workflow/ ./internal/identity/
DATABASE_URL_TEST="postgres://pos:pos@localhost:5432/ats_test?sslmode=disable" go test ./internal/app/ -count=1 -p 1 -v
```

| Uji | Hasil | Tanggal |
|---|---|---|
| `go build ./...`, `go vet ./...` | lulus | 2026-11-19 |
| Unit workflow (validasi graph: siklus, target hilang, tanpa fallback, tak terjangkau, terminal keluar, approval kosong, field rule terlarang; null semantics; simulasi 5 cabang) | lulus | 2026-11-19 |
| Unit identity (normalisasi NIK termasuk digit non-ASCII ditolak, AEAD nonce unik, AAD org, blind index berkunci) | lulus | 2026-11-19 |
| Migrasi dari database kosong (`bin/migrate up` di `ats_dev` baru) + seed | lulus, versi 3 dirty=false | 2026-11-19 |
| `TestCandidateToRecruiterSlice` (publik hanya published, draft 404, tutup berstatus jelas, keyset pagination, filter allowlist, registrasi netral email ganda, verifikasi email via worker, profil wajib lengkap, edit basi 409, CSRF 403, Idempotency-Key replay, already_applied, job_closed, 2 lamaran, snapshot tidak berubah, scope recruiter OPS vs TI 404, HM baca saja, examiner 403, reveal NIK beralasan + audit, withdraw, kandidat lain 404, replay outbox tidak menggandakan notifikasi, logout mencabut sesi) | lulus | 2026-11-19 |
| `TestConcurrentSameNIKRegistration` (6 registrasi paralel NIK sama -> 1 master, 5 klaim manual, akun klaim tidak bisa melamar) | lulus | 2026-11-19 |
| `TestApplyRacesClose` (8 apply paralel vs close: semua 201 atau job_closed, jumlah tersimpan = jumlah sukses) | lulus (pada run ini close menang 8/8) | 2026-11-19 |
| `TestWorkflowEventBranchesOnRealDB` (lulus/di bawah ambang/manual/paket lain diabaikan, event duplikat no-op, rule_ref + versi tercatat) | lulus | 2026-11-19 |
| `TestApprovalGuardsOnRealDB` (self-approval, peran bukan penyetuju, 2 approver serentak -> tepat 1, approval basi setelah withdrawal, event untuk lamaran ditarik diabaikan, approve via API) | lulus | 2026-11-19 |
| `TestWorkflowPublishVersioningAndPin` (draft invalid tidak bisa publish, draft basi 409, simulasi, publish serentak nomor unik, versi immutable di DB, lamaran lama pakai v1, lamaran baru pakai versi aktif, rollback, recruiter 403) | lulus | 2026-11-19 |

| Frontend `tsc -b`, `eslint .`, `vite build` (bundle per area: career/auth/candidate/backoffice) | lulus | 2026-11-20 |
| Vitest kontras token (15 pasangan warna aktual, WCAG 4.5/3) | lulus | 2026-11-20 |
| `seed --reset` (hanya APP_ENV development/test dan DB *_dev/_test/_e2e) + seluruh `go test ./...` ulang | lulus | 2026-11-20 |
| Playwright run 1 | gagal sebelum tes: webServer API start sebelum globalSetup, DB e2e belum dimigrasi | 2026-11-20 |
| Playwright `cd frontend && npx playwright test` (desktop 1440: portal+filter URL+tutup; registrasi->verifikasi email->profil->apply 2 lowongan->apply ulang ditolak; recruiter OPS pindah tahap beralasan, histori setelah refresh, recruiter TI 404; HR reveal NIK; kandidat lihat tahap + inbox; keyboard + skip link + menu sesuai peran. Mobile 390: tanpa scroll horizontal, CTA terlihat, menu drawer staf) | **8 lulus**, diulang 3x stabil | 2026-11-20 |
| Tinjauan screenshot (`frontend/test-results/screens/`) | temuan: sidebar staf tidak setinggi halaman, peran tampil sebagai kunci mentah; keduanya diperbaiki | 2026-11-20 |

| `TestExamProtocolOnRealDB`: start retry = attempt sama; DTO tanpa answerKey/weight/seed/rubric/ID opsi asli; Cache-Control private,no-store; kandidat lain 404; retry opId -> ACK byte-identik; opId sama payload beda 409; revisi basi -> 409 + state server, batch tidak diterapkan; dua tab serentak -> tepat 1 diterima; submit revisi basi 409; retry submit identik -> receipt sama; key lain 409; save setelah final 409; retry ACK lama setelah final tetap dikembalikan; 1 submission; nilai objektif 6/8 + esai pending -> score null; snapshot = revisi committed (rekonsiliasi SQL); review examiner tanpa nama/NIK; nilai > bobot 422; esai 1.5 -> 93.75; examiner tidak bisa rilis; rilis HR -> worker -> interview; regrade wajib alasan; replay event rilis tidak menambah transisi; 1 notifikasi rilis | lulus | 2026-11-20 |
| `TestExamBranchesDeadlineAndExpiry`: semua salah -> ditolak; esai belum dinilai saat rilis -> review; submit membawa batch terakhir dalam satu transaksi; save lewat deadline 409; ACK sebelum deadline tetap bisa diambil ulang; submit lewat deadline -> finalisasi expired + receipt; expiry worker vs submit serentak -> 1 submission, 1 hasil; nilai 1 benar = 12.5; monitor membedakan submitted/expired | lulus | 2026-11-20 |
| Vitest `autosave.test.ts` (10): debounce 800 ms, batas 3 detik saat mengetik terus, navigasi tanpa perubahan tanpa write, serialisasi + penggabungan edit, tersimpan hanya setelah ACK, retry opId+payload sama, konflik eksplisit (pakai milik saya / server), flush sebelum submit, final menolak write, pemulihan draft | lulus | 2026-11-20 |
| Vitest `draftStore.test.ts` (5): kunci user+attempt, TTL, hapus saat finalisasi/logout, kalibrasi offset jam server (jam klien mundur tidak menambah waktu) | lulus | 2026-11-20 |
| Playwright penuh (13 tes, desktop 1440 + mobile 390): ditambah ujian lewat browser (simpan -> offline "hanya di perangkat" -> reconnect "tersimpan di server" -> refresh memulihkan draft -> tandai ragu -> konfirmasi -> bukti penerimaan, refresh menampilkan bukti sama), monitoring staf + rilis memicu transisi event, examiner tanpa identitas, ruang ujian ponsel (drawer navigator, tanpa scroll horizontal, opsi terakhir dapat diklik di atas action bar) | **13 lulus**, 2 kali berturut-turut | 2026-11-20 |
| Run E2E pertama setelah ujian ditambah | 3 gagal: 429 rate limit login (seluruh suite dari satu IP). Solusi: `RATE_LIMIT_SCALE` (default 1, ditolak bila bukan 1 di produksi), E2E memakai 20 | 2026-11-20 |

| **2026-11-21** | | |
| `go test ./...` termasuk integrasi PostgreSQL (`DATABASE_URL_TEST`) dan tool CV sungguhan | lulus setelah migrasi 0009: app 55,6 s, auth, cvparse, cvparse/eval 188,8 s, exam, identity, platform, workflow | 2026-11-21 |
| `TestMFAEnrollmentLoginRecoveryAndReset`, `TestMFAEnforcedForPrivilegedRoles` | lulus | 2026-11-21 |
| `cvworker preflight` (fixture kecil sungguhan: PDF native+render, OCR ind+eng, konversi DOCX) | semua OK; dengan tessdata tanpa `ind` -> GAGAL exit 1 (terdeteksi) | 2026-11-21 |
| Unit `internal/cvparse` (tanggal berpresisi, periode, telepon E.164, URL aman, alias skill, dua kolom, data sensitif + instruksi palsu diabaikan, bukti = baris sama, DOCX: XXE/DOCTYPE, makro, bukan Word, batas terurai, tabel tahun-di-kolom, CFB, deteksi format) | lulus | 2026-11-21 |
| `TestFixtureQuality` (88 fixture, binary sungguhan, ambang email/telepon >=95%/90%, F1 pengalaman >=85%/75%, 0 rekaan, bukti valid) | lulus | 2026-11-21 |
| `TestCVParseReviewApplyFlow`, `TestCVParseProfileChangedAndPartial`, `TestCVParseFormatsAndFailures`, `TestCVParseFencingAndDeletion` | lulus (30,9 s) | 2026-11-21 |
| Vitest (36, termasuk `cv/model.test.ts`), `tsc -b`, `tsc -p tsconfig.e2e.json`, `eslint .` | lulus | 2026-11-21 |
| Playwright penuh (22 tes; termasuk `cv.spec.ts`: unggah -> siap diperiksa -> lihat sumber -> koreksi telepon -> tolak email -> refresh -> simpan -> profil) | **22 lulus**. Run pertama: 2 gagal karena ekspektasi lama (menu "Keamanan akun" sejak MFA, label "Berkas" ambigu) -> test diperbarui | 2026-11-21 |
| `cveval` | 88/88 hasil sesuai; lihat tabel di `docs/cv-parsing.md`; laporan `docs/cv-parsing-eval.json` | 2026-11-21 |
| Backlog 20 unggahan CV (`tests/load/cv-backlog.mjs`) | 20/20 siap diperiksa; antre p95 19,0 s; proses p95 10,7 s; API p95 3,1 -> 3,3 ms | 2026-11-21 |
| Uji beban ujian 500 VU (r1121130857) | 91.446 request, 0 gagal, 0 selisih rekonsiliasi | 2026-11-21 |
| Bug ditemukan saat uji di Chrome | layar kosong: `useEffect` mengembalikan Promise dari `scrollTo` (Chrome baru); Vite dev mati karena EBUSY saat Playwright menulis report. Keduanya diperbaiki | 2026-11-21 |

| **2026-11-23** | | |
| `check-all.ps1` (gofmt, vet, sqlc diff, go test DB riil, build, gen:api, typecheck, lint, Vitest 36, build, Playwright) | Run pertama: 2 gagal (drift sqlc setelah migrasi 0014; ekspektasi menu HM belum memuat Kalender interview). Keduanya diperbaiki (5004046); `sqlc diff` bersih, `slice.spec.ts` 6/6 lulus. Playwright 27/28 + 1 diperbaiki | 2026-11-23 |
| `go test -race ./...` (WinLibs GCC, DB riil) | lulus, tanpa data race (`cvparse/eval` dilewati karena variabel fixture tidak dimuat; lulus tanpa `-race`) | 2026-11-23 |
| `TestPrivacyExportAnonymizeAndRetention` + `privacy.spec.ts` | lulus | 2026-11-23 |
| `TestFixtureQuality` + `cveval` (90 fixture, termasuk 3 foto perspektif) | 90/90 sesuai harapan; fixture lama identik dengan evaluasi sebelumnya; email holdout/OCR 5/6 (di bawah target per strata, lihat `docs/cv-parsing.md`) | 2026-11-23 |
| ClamAV lewat `documents.CommandScanner` + clamd | bersih -> `clean`; signature lokal sementara -> `infected`; berkas tidak terbaca -> galat (tertahan). EICAR diblokir Windows Defender (galat 225) sebelum dibaca ClamAV | 2026-11-23 |
| Tinjauan screenshot halaman baru (1440 dan 390 px) | Temuan: toggle Papan tampil untuk Super Admin tanpa izin lamaran; label email Privasi data "opsional". Keduanya diperbaiki (af3d35d) | 2026-11-23 |

| **2026-11-27** | | |
| `gofmt -l .` (kosong), `go vet ./...`, `sqlc diff` (bersih setelah `sqlc generate`), `go build ./...` | lulus | 2026-11-27 |
| `go test ./... -count=1 -p 1` dengan `DATABASE_URL_TEST` ke `ats_test` | lulus: `internal/app` 69,7 s, auth, cvparse, cvparse/eval, exam, identity, notify, platform, workflow | 2026-11-27 |
| Uji track paket 1 (`track_test.go`): `TestTrackRequisitionCreateRead`, `TestTrackValidation`, `TestJobInheritsRequisitionTrack`, `TestPublicJobsTrackFilter`, `TestDraftJobTrackHiddenFromPublic`, `TestRequisitionTargetJoinDate`, `TestReasonCategoryEnum`, `TestJobQuotaWithinHeadcount`, `TestJobQuotaRace` (2 paralel: tepat satu 201), `TestClosedJobExcludedFromQuota`, `TestTrackScopeNotFound`, `TestTrackQuotaAudit`, `TestSeedWorkflowTemplates`, `TestCandidateAppliesTwoTracks` | **14 lulus** | 2026-11-27 |
| Test lama `TestRequisitionApprovalAndJob`, `TestWorkflowApplicationMigration`, `TestWorkflowPublishVersioningAndPin` (di `interviews_test.go` hanya field baru yang ditambahkan) | lulus | 2026-11-27 |
| Upgrade data lama: skema HEAD (0001–0015) + seed + requisition dan lowongan dengan berbagai status, lalu migrasi `0016` | lulus; backfill: headcount bila satu-satunya lowongan draft/published dari requisition, selain itu 1; track `STAFF` | 2026-11-27 |
| `npm run gen:api`, `typecheck`, `lint`, Vitest (36), `build` | lulus | 2026-11-27 |
| Playwright `track.spec.ts`: filter track di URL (desktop; ponsel 390 px tanpa scroll horizontal); HM membuat permintaan MT, HR menyetujui, lowongan dari permintaan itu, kuota melebihi kebutuhan ditolak di form | **3 lulus** | 2026-11-27 |
| Playwright penuh `npx playwright test` dengan `E2E_DATABASE_URL` ke `ats_test` | **33 lulus** (desktop 30, mobile 3) | 2026-11-27 |
| **2026-11-28** (setelah code review) | | |
| `gofmt -l .` kosong; `go vet ./...`, `sqlc diff`, dan `go build ./...` exit 0 | lulus | 2026-11-28 |
| `go test ./... -count=1 -p 1` dengan `DATABASE_URL_TEST` ke `ats_test` | exit 0: `internal/app` 64,9 s, auth, cvparse, cvparse/eval, exam, identity, notify, platform, workflow | 2026-11-28 |
| Uji review di `track_test.go`: `TestPatchKuotaSamaTanpaPerubahan`, `TestRequisitionLineTrimSebelumBatas`, dan empat `TestFilterUnitCode*` (hanya unit terpilih, kode tidak valid 422, tidak membuka scope, nama sama kode beda). Total fungsi di file ini: 20 | **6 lulus** | 2026-11-28 |
| `npm run gen:api`, `typecheck`, `lint`, Vitest (36), `build` | lulus | 2026-11-28 |
| Playwright `track.spec.ts` (5 test, termasuk reset form dan ganti unit) | **5 lulus** | 2026-11-28 |
| Playwright penuh `npx playwright test` dengan `E2E_DATABASE_URL` ke `ats_test` | **35 lulus** (desktop 32, mobile 3) | 2026-11-28 |
| **2026-11-30** (Paket 1 lanjutan, laptop pemilik) | | |
| `check-all.ps1 -SkipE2E` dengan `-TestDatabaseUrl` ke `ats_test`: gofmt, go vet, `sqlc diff` (sqlc 1.29.0), go test DB riil, build backend, gen:api, typecheck, lint, Vitest, build frontend | **10/10 lulus** | 2026-11-30 |
| `go test ./... -count=1 -p 1` | exit 0, `internal/app` 58,5 s. Dilewati karena Poppler/Tesseract tidak terpasang: `TestCVParseReviewApplyFlow`, `TestCVParseProfileChangedAndPartial`, `TestCVParseFormatsAndFailures`, `TestCVParseFencingAndDeletion`, `TestFixtureQuality` | 2026-11-30 |
| `TestJobWorkflowMatchesTrack` (workflow ber-track hanya untuk track sama, MT wajib workflow MT termasuk track warisan requisition, workflow umum untuk OPERATOR/STAFF, tidak tersimpan dan tidak diaudit saat ditolak), `TestPublishRequiresApprovedRequisition` (tanpa PTK 409 `requisition_required` tanpa perubahan data/audit, versi basi 409, dari PTK terbit + portal + audit, data lama workflow track lain 409 `workflow_track_mismatch`, lowongan seed tanpa PTK tetap bisa ditutup, recruiter 403) | **2 lulus** | 2026-11-30 |
| Playwright `track.spec.ts` (6 test, termasuk terbit lewat UI dengan dan tanpa PTK) | **6 lulus** | 2026-11-30 |
| Playwright penuh dengan `E2E_DATABASE_URL` ke `ats_test`, konfigurasi sementara di luar repo tanpa `cvworker` dan `cv.spec.ts` (alat CV tidak terpasang) | **35 lulus** (desktop 32, mobile 3); `cv.spec.ts` belum dijalankan di laptop ini | 2026-11-30 |
| **2026-11-30** (Paket 2: pendidikan minimum, kategori histori) | | |
| `check-all.ps1 -SkipE2E` (gofmt, go vet, `sqlc diff`, go test DB riil, build backend, gen:api, typecheck, lint, Vitest, build frontend) | **10/10 lulus** | 2026-11-30 |
| Unit `internal/recruitment`: `TestEducationShortfall` (14 kasus: D4 = S1, S3 di atas S2, SMK = SMA, Lainnya tidak memenuhi, IPK tepat batas/kurang/kosong, IPK hanya dari jenjang yang memenuhi), `TestCategorize` (cooldown, track lain, tepat berakhir, withdrawn/hired/aktif tidak memicu, beberapa alasan, lamaran di luar scope tanpa detail) | lulus | 2026-11-30 |
| `TestApplyEducationMinimum`, `TestMTJobRequiresMinEducation`, `TestEducationSnapshotUnchanged`, `TestHistoryCategory` (2 bulan lalu Kuning, track lain Hijau, 7 bulan Hijau, cooldown 12 Kuning versi 1, cooldown terjadwal belum berlaku, nilai tidak valid 422, withdrawn/hired Hijau, kategori tidak mengubah lamaran, examiner/kandidat 403), `TestHistoryCategoryOutsideScope` | **5 lulus** | 2026-11-30 |
| Playwright `education.spec.ts` (kandidat D3 di lowongan MT: syarat tampil, alasan, tombol kirim hilang; staf melihat Kuning dan alasannya) | **2 lulus** | 2026-11-30 |
| Playwright penuh tanpa `cv.spec.ts` (konfigurasi sementara di luar repo, alat CV tidak terpasang) | **37 lulus** (desktop 34, mobile 3) | 2026-11-30 |
| **2026-11-30** (Paket 3: kebijakan perangkat ujian, layar penuh, PIN sesi) | | |
| `check-all.ps1 -SkipE2E` (gofmt, go vet, go test DB riil, build backend, gen:api, typecheck, lint, Vitest, build frontend); `sqlc diff` dijalankan terpisah karena `sqlc` tidak ada di PATH skrip | **10/10 lulus**, `sqlc diff` exit 0 | 2026-11-30 |
| Unit `internal/exam`: `TestDeviceDecision` (16 kasus: laptop 1440, ponsel Android, iPad, iPadOS menyamar Mac, Mac tanpa layar sentuh, lebar 1023/1024, UA desktop + pointer coarse, laptop layar sentuh pointer fine, header kosong/rusak/tanpa pointer, kebijakan any), `TestParseDeviceHeader`, `TestNewPIN` | lulus | 2026-11-30 |
| `TestExamDevicePolicy` (kebijakan tak dikenal 422, ponsel/tanpa info ditolak 409 tanpa percobaan dan status tetap, audit tanpa UA mentah, laptop attempt_no 1, lanjutkan/start ulang dari ponsel ditolak, simpan tanpa header diterima, jadwal any tetap jalan, digest PIN tidak di JSON), `TestExamFullscreenEvents`, `TestExamSessionPIN` (examiner/recruiter 403, jadwal tak dikenal 404, pin_required/pin_invalid/pin_expired, HMAC bukan PIN/sha256, PIN tidak di audit/monitor, perpanjang tanpa alasan 422 + audit, percobaan berjalan tidak terpengaruh kedaluwarsa, ganti PIN wajib alasan dan PIN lama mati, 429 setelah tebakan berulang, peserta lain tidak terkunci) | **3 lulus** (+ `TestExamActivityLog`, `TestExamProtocolOnRealDB` lulus) | 2026-11-30 |
| Playwright `device-pin.spec.ts` (ponsel 390 px: label + instruksi, tidak mulai, tanpa scroll horizontal; laptop 1440 px: mulai, tombol layar penuh; form Buat jadwal; PIN dari monitor, PIN salah ditolak, PIN benar masuk) | **3 lulus** | 2026-11-30 |
| Playwright penuh tanpa `cv.spec.ts` | **40 lulus** (desktop 37, mobile 3), termasuk `device-pin.spec.ts` | 2026-11-30 |
| **2026-11-30** (Paket 4: pengumuman bertarget, opt-in talent pool) | | |
| `check-all.ps1 -SkipE2E` (gofmt, go vet, go test DB riil, build backend, gen:api, typecheck, lint, Vitest, build frontend); `sqlc diff` manual | **10/10 lulus**, `sqlc diff` exit 0 | 2026-11-30 |
| `TestAnnouncementValidationAndAccess` (recruiter/examiner/kandidat 403; 13 kasus 422 termasuk lowongan tak ada dan di luar scope unit; pengumuman lowongan unit lain tak terlihat dan 404; versi basi 409; tarik beralasan, diaudit, baris tetap; ditarik tidak dapat diubah/diterbitkan ulang; tidak ada hapus), `TestAnnouncementVisibility` (draft, terjadwal besok, lewat batas, ditarik tidak tampil; filter track; sasaran lowongan hanya di lowongan itu; isi `<script>` dikembalikan apa adanya; kandidat pelamar vs bukan pelamar), `TestTalentPoolConsent` (bawaan tidak setuju, idempoten, 2 baris riwayat, UPDATE/DELETE ditolak trigger, staf 403, status di detail lamaran, ekspor privasi, anonimisasi menambah baris `erasure`) | **3 lulus** (+ `TestPrivacyExportAnonymizeAndRetention`) | 2026-11-30 |
| Playwright `announcement.spec.ts` (staf buat + terbitkan pengumuman track; portal desktop dan ponsel 390 px, isi HTML tampil sebagai teks dan skrip tidak dieksekusi, filter track lain tidak menampilkannya; talent pool masuk lalu cabut bertahan setelah muat ulang) | **2 lulus** | 2026-11-30 |
| Playwright penuh tanpa `cv.spec.ts` | **42 lulus (desktop 39, mobile 3)** | 2026-11-30 |
| `test-upgrade.ps1 -FromRef main` (rilis `main` + seed, lalu migrasi branch rilis) | Skema 15 → 20, data utuh | 2026-11-30 |
| **2026-11-30** (Paket 5: laporan MPP Fulfillment per PTK) | | |
| `check-all.ps1 -SkipE2E`; `sqlc diff` manual | **10/10 lulus**, `sqlc diff` exit 0 | 2026-11-30 |
| Unit `TestFillStats` (9 kasus: 2/3 = 66,67, 1/6 = 16,67, 1/8, 0, penuh, lebih dari headcount, 0,125 setengah ke atas), `TestDaysBetweenOrgZone` (6 kasus pergantian hari WIB vs UTC) | lulus | 2026-11-30 |
| `TestMPPReportCountsAndFilters` (5 pelamar: 2 diterima, 1 aktif, 1 ditolak, 1 ditarik = gap 1, 66,67; satu kandidat dua lowongan = 2 lamaran, 1 kandidat; PTK draft/diajukan/ditolak/dibatalkan tidak muncul; filter track/unit; 422 track/unit/rentang; recruiter 403 laporan dan ekspor), `TestMPPReportFillTimeTotalsAndExport` (diterima lebih dari headcount = gap 0, 100,00; time-to-fill hire ke-headcount 10 hari; ringkasan track 50,00 dan 25,00; CSV header, angka sama dengan JSON, judul `=` dinetralkan), `TestMPPReportScopeAndTimezone` (HR OPS vs HR TI vs Super Admin; 31 Okt 17.30 UTC = 1 Nov WIB) | **3 lulus** (+ `TestReportsMatchFixtureAndExport`) | 2026-11-30 |
| Playwright `mpp.spec.ts` (PTK MT dari API, filter track MT, angka baris sesuai, ekspor terunduh) + `admin.spec.ts` | **4 lulus** | 2026-11-30 |
| Playwright penuh tanpa `cv.spec.ts` | **43 lulus (desktop 40, mobile 3)** | 2026-11-30 |
| `test-upgrade.ps1 -FromRef main` | Skema 15 → 21, data utuh; CHECK `exports.kind` memuat `mpp` | 2026-11-30 |
| **2026-11-30** (Paket 6: psikotes Kraepelin/Pauli digital) | | |
| `check-all.ps1 -SkipE2E` | **10/10 lulus** (termasuk `sqlc diff` dan seluruh `go test` DB riil) | 2026-11-30 |
| Unit `internal/exam`: `TestKraepelin*` (deret deterministik, berbeda per peserta/kolom/soal, sebaran 1-9 rata, kunci, validasi jawaban, batas konfigurasi dan durasi, metrik + regresi, kurva menurun dan tanpa jawaban, jawaban terlalu panjang, tanda kecepatan/kolom diulang/durasi, batch offline tidak ditandai), `TestCheckKraepelinPackage`, `TestReleasedFactsReviewOnly` | **12 lulus** | 2026-11-30 |
| `TestKraepelinBankAndPackageRules`, `TestKraepelinAttemptScoringAndReview` (DTO tanpa seed/kunci, deret sama setelah resume dan berbeda antarpeserta, validasi 422, metrik 24/22/2 dan kemiringan -2,6, akses examiner/HR/recruiter, 404 non-Kraepelin, monitor `reviewRequired`), `TestKraepelinReleaseDoesNotMoveApplication` (kunci paket `tes-dasar`: lamaran tetap di Ujian, notifikasi terkirim), `TestKraepelinExpiryComputesMetrics` | **4 lulus** | 2026-11-30 |
| Vitest | **52 lulus** (16 baru: jam kolom, waktu mulai cadangan, input digit, latihan, `sameValue` digit, geometri kurva) | 2026-11-30 |
| Playwright `kraepelin.spec.ts` (staf buat soal + paket baru dengan validasi durasi; ponsel 390 px: latihan, 5 kolom pindah otomatis, kirim otomatis, tanpa scroll horizontal; hasil tanpa identitas, kurva, metrik) | **2 lulus** | 2026-11-30 |
| Playwright penuh tanpa `cv.spec.ts` | **45 lulus** | 2026-11-30 |
| `test-upgrade.ps1 -FromRef c7eddc8` (rilis sebelum Paket 6 + seed, lalu migrasi `main`) | Skema 21 → 22, data utuh (users 9, jobs 8, identities 2, workflow_versions 4) | 2026-11-30 |

## Blocker / keterbatasan saat ini


- Login SSO (OIDC/SAML) tidak dikerjakan.
- WhatsApp: hanya penyedia dev (berkas); penyedia produksi belum disambungkan.
- ClamAV: `main.cvd` belum terunduh (rate limit CDN sampai 2026-11-23 20:38); jalankan `clamav-start.ps1 -Update` setelahnya.
- Redis kini tersedia (manual). Antrean CV via Asynq diuji di dev (backlog); jalur tanpa Redis diuji di Playwright. Cache publik + limiter global lintas instance belum diuji dengan dua instance API.
- Pembacaan CV: OCR per wilayah, batas memori per proses di Windows, dan korpus CV nyata belum ada/diuji; koreksi perspektif hanya untuk kertas datar (detail `docs/cv-parsing.md`).
- Unit systemd (termasuk `ats-cvworker.service`) belum dijalankan di server Linux.

## Langkah konkret berikutnya

1. Uji pembacaan CV dengan sampel CV nyata yang disetujui pemiliknya (tidak di-commit); kalibrasi heading/penanda dari kegagalan nyata.
2. Jalankan unit systemd + preflight CV dan ClamAV (`clamdscan --fdpass`) di server Linux staging; ulangi `cveval` dan backlog di host produksi.
3. Keputusan legal untuk nilai retensi sebelum `retention.auto_enabled` diaktifkan.
4. Penyedia WhatsApp produksi dan SSO bila dibutuhkan.

Reproduksi pembacaan CV: `powershell -File ops\windows\cv-tools.ps1`, isi `CV_*` di `.env`, `powershell -File ops\windows\cv-check.ps1 -Mode all`, `start.ps1`, buka `/akun/profil` -> "Isi profil dari CV".
