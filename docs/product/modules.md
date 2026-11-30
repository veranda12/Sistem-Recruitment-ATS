# Spesifikasi Modul

Ringkas per modul: layar, aktor, precondition, API (relatif `/api/v1`, detail payload/error di `contracts/openapi.yaml`), tabel/constraint, scope akses, validasi, kejadian bersamaan, dan tes penerimaan yang benar-benar ada. Status uji aktual ada di `docs/STATUS.md`.

## Karier publik

| Aspek | Isi |
|---|---|
| Layar | `/` beranda + daftar + filter (kata kunci, unit, lokasi, jenis kerja, track) di URL; label track di kartu dan detail; `/lowongan/:slug` detail + CTA Lamar |
| Aktor | Publik, kandidat |
| API | `GET /org`, `GET /jobs?unit&location&type&track&q&cursor&limit<=50`, `GET /jobs/{slug}` |
| Data | `job_openings` (status `draft/published/closed`, `track`), indeks parsial lowongan terbit |
| Akses | Hanya `published` dan `closed` (detail); draft = 404 |
| Validasi | Filter allowlist (422 untuk nilai lain), kata kunci <= 100 karakter, cursor opaque |
| Bersamaan | Cache publik TTL 30 s di Redis bila ada, diinvalidasi saat publish/close; status apply selalu diperiksa di transaksi |
| Tes | `TestCandidateToRecruiterSlice`; E2E `portal karier: daftar, filter di URL...`; `TestPublicJobsTrackFilter`, `TestDraftJobTrackHiddenFromPublic`; E2E `track.spec.ts` (filter track di URL, ponsel 390 px) |

### Pengumuman resmi (Paket 4 BRD, Bab 2.1)

| Aspek | Isi |
|---|---|
| Layar | Staf `/staf/pengumuman` (daftar per status, buat/ubah, terbitkan, tarik beralasan). Publik: blok "Pengumuman" di `/` (mengikuti filter track) dan "Pengumuman lowongan ini" di `/lowongan/:slug`. Kandidat: "Pengumuman lowongan yang Anda lamar" di `/akun` |
| API | Publik `GET /announcements?track=`, `GET /jobs/{slug}` (`announcements`). Kandidat `GET /me/announcements`. Staf `GET|POST /staff/announcements`, `PUT /staff/announcements/{id}`, `POST /staff/announcements/{id}/publish|withdraw` |
| Data | `announcements` (0020): sasaran `all`/`track`/`job` (CHECK konsisten), periode tampil (`visible_until` kosong = tanpa batas, bila diisi harus setelah mulai), status `draft/published/withdrawn`, `version`, alasan penarikan. Tidak ada hapus |
| Akses | `announcements.manage` (HR Admin, Super Admin). Sasaran `all`/`track` boleh oleh pemegang izin berscope apa pun; sasaran lowongan wajib lowongan dalam scope (di luar scope = 422 saat membuat, 404 saat mengubah, tidak tampil di daftar staf) |
| Validasi | Judul 3 sampai 200, isi 1 sampai 5000 karakter (teks polos, dirender sebagai teks React tanpa HTML), track dari allowlist, lowongan milik organisasi; alasan tarik 5 sampai 500 |
| Bersamaan | Ubah, terbit, tarik memakai `version` (basi = 409 `stale_version`); baris di-lock `FOR UPDATE`. Daftar portal memakai cache publik 30 detik (diinvalidasi saat ubah/terbit/tarik); pengumuman terjadwal muncul paling lambat ±30 detik setelah waktunya |
| Tes | `TestAnnouncementValidationAndAccess`, `TestAnnouncementVisibility`; E2E `announcement.spec.ts` |

## Akun dan profil

