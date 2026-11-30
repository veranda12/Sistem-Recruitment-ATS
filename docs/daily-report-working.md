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
| 11 | (belum diisi) | | | |

## Cara menambah pengerjaan

- Tambahkan bagian baru di bawah pengerjaan terakhir dengan judul `## Pengerjaan N: <apa yang dikerjakan> (<tanggal>, <sesi atau agent>)`.
- Isi minimal: status, file baru dan yang diubah, migrasi atau endpoint baru, hasil verifikasi yang benar-benar dijalankan, keputusan atau deviasi, dan yang belum selesai.
- Tambahkan barisnya di indeks. Jangan mengubah atau menghapus bagian pengerjaan lain.
- Jangan tulis kata sandi, DSN, atau kunci ke file ini.
- Sebelum menulis migrasi, cek `backend/db/migrations`. Per 2026-11-30 migrasi terakhir adalah `0022` (branch `feat/paket-6-kraepelin`); migrasi berikutnya `0023`.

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

## Pengerjaan 11: (belum diisi)

_Sesi atau agent yang mengerjakan pengerjaan berikutnya mengganti judul ini dengan judul pengerjaannya, mengisi indeks, dan menulis bagiannya di sini._
