# Paket Kesiapan VAPT

Belum ada VAPT atau audit independen yang dilakukan. Paket ini menyiapkan pengujian oleh pihak ketiga (BRD 7.3, K-29, K-30, milestone M4). Pindai internal di bagian 8 adalah kebersihan dasar sebelum VAPT, **bukan** pengganti VAPT dan bukan klaim lulus uji keamanan.

## 1. Rujukan

| Bahan | Lokasi |
|---|---|
| Arsitektur, batas modul | `docs/architecture/architecture.md` |
| Threat model | `docs/security/threat-model.md` |
| Pemetaan kontrol ASVS / Top 10 | `docs/security/asvs-mapping.md` |
| Matriks peran × izin × scope | `docs/product/authorization.md` |
| Kontrak API | `contracts/openapi.yaml` (endpoint admin lama belum tercantum, lihat `known-issues.md`) |
| SBOM dan lisensi | `docs/handover/sbom.cdx.json` (CycloneDX 1.5), `docs/handover/dependencies.md` |
| Email deliverability dan webhook | `docs/operations/email-deliverability.md` |

## 2. Aturan main

| Aturan | Isi |
|---|---|
| Lingkungan | Staging khusus, dibangun dari **artefak rilis yang sama** dengan kandidat go-live (`ops/linux/build-release.sh`): tarball + `.sha256` + `sbom.cdx.json` di dalamnya. Produksi di luar scope |
| Data | Seed fiktif (PT Arunika Daya Persada) + peserta sintetis (`loadseed`). Data pelamar nyata dilarang di staging (BRD 7.3) |
| Konfigurasi staging | Sama dengan produksi: `APP_ENV=production`, `RATE_LIMIT_SCALE=1`, `STRICT_SENSITIVE_LIMITS=true`, `PUBLIC_ORIGIN` https, `SCAN_COMMAND` ClamAV, MFA wajib peran berwenang. Sandi akun uji dibuat lewat tautan atur sandi, bukan sandi bawaan |
| Dilarang | DoS volumetrik, rekayasa sosial, serangan fisik, serangan ke penyedia SMTP/WhatsApp/infrastruktur pihak ketiga, mengubah atau menghapus log audit host |
| Batas laju | Limiter aktif seperti produksi (mis. login 20/menit/IP). Uji brute force dilakukan dengan sadar batas ini; penguji tidak meminta limiter dimatikan |
| Bukti | Setiap temuan menyertakan request/response yang disamarkan dan `requestId` (header `X-Request-ID`) agar dapat dilacak di log JSON dan `audit_logs` |
| Pemulihan | Snapshot database staging sebelum uji (`ops/backup`); staging dipulihkan dari snapshot itu, bukan dari `seed --reset` |
| Kontak | Penanggung jawab teknis vendor dan PIC keamanan pelanggan, nama dan nomor diisi saat penjadwalan; temuan Critical dilaporkan langsung, tidak menunggu laporan akhir |

## 3. Lingkup

| Permukaan | Alamat | Autentikasi |
|---|---|---|
| Portal karier publik dan akun kandidat | `https://<staging>/`, `/lowongan/*`, `/akun/*`, `/ujian/*` | Sesi cookie + CSRF |
| Back office | `https://<staging>/staf/*` | Sesi cookie + CSRF + MFA per peran |
| API aplikasi | `https://<staging>/api/v1/*` | Sesi cookie + header `X-CSRF-Token` |
| API tarik HRIS | `/api/v1/integrations/hris/items`, `/items/{ref}/result` | Bearer token `atsh_` (hanya hash di DB), limiter global + per klien |
| Webhook status email | `/api/v1/integrations/email-events` | Bearer token `atse_` terpisah dari HRIS |
| Harus **tidak** terjangkau dari luar (diverifikasi) | `/metrics`, health worker, port PostgreSQL/Redis | Hanya loopback |