| Aspek | Isi |
|---|---|
| Layar | `/daftar`, `/verifikasi-email`, `/masuk`, `/lupa-sandi`, `/atur-ulang-sandi`, `/akun/profil` (identitas, pendidikan, pengalaman, dokumen), `/akun` (lamaran + timeline) |
| API | `POST /auth/register|login|logout|verify-email|resend-verification|forgot-password|reset-password`, `GET /auth/session`, `GET|PUT /me/profile`, `GET|POST /me/documents`, `DELETE /me/documents/{id}` |
| Data | `users`, `sessions`, `email_tokens` (digest), `candidate_profiles` (version), `candidate_identities` (`UNIQUE(org_id, nik_blind_index)`), `identity_claims` |
| Akses | `/me/*` hanya pemilik; dokumen hanya pemilik atau staf dalam scope lamaran pemilik |
| Validasi | NIK 16 digit ASCII (spasi/titik/strip diabaikan); sandi >= 10 huruf+angka; profil lengkap (telepon, tanggal lahir, kota, pendidikan) sebelum melamar; syarat pendidikan lowongan dicek terhadap profil terkini saat melamar (409 `education_not_met`, pesan menyebut syarat dan jenjang/IPK kandidat), lamaran lama tetap memakai snapshot-nya; dokumen <= 5 MiB, signature PDF/DOCX/JPG/PNG |
| Bersamaan | Registrasi serentak NIK sama -> satu master, sisanya klaim manual; edit profil basi -> 409 |
| Tes | `TestConcurrentSameNIKRegistration`, `TestCandidateToRecruiterSlice`, `TestDocumentUploadScanAndScopedDownload`, `TestApplyEducationMinimum`, `TestEducationSnapshotUnchanged`, unit `TestEducationShortfall`; E2E registrasi->verifikasi->profil->apply, unggah CV, `education.spec.ts` (kandidat D3 di lowongan S1/D4) |

### Persetujuan talent pool (Paket 4 BRD, Bab 7.5)

| Aspek | Isi |
|---|---|
| Layar | `/akun/profil` bagian "Talent pool" (checkbox tidak tercentang bawaan, teks persetujuan dari server, status dan versi). Detail lamaran staf: baris "Talent pool" (hanya status) |
| API | `GET|PUT /me/talent-pool` (`{optIn}`); `ApplicationDetail.talentPool.optedIn` |
| Data | `talent_pool_consents` (0020) append-only lewat trigger `forbid_mutation`: `opted_in`, `consent_version`, `source` (`candidate`/`erasure`), waktu. Status = baris terbaru; tidak ada kolom status kedua. Teks dan versi di `recruitment.TalentPoolConsentText/Version` |
| Akses | Hanya kandidat atas dirinya (`/me`); staf tidak dapat mengubah (403) dan hanya melihat status |
| Bersamaan | Baris user di-lock `FOR UPDATE`; nilai sama dengan status sekarang tidak menambah riwayat (idempoten) |
| Privasi | Ekspor permintaan akses memuat bagian `talent_pool`; anonimisasi menambah baris `opted_in=false, source='erasure'` bila sedang setuju, riwayat lama tetap |
| Tes | `TestTalentPoolConsent`; E2E `announcement.spec.ts` (masuk lalu cabut, bertahan setelah muat ulang) |
| Belum | Pencarian/pemanfaatan talent pool oleh staf (paket tersendiri) |

## ATS (requisition, lowongan, lamaran, interview, keputusan)

| Aspek | Isi |
|---|---|
| Layar | `/staf/permintaan` (track, alasan, line, target tanggal masuk), `/staf/lowongan` (track, kuota, pendidikan minimum dan IPK minimum, pilih permintaan yang disetujui, ubah kuota), `/staf/lamaran` (tabel / kartu di ponsel, filter track), `/staf/lamaran/:id` (snapshot, histori, kategori histori Hijau/Kuning, interview, scorecard, dokumen, tindakan) |
| Aktor | HR Admin, Recruiter, Hiring Manager |
| API | `GET|POST /requisitions` (filter `unitCode`), `POST /requisitions/{id}/{submit|cancel|approve|reject}`, `GET|POST /staff/jobs` (track, quota, requisitionId, minEducation, minGpa), `PATCH /staff/jobs/{id}` (hanya kuota, `expectedVersion`), `POST /staff/jobs/{id}/{publish|close}`, `GET /applications?track=`, `GET /applications/{id}` (memuat `historyCategory`), `POST /applications/{id}/transitions|approvals|reveal-identity|interviews|decision-notice`, `POST /interviews/{id}/reschedule|cancel|evaluations`, `GET /staff/interviews` |
| Data | `requisitions` (track, line, target_join_date, reason_category; `UNIQUE (org_id, id, track)`), `job_openings` (track, quota; FK komposit ke requisition agar track sama), `workflows.track` (NULL = workflow umum; migrasi 0017), `job_openings.min_education`/`min_gpa` (migrasi 0018), pengaturan `history.cooldown_months.<TRACK>`, `job_openings.requisition_id`, `job_applications` (version), `transition_history`, `approvals`, `interviews`, `interview_panelists` (exclusion constraint), `interview_changes`, `evaluations` |
| Akses | Scope unit/lowongan per permission; di luar scope = 404; HM hanya lowongan yang ditugaskan + requisition miliknya |
| Validasi | Transisi: `expectedVersion`, edge harus ada di versi workflow lamaran, guard rule; tolak wajib alasan; interview: zona IANA, 15-480 menit, 1-10 interviewer aktif; track dari allowlist (OPERATOR, STAFF, MT_S1_D4); total kuota lowongan draft/published per requisition tidak melebihi headcount (422 di aplikasi); lowongan closed tidak bisa diubah kuotanya; target tanggal masuk tidak boleh lewat saat diajukan (tanggal hari ini di zona organisasi); workflow lowongan sesuai track: workflow ber-track hanya untuk track yang sama, lowongan MT_S1_D4 wajib workflow track MT, workflow umum hanya untuk OPERATOR/STAFF (422 `workflowKey`, diperiksa setelah track diwarisi); terbit hanya bila terhubung ke permintaan tenaga kerja yang disetujui di unit yang sama dan workflow sesuai track (409 `requisition_required` / `workflow_track_mismatch`); lowongan terbit lama tanpa permintaan tetap dapat ditutup; pendidikan minimum `SMA_SMK` < `D3` < `S1_D4` < `S2` (D4 setara S1, `Lainnya` tidak memenuhi), IPK minimum 0-4 hanya bersama jenjang, lowongan MT_S1_D4 wajib minimal S1_D4 (422 `minEducation`, juga untuk track warisan), syarat tidak dapat diubah setelah lowongan dibuat; kategori histori: KUNING bila ada lamaran ditolak di track yang sama dalam masa cooldown (bawaan 6 bulan, per track, nilai berlaku sesuai `effective_at`), dihitung dari semua lamaran kandidat, detail lamaran di luar scope hanya track dan tanggal, tidak mengubah status lamaran |
| Bersamaan | Kuota dihitung setelah requisition di-lock `FOR UPDATE`, sehingga dua pembuatan lowongan paralel hanya satu yang berhasil; lamaran di-lock `FOR UPDATE`; versi basi 409; interviewer bentrok ditolak DB (termasuk serentak); lamaran tidak aktif membatalkan interview terjadwal; pemberitahuan keputusan sekali |
| Tes | `TestInterviewsScorecardDecision`, `TestRequisitionApprovalAndJob`, `TestApprovalGuardsOnRealDB`; E2E `keputusan rekrutmen`; `TestTrackRequisitionCreateRead`, `TestJobInheritsRequisitionTrack`, `TestJobQuotaWithinHeadcount`, `TestJobQuotaRace`, `TestTrackScopeNotFound`, `TestTrackQuotaAudit`, `TestJobWorkflowMatchesTrack`, `TestPublishRequiresApprovedRequisition`, `TestMTJobRequiresMinEducation`, `TestHistoryCategory`, `TestHistoryCategoryOutsideScope`, unit `TestCategorize`; E2E `education.spec.ts` (badge Kuning), `track.spec.ts` (permintaan MT, disetujui, lowongan, batas kuota, terbit dengan dan tanpa permintaan) |