Di luar scope: infrastruktur di luar host aplikasi, layanan pelanggan lain, model AI lokal (Ollama, bawaan mati).

## 4. Akun uji per peran (data seed)

| Akun | Peran dan scope | Kegunaan uji |
|---|---|---|
| `admin@arunika.example` | Super Admin | Konfigurasi, token integrasi, peran kustom |
| `hr.ops@arunika.example` | HR Admin unit Operasional Pabrik | IDOR lintas unit terhadap `hr.ti` |
| `hr.ti@arunika.example` | HR Admin unit Teknologi Informasi | Pasangan uji lintas unit |
| `rekruter.ops@arunika.example` | Recruiter unit Operasional Pabrik | Scope unit |
| `rekruter.ti@arunika.example` | Recruiter satu lowongan (Backend Engineer) | Scope lowongan (paling sempit) |
| `hm.ops@arunika.example` | Hiring Manager lowongan Operator Produksi | Approval, delegasi |
| `penguji@arunika.example` | Examiner | Tidak boleh melihat identitas kandidat |
| `sari.kandidat@contoh.test`, `budi.kandidat@contoh.test` | Kandidat A dan B | IDOR antar-kandidat |

Pasangan empat mata (koreksi NIK, offer, template, batch HRIS) butuh dua akun berizin berbeda; Super Admin + HR Admin unit yang sama cukup.

## 5. Checklist kontrol

Hasil yang diharapkan di setiap butir: objek di luar scope **404**, aksi tanpa izin atas objek yang terlihat **403**, versi basi **409**.

| Area | Yang diuji | Kontrol yang seharusnya menahan |
|---|---|---|
| Autentikasi | Brute force login, enumerasi akun (respons login identik, registrasi netral), reset sandi sekali pakai, MFA replay, kode pemulihan sekali pakai, akun dibekukan tetap tidak bisa masuk | Argon2id, limiter, `TestMFAEnrollmentLoginRecoveryAndReset` |
| Sesi | Fiksasi (rotasi saat login), revoke saat logout/reset/nonaktif/pembekuan, atribut cookie | Token acak 32 byte, digest di DB |
| CSRF | Mutasi tanpa token, origin asing, `Sec-Fetch-Site` lintas situs | `sessions.CSRF()` |
| Akses (IDOR) | Lamaran, dokumen, ekspor, attempt ujian, interview, offer, MCU, onboarding, permintaan DSAR lintas unit/kandidat | Scope di query, 404 |
| Empat mata | Pengaju menyetujui permintaannya sendiri: koreksi NIK, offer, terbit template offer, batch HRIS | CHECK DB empat mata (penyetuju bukan pengaju, mis. `nik_corrections_four_eyes`) + 409 |
| Delegasi approval | Delegasi ke diri sendiri, memperluas scope lewat delegasi, memakai delegasi yang sudah dicabut/kedaluwarsa | Grant sementara dibaca ulang tiap request |
| Data pribadi | Reveal NIK/rekening/BPJS/NPWP tanpa izin atau tanpa alasan, kebocoran NIK di dokumen offer, examiner menerima identitas, data talent pool melebihi nama/kota/jenjang | `identity.reveal` + audit, `SealValue`, DTO terbatas |
| Hak subjek data | Unduhan DSAR milik kandidat lain, unduhan sesudah 7 hari, penghapusan yang meninggalkan data di snapshot/ekspor, pembatasan yang masih mengizinkan pemrosesan | Scope akun, token unduhan kedaluwarsa, anonimisasi satu transaksi |
| Integrasi bertoken | Token HRIS di webhook email dan sebaliknya, token dicabut masih diterima, token tampil ulang di UI/log, replay event status email, status turun (bounced ke delivered) | `integration_clients.purpose`, hash token, status hanya naik |
| Ujian | Kebocoran kunci/bobot/seed di DTO, replay `opId`, manipulasi `baseRevision`, submit ganda, perpanjangan waktu, PIN sesi, kebijakan perangkat | Protokol ujian (`docs/PROMPT-ATS-CLAUDE-CODE.md`) |
| Unggahan | Tipe berbahaya bersamaran, ukuran, path traversal nama berkas, EICAR, unduhan bertanda tangan di luar scope atau kedaluwarsa | Signature byte, karantina, ClamAV, URL 60 s |
| Injeksi | SQL (termasuk filter/sort), formula CSV pada ekspor dan berkas HRIS, header email, placeholder template (`{{isi}}` pengumuman, offer), rule DSL workflow | sqlc terparameter, `TestSafeCell`, allowlist placeholder, DSL tanpa eval |
| Konfigurasi | Header keamanan, CSP, HSTS, `/metrics` dan endpoint internal tidak terekspos, pesan galat tanpa detail internal | `ops/nginx`, `platform.Fail` |
| Komponen | Versi pustaka dari SBOM terhadap basis data kerentanan | Bagian 8 |