## Workflow

| Aspek | Isi |
|---|---|
| Layar | `/staf/workflow`, `/staf/workflow/:id` (editor formulir dapat dioperasikan keyboard, inspector syarat, validasi, simulasi, versi, rollback) |
| API | `GET /workflows`, `GET /workflows/{id}`, `PUT /workflows/{id}/draft`, `POST /workflows/{id}/validate|simulate|publish|rollback`, `GET /workflows/{id}/versions` |
| Data | `workflows` (draft + revision), `workflow_versions` (immutable), `workflow_stages`, `workflow_activations` |
| Akses | Baca `workflows.read`, ubah `workflows.manage`, terbit/rollback `workflows.publish` |
| Validasi | Satu start, terminal eksplisit (tepat satu `rejected`), tanpa siklus, target ada, semua terjangkau, cabang bersyarat wajib default, terminal tanpa edge keluar, approval wajib peran + kuorum; rule allowlist field/operator, kedalaman <= 4, node <= 32, evaluasi <= 100 per event; null = tidak memenuhi |
| Bersamaan | Publish mengunci workflow (nomor versi unik); draft basi 409; lamaran berjalan tetap di versinya; event ber-execution ID unik |
| Tes | `definition_test.go`, `TestWorkflowPublishVersioningAndPin`, `TestWorkflowEventBranchesOnRealDB` |

## Assessment (ujian)

| Aspek | Isi |
|---|---|
| Layar | Kandidat: `/akun/ujian`, `/ujian/:attemptId` (soal, opsi berlabel, status simpan, sisa waktu, navigator dijawab/ragu, drawer di ponsel, bukti penerimaan). Staf: `/staf/bank-soal`, `/staf/ujian`, `/staf/ujian/:id` (monitoring, undang, rilis), `/staf/penilaian/:attemptId` |
| API | Kandidat: `GET /me/exam-invitations`, `POST /exam-invitations/{id}/start`, `GET /exam-attempts/{id}`, `PUT /exam-attempts/{id}/answers`, `POST /exam-attempts/{id}/submit|heartbeat`. Staf: `/exam-banks...`, `/questions/{id}/versions`, `/exam-packages/{key}/versions`, `/exam-schedules...`, `POST /exam-schedules/{id}/pin`, `POST /exam-schedules/{id}/pin/extend`, `/exam-attempts/{id}/review|essay-grades` |
| Data | lihat ERD bagian ujian |
| Akses | Peserta hanya attempt miliknya; examiner tanpa identitas kandidat; rilis butuh `results.release` per scope lamaran |
| Validasi | Batch <= 50 item, body <= 256 KiB, opsi harus milik item, pilihan tunggal <= 1, esai <= 10.000 karakter; impor CSV divalidasi per baris dengan pratinjau |
| Bersamaan | Lock attempt yang sama untuk save/submit/expiry; deadline dari jam DB setelah lock; receipt per opId; submit sekali; worker expiry vs submit serentak -> satu finalisasi |
| Tes | `TestExamProtocolOnRealDB`, `TestExamBranchesDeadlineAndExpiry`, `TestBankImportAndPackageVersioning`, `bank_test.go`; Vitest `autosave.test.ts`, `draftStore.test.ts`; E2E ujian (offline/reconnect/refresh/submit), ponsel; k6 + rekonsiliasi. Paket 3: `TestDeviceDecision`, `TestParseDeviceHeader`, `TestNewPIN`, `TestExamDevicePolicy`, `TestExamFullscreenEvents`, `TestExamSessionPIN`; E2E `device-pin.spec.ts` |

### Kebijakan perangkat, layar penuh, PIN sesi (Paket 3 BRD, Bab 5.1, 5.6, 5.8)

| Aspek | Isi |
|---|---|
| Kebijakan perangkat | Per jadwal: `any` (bawaan) atau `desktop_only` (Laptop/PC, `screen.width` minimal 1024 px, pointer utama bukan sentuh, UA bukan ponsel/tablet, iPadOS yang melapor sebagai Mac ditolak lewat `maxTouchPoints`). Klien mengirim header `X-Exam-Device`; server memutuskan dengan fungsi murni `exam.DeviceDecision` |
| Kapan diperiksa | Start, start ulang, dan `GET /exam-attempts/{id}` (tombol "Lanjutkan ujian"). **Tidak** diperiksa saat simpan/kirim jawaban, supaya jawaban yang sudah dikerjakan tidak pernah ditolak |
| Penolakan | `409 device_not_allowed` dengan instruksi; tidak membuat percobaan, tidak memakai jatah, status peserta tetap. Dicatat di `audit_logs` (`exam.start_rejected`, outcome `denied`, kebijakan, alasan, lebar layar, golongan perangkat; tanpa user-agent mentah) |
| Layar penuh | Tombol "Masuk layar penuh" di ruang ujian (tidak dipaksa; disembunyikan bila browser tidak mendukung). Masuk/keluar dicatat sebagai `fullscreen_enter`/`fullscreen_exit` di log perilaku dan ringkasan monitor |
| PIN sesi | Opsional per jadwal (`pinRequired`). Pengawas (`exams.proctor`) menerbitkan PIN 6 digit (crypto/rand) berlaku 1 sampai 120 menit (bawaan 10); PIN tampil sekali, database menyimpan HMAC-SHA256 berkunci. Mengganti dan memperpanjang wajib alasan dan diaudit (`exam.pin_issue`, `exam.pin_extend`). PIN hanya gerbang untuk membuat percobaan baru; percobaan berjalan tidak terpengaruh kedaluwarsa. Tebakan dibatasi 10 per 10 menit per peserta (5 tanpa Redis); kode galat `pin_required`, `pin_invalid`, `pin_expired`, 429 |
| Layar staf | `/staf/ujian`: form "Buat jadwal" (paket, waktu, kesempatan, perangkat, wajib PIN). `/staf/ujian/:id`: panel PIN sesi (terbitkan, ganti, perpanjang) |
| Batasan (jujur) | Semua info perangkat berasal dari browser dan **dapat dipalsukan** (DevTools, ekstensi, emulator). Kebijakan ini mengarahkan peserta jujur dan memberi instruksi jelas; **bukan** pengaman anti-curang. PIN mencegah mulai dari luar ruang/sesi selama PIN tidak dibagikan. Gunakan bersama pengawasan langsung. Tidak ada deteksi DevTools, paksaan layar penuh, atau kamera |

### Psikotes Kraepelin/Pauli digital (Paket 6 BRD, Bab 5.2, UAT-38/39)