## 6. Kriteria masuk dan keluar

**Masuk** (semua wajib sebelum penguji mulai):

1. Staging berjalan dari tarball yang checksum-nya cocok dengan `.sha256`, dan SBOM tarball itu diserahkan ke penguji.
2. `ops\windows\check-all.ps1` (termasuk pindai rahasia) dan Playwright penuh lulus pada commit rilis.
3. Pindai bagian 8 diulang pada commit rilis: tidak ada kerentanan **terjangkau** di Go, tidak ada temuan `npm audit --omit=dev`, pindai rahasia bersih.
4. Akun uji aktif dengan MFA, snapshot database staging tersedia.

**Keluar** (K-30): seluruh temuan Critical/High **diperbaiki dan lulus retest**, atau punya risk acceptance tertulis dari pejabat berwenang pelanggan. Medium punya target perbaikan yang disepakati. Laporan akhir penguji + register bagian 7 diserahkan bersama dokumen BAST.

## 7. Register temuan dan alur penutupan

Status: Baru -> Dikonfirmasi -> Diperbaiki -> Retest lulus -> Ditutup (atau Diterima sebagai risiko, dengan persetujuan tertulis pemilik).

Target perbaikan di bawah adalah **usulan** vendor dan berlaku setelah disepakati di kontrak:

| Severity (CVSS 3.1) | Perbaikan | Retest |
|---|---|---|
| Critical (9.0-10.0) | <= 3 hari kerja, mitigasi sementara di hari yang sama bila memungkinkan | Oleh penguji, sebelum go-live |
| High (7.0-8.9) | <= 7 hari kerja | Oleh penguji, sebelum go-live |
| Medium (4.0-6.9) | <= 30 hari kerja atau sesuai kesepakatan | Vendor + bukti, penguji bila diminta |
| Low / Info | Backlog rilis berikutnya | Vendor |

Setiap perbaikan wajib membawa **test otomatis** yang gagal sebelum perbaikan dan lulus sesudahnya (test integrasi DB riil di `backend/internal/app` atau spec Playwright), dicatat di kolom Retest, agar temuan yang sama tidak muncul lagi.

| ID | Judul | Severity (CVSS) | Komponen | Bukti (request/response, requestId) | Status | Penanggung jawab | Target perbaikan | Retest (tanggal, test, hasil) |
|---|---|---|---|---|---|---|---|---|

## 8. Pindai internal pra-VAPT

Dijalankan 2026-12-03 pada branch `feat/2-10-privasi-kepatuhan` (Pekerjaan 2-10 bagian e).