| Aspek | Isi |
|---|---|
| Soal | Jenis soal `kraepelin` di bank soal: instruksi + konfigurasi `columns` (5-60), `rows` (10-60), `secondsPerColumn` (10-60) di `question_versions.config`, immutable seperti versi soal lain. Dibuat lewat `POST /exam-banks/{id}/kraepelin` |
| Paket | Paket yang memuat soal Kraepelin hanya boleh berisi soal itu (subtes terpisah, urutan kolom tetap walau `shuffleItems`). Durasi paket minimal kolom x detik + 3 menit instruksi dan latihan (422 bila kurang) |
| Deret angka | Dibangkitkan deterministik dari `seed` privat attempt (HMAC-SHA256, angka 1-9 rata lewat rejection sampling, `KraepelinAlgo = 1`). Tiap peserta, kolom, dan soal mendapat deret berbeda dengan sebaran sama; deret tidak disimpan, server membangkitkan ulang untuk menilai. Kunci jawaban tidak pernah dikirim |
| Protokol | Satu butir attempt per kolom; jawaban `{"digits": "..."}` (0-9, maksimal jumlah baris) lewat autosave berevisi yang sama (receipt, konflik, offline, submit sekali, expiry) |
| Timer kolom | Berjalan di perangkat agar tes tetap jalan saat koneksi putus; waktu mulai kolom pertama disimpan di draft lokal; tanpa draft (perangkat lain) peserta lanjut dari kolom sesudah kolom terakhir yang terisi. Kolom berpindah otomatis; kolom yang lewat tidak dapat dibuka lagi di UI |
| Pemeriksaan server | Dari waktu server jawaban tiap kolom diterima: `speed_implausible` (lebih dari 4 jawaban per detik), `column_revisited` (kolom diterima lebih dari 5 detik setelah kolom berikutnya), `duration_exceeded` (rentang simpan melebihi waktu kolom + toleransi). Tanda untuk ditinjau manusia, bukan vonis |
| Metrik | Per kolom: dijawab, benar, salah. Kecepatan = rata-rata dijawab per kolom; Ketelitian = salah dan persen benar; Keajegan = tertinggi - terendah; Ketahanan = kemiringan regresi linear dijawab per kolom (+ intercept untuk garis tren). Disimpan di `exam_results.metrics`; `earned` = benar, `max_points` = kolom x baris. Tanpa norma |
| Keputusan | Tidak ada lulus otomatis: `score` dan `passed` NULL, `review_required = true`. Rilis nilai tetap memberi tahu kandidat, tetapi worker **tidak** menjalankan workflow (termasuk edge default "di bawah ambang -> ditolak"); tahap lamaran dipindahkan manual oleh staf |
| Layar | Peserta: instruksi, kolom latihan 30 detik (tidak dikirim), kolom berwaktu dengan papan angka besar (ponsel) dan keyboard (PC). Staf: formulir soal Kraepelin dan "Paket baru..." di `/staf/bank-soal`; monitor menandai "Perlu ditinjau"; `/staf/kraepelin/:id` menampilkan empat metrik, kurva kerja (SVG) + garis tren, tabel per kolom, dan tanda, tanpa identitas peserta |
| Akses | Hasil: `exams.manage` atau `exams.grade`, organisasi sama (pola penilaian esai); soal: `exams.manage` |
| Tes | Unit `TestKraepelin*` (12: deret deterministik/berbeda/rata, kunci, validasi, metrik, regresi, tanda, aturan paket, fakta rilis); integrasi `TestKraepelinBankAndPackageRules`, `TestKraepelinAttemptScoringAndReview`, `TestKraepelinReleaseDoesNotMoveApplication`, `TestKraepelinExpiryComputesMetrics`; Vitest `kraepelin.test.ts`, `kraepelinChart.test.ts`; E2E `kraepelin.spec.ts` (ponsel 390 px) |
| Di luar paket | Ketelitian & Kecepatan, CFIT, SJT, generator soal per batch, norma psikolog, interpretasi AI |

## Dashboard dan pelaporan

| Aspek | Isi |
|---|---|
| Layar | `/staf/laporan` (kohort tanggal di zona organisasi, funnel per tahap, waktu per tahap, definisi penyebut, ekspor) |
| API | `GET /reports/recruitment?from&to&job`, `POST|GET /reports/exports`, `POST /reports/exports/{id}/link`, `GET /reports/download` |
| Akses | Scope `reports.read`; ekspor funnel `reports.export`; ekspor data pribadi `pii.export` + limiter global (503 bila Redis tidak ada dan mode ketat). Scope diperiksa saat request, generate (hak akses terbaru pemohon), dan download |
| Validasi | Rentang <= 2 tahun; sel CSV dinetralkan dari formula injection; tautan 60 detik terikat pengguna; berkas dihapus setelah 24 jam |
| Tes | `TestReportsMatchFixtureAndExport` (fixture: kandidat dua lamaran + satu withdrawal), `TestSafeCell`; E2E unduh ekspor |

### MPP Fulfillment per PTK (Paket 5 BRD, Bab 6 laporan no. 1)

| Aspek | Isi |
|---|---|
| Layar | Bagian "MPP Fulfillment per PTK" di `/staf/laporan`: filter track dan unit (di URL), ringkasan per track, tabel per PTK, "Cara menghitung MPP", tombol ekspor |
| API | `GET /reports/mpp?from&to&track&unit`; ekspor `POST /reports/exports {kind: "mpp", from, to, track, unit}` |
| Data | `requisitions` (status `approved`, `decided_at`), `job_openings.quota`, `job_applications.status`, waktu hire dari `transition_history` (`to_status = 'hired'`). Tidak ada tabel baru; migrasi `0021` hanya menambah `mpp` ke CHECK `exports.kind` |
| Definisi | PTK masuk bila disetujui dengan tanggal persetujuan (zona organisasi) dalam rentang, inklusif. Lamaran vs kandidat unik dipisah. Aktif dan diterima = status lamaran saat ini. Gap = maks(headcount − diterima, 0). Terpenuhi = min(diterima, headcount)/headcount, 2 desimal, setengah ke atas (aritmetika bilangan bulat). Time-to-fill = hari kalender (zona organisasi) dari persetujuan ke hire ke-headcount; kosong bila belum penuh. Ringkasan track menjumlahkan gap per PTK (kelebihan satu PTK tidak menutup kekurangan PTK lain) dan tidak menjumlahkan kandidat unik |
| Akses | `reports.read` per scope (unit PTK, atau lowongan PTK dalam scope lowongan); ekspor `reports.export`, scope dibaca ulang di worker |
| Validasi | Rentang ≤ 2 tahun, track allowlist, kode unit organisasi (422); CSV `;` + BOM, desimal koma, `SafeCell` |
| Tes | Unit `TestFillStats`, `TestDaysBetweenOrgZone`; `TestMPPReportCountsAndFilters`, `TestMPPReportFillTimeTotalsAndExport`, `TestMPPReportScopeAndTimezone`; E2E `mpp.spec.ts` |
| Catatan kontrak | `GET /reports/mpp` dan `POST /reports/exports` kini ada di `openapi.yaml`; `GET /reports/recruitment`, `GET /reports/exports`, `/link`, `/download` masih belum (celah lama) |

## Akses, komunikasi, pengaturan

| Aspek | Isi |
|---|---|
| Layar | `/staf/pengguna` (pengguna, peran berscope, matriks), `/staf/pengaturan` (organisasi, brand, kebijakan berversi), `/staf/komunikasi` (riwayat email, dead-letter, replay), `/staf/audit` |
| API | `/admin/users`, `/admin/users/{id}/assignments|status`, `/admin/assignments/{id}/revoke`, `/admin/roles`, `/admin/audit`, `/admin/settings[/{key}[/history]]`, `/admin/organization`, `/admin/units|locations/{id}/active`, `/admin/deliveries`, `/admin/outbox/{id}/replay` |
| Aturan | Cegah penghapusan/penonaktifan Super Admin aktif terakhir (lock baris); staf baru tanpa sandi default (undangan atur sandi); pencabutan berlaku request berikutnya; pengaturan dengan `expectedVersion`, waktu efektif, alasan, riwayat; nilai yang berlaku = versi terbaru yang `effective_at`-nya sudah tiba (jam database; tanpa `effectiveAt` berlaku sekarang), dipakai cooldown histori dan retensi privasi; master data dinonaktifkan tanpa menghapus histori |
| Komunikasi | Template berversi di kode dengan placeholder allowlist (teks polos), inbox kandidat, `email_deliveries` dengan status `pending/sent/failed/ambiguous`, dedup per event; email tidak pernah dikirim di dalam transaksi |
| Tes | `TestAdminAccessSettingsAudit`; E2E admin |