| Pindai | Alat | Sebelum | Sesudah |
|---|---|---|---|
| Kerentanan Go, target linux/amd64 dan windows | `govulncheck` v1.10.0, DB vuln.go.dev per 2026-11-24 | 34 terjangkau (stdlib go1.26.0, pgx, x/net) | **0 terjangkau**, 0 di paket yang diimpor, 1 di modul yang tidak diimpor (INT-09) |
| Kerentanan npm produksi (yang ikut bundel) | `npm audit --omit=dev` (npm 11.19) | 1 High | **0** |
| Kerentanan npm pengembangan (tidak ikut rilis) | `npm audit` | 16 (3 Critical, 5 High, 8 Moderate) | 13 (2 Critical, 3 High, 8 Moderate), lihat INT-06 sampai INT-08 |
| Rahasia di berkas ter-track | `node ops/tools/secret-scan.mjs` (13 aturan, `--self-test` lulus) | 5 temuan: 2 positif palsu (placeholder), 3 DSN lokal | **Bersih**, 3 peringatan DSN lokal (INT-10) |
| Rahasia di seluruh riwayat git (82 commit, semua ref) | `node ops/tools/secret-scan.mjs --history` | Sama | **Bersih**, 3 peringatan yang sama |
| SBOM | `node ops/tools/dependency-inventory.mjs` | Tidak ada (inventaris Markdown basi sejak 2026-11-21) | 91 komponen (Go 42 termasuk `std` go1.26.11, npm 49), semua berlisensi SPDX, 0 "PERIKSA MANUAL" |

Register internal (ditutup oleh vendor; bukan temuan penguji independen):

| ID | Temuan | Severity | Tindakan | Status | Penanggung jawab | Retest |
|---|---|---|---|---|---|---|
| INT-01 | Pustaka standar go1.26.0: 33 dari 34 kerentanan terjangkau (net/http, crypto/tls, crypto/x509, net/url, net/mail, net/textproto, encoding/xml, encoding/asn1); 7 di antaranya juga lewat x/net | High | `toolchain go1.26.11` di `backend/go.mod` (`go 1.26.0` tetap minimum; `GOTOOLCHAIN=auto` mengunduh patch itu) | Ditutup | Developer 2 | govulncheck 0 terjangkau; check-all + Playwright lulus |
| INT-02 | `github.com/jackc/pgx/v5` v5.7.5, GO-2026-5004 (SQL injection lewat `SanitizeSQL`) | High; nyata Rendah karena pool memakai mode bawaan `cache_statement` yang tidak melewati `SanitizeSQL`. Menjadi nyata bila DSN diberi `default_query_exec_mode=simple_protocol` (mis. PgBouncer) | Naik ke v5.9.2 | Ditutup | Developer 2 | Sama |
| INT-03 | `golang.org/x/net` v0.38.0: 7 kerentanan HTTP/2 terjangkau (sebagian sama dengan salinan h2 di net/http) | High | Naik ke v0.62.0: v0.60.0 sudah menutup yang terjangkau, v0.62.0 juga menutup 2 di paket yang diimpor (ikut menaikkan `golang.org/x/crypto` ke v0.58.0) | Ditutup | Developer 2 | Sama |
| INT-04 | `react-router` 7.6.2 (ikut bundel): open redirect/XSS, redirect eksternal lewat path tak tepercaya, constructor injection turbo-stream | High | Naik ke 7.18.7 | Ditutup | Developer 2 | `npm audit --omit=dev` 0; Playwright lulus |
| INT-05 | Dev: `vite` 6.3.5 (`server.fs.deny` bisa dilewati lewat backslash di Windows), `vitest` 3.2.4 (UI server baca berkas), `cross-spawn` (injeksi perintah di Windows) | Critical/High (mesin pengembang Windows) | `vite` 6.4.6, `vitest` 3.2.7, `npm audit fix` | Ditutup | Developer 2 | Vitest, build, Playwright lulus |
| INT-06 | Dev: `vitest`/`tinypool`/`@vitest/mocker` (prototype pollution ke RCE lewat opsi worker; path traversal mocker). Perbaikan hanya di vitest 5 (major) | Critical (npm); nyata Rendah: opsi worker tidak dikendalikan input luar, tidak ikut rilis | Paket pembaruan alat pengembangan bersama: vitest 5 | Diterima sementara, target sebelum go-live | Developer 1 + 2 | - |
| INT-07 | Dev: `@playwright/test` 1.53.1, browser diunduh tanpa verifikasi keaslian | High; nyata Rendah: browser sudah terpasang, hanya saat instal ulang | Paket yang sama: Playwright 1.65 + unduh ulang browser | Diterima sementara, target sebelum go-live | Developer 1 + 2 | - |
| INT-08 | Dev/build: `tar` 7.5.x lewat `@tailwindcss/oxide` (symlink containment); `typescript-eslint`/`minimatch` (ReDoS) | High / Moderate; nyata Rendah: tidak memproses arsip atau pola dari luar | Paket yang sama: Tailwind 4 terbaru, typescript-eslint 8.74 | Diterima sementara, target sebelum go-live | Developer 1 + 2 | - |
| INT-09 | `golang.org/x/crypto` v0.58.0, GO-2026-5932 di paket yang **tidak** diimpor; perbaikan baru tersedia sebagai pseudo-version | Info | Naikkan saat rilis resmi tersedia | Dipantau | Developer 2 | govulncheck tidak melaporkan di paket yang diimpor |
| INT-10 | DSN dengan sandi role dev lokal di `frontend/playwright.config.ts` (nilai bawaan), `tests/load/run-load.ps1`, `docs/STATUS.md`. Hanya untuk DB lokal sekali pakai, tidak berlaku di server mana pun | Low | Ganti nilai bawaan dengan `E2E_DATABASE_URL`/parameter wajib; sepakati dulu karena mengubah alur kerja E2E kedua developer | Baru | Developer 1 (pemilik berkas) | Pindai rahasia tanpa peringatan |

## 9. Mengulang pindai (wajib sebelum setiap rilis dan sebelum VAPT)

```bash
# Rahasia (offline, juga dijalankan check-all.ps1); --self-test membuktikan setiap aturan masih mendeteksi contohnya
node ops/tools/secret-scan.mjs --self-test
node ops/tools/secret-scan.mjs
node ops/tools/secret-scan.mjs --history

# Kerentanan Go (butuh internet ke vuln.go.dev). Target linux/amd64 sama dengan artefak rilis.
go install golang.org/x/vuln/cmd/govulncheck@v1.10.0
cd backend && GOOS=linux GOARCH=amd64 govulncheck ./...     # lulus: "Your code is affected by 0 vulnerabilities."

# Kerentanan npm
cd frontend && npm audit --omit=dev                          # lulus: exit 0 (yang ikut bundel)
cd frontend && npm audit                                     # alat pengembangan, ditriase ke register

# SBOM + inventaris lisensi (artefak rilis membuat SBOM-nya sendiri lewat build-release.sh)
node ops/tools/dependency-inventory.mjs
```

Gagal dan tindakannya:

| Gejala | Tindakan |
|---|---|
| govulncheck melaporkan kerentanan terjangkau di `stdlib` | Naikkan baris `toolchain` di `backend/go.mod` ke patch yang disebut "Fixed in" |
| govulncheck melaporkan modul | `go get <modul>@<versi perbaikan>` (bukan `go mod tidy`, yang mengubah baris lain), lalu `go build ./...`, `go vet ./...`, test integrasi, govulncheck ulang |
| `npm audit --omit=dev` gagal | `npm install --save-exact <paket>@<versi perbaikan>`, lalu typecheck, lint, Vitest, build, Playwright |
| Pindai rahasia gagal | Anggap nilainya bocor: cabut/rotasi di sumbernya dulu, baru hapus dari repo. Nilai di riwayat yang sudah di-push tetap terbaca publik walau berkasnya dihapus |
| Perbaikan hanya ada di versi major | Catat di register dengan risiko nyata, penanggung jawab, dan target; jangan memaksa `npm audit fix --force` |
