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
| Kirim lewat email/WhatsApp (2-10d) | Saat *Terbitkan*, pilihan `notify` mengantre satu event `announcement.published` per kandidat dengan lamaran **berjalan** pada sasaran (lowongan itu / lowongan bertrack itu / semua lowongan), akun aktif, tidak dibekukan atau dianonimkan. Event tersedia mulai `visible_from`; worker memeriksa ulang status (ditarik/kedaluwarsa = tidak dikirim). Email + inbox portal + WhatsApp bagi yang setuju; template `announcement` (placeholder `{{isi}}`). `announcements.notified_at/notified_count` (0039), hanya sekali per pengumuman |
| Tes | `TestAnnouncementValidationAndAccess`, `TestAnnouncementVisibility`, `TestAnnouncementEmailBroadcast`; E2E `announcement.spec.ts`, `talent-pool.spec.ts` |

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

### Talent pool untuk staf (pekerjaan 2-10 bagian d, BRD 7.5, UAT-23)

| Aspek | Isi |
|---|---|
| Layar | `/staf/talent-pool`: cari (nama/kota, pernah melamar track, pendidikan minimal), daftar maks 100 terbaru bergabung, *Undang melamar* ke lowongan tayang |
| Anggota | Kandidat dengan persetujuan terakhir opt-in, akun aktif, tidak dibekukan, tidak dianonimkan. Mencabut persetujuan = langsung hilang dari daftar, dan undangan yang masih antre tidak terkirim |
| Data tampil | Nama, kota, jenjang tertinggi, waktu bergabung, jumlah lamaran, lamaran terakhir (judul, status, tanggal), lowongan yang sudah diundang. Tanpa NIK, email, telepon, alamat, isi CV |
| Data | `talent_pool_invitations` (0039, append-only, `UNIQUE(job_id, user_id)`); event `talentpool.invited` -> template `talent_pool_invite` (email + inbox + WhatsApp bila setuju) |
| Akses | `talentpool.use` (HR Admin, Recruiter, Super Admin). Daftar: scope apa pun (persetujuan kandidat berlaku untuk tim rekrutmen organisasi). Undangan: lowongan dalam scope izin itu (di luar scope 422 `jobId`), lowongan tayang dan belum ditutup (409 `job_not_open`), belum melamar (409 `already_applied`), belum diundang (409 `already_invited`), anggota pool (404) |
| Audit | `talentpool.search` (filter dan jumlah hasil, tanpa nama), `talentpool.invite` (kandidat, lowongan) |
| API | `GET /staff/talent-pool?q=&track=&minEducation=`, `POST /staff/talent-pool/{userId}/invitations` |
| Tes | `TestTalentPoolStaffSearchAndInvite`; E2E `talent-pool.spec.ts` |

## ATS (requisition, lowongan, lamaran, interview, keputusan)

| Aspek | Isi |
|---|---|
| Layar | `/staf/permintaan` (track, alasan, line, target tanggal masuk), `/staf/lowongan` (track, kuota, pendidikan minimum dan IPK minimum, pilih permintaan yang disetujui, ubah kuota), `/staf/lamaran` (tabel / kartu di ponsel, filter track), `/staf/lamaran/:id` (snapshot, histori, kategori histori Hijau/Kuning, interview, scorecard, dokumen, tindakan) |
| Aktor | HR Admin, Recruiter, Hiring Manager |
| API | `GET|POST /requisitions` (filter `unitCode`), `POST /requisitions/{id}/{submit|cancel|approve|reject}`, `GET|POST /staff/jobs` (track, quota, requisitionId, minEducation, minGpa), `PATCH /staff/jobs/{id}` (hanya kuota, `expectedVersion`), `POST /staff/jobs/{id}/{publish|close}`, `GET /applications?track=`, `GET /applications/{id}` (memuat `historyCategory`), `POST /applications/{id}/transitions|approvals|reveal-identity|interviews|decision-notice`, `POST /interviews/{id}/reschedule|cancel|evaluations`, `GET /staff/interviews` |
| Data | `requisitions` (track, line, target_join_date, reason_category; `UNIQUE (org_id, id, track)`), `job_openings` (track, quota; FK komposit ke requisition agar track sama), `workflows.track` (NULL = workflow umum; migrasi 0017), `job_openings.min_education`/`min_gpa` (migrasi 0018), pengaturan `history.cooldown_months.<TRACK>`, `job_openings.requisition_id`, `job_applications` (version), `transition_history`, `approvals`, `interviews`, `interview_panelists` (exclusion constraint), `interview_changes`, `evaluations` |
| Akses | Scope unit/lowongan per permission; di luar scope = 404; HM hanya lowongan yang ditugaskan + requisition miliknya |
| Validasi | Transisi: `expectedVersion`, edge harus ada di versi workflow lamaran, guard rule; tolak wajib alasan; interview: zona IANA, 15-480 menit, 1-10 interviewer aktif; track dari master `tracks` (data baru hanya track aktif; filter menerima track nonaktif; migrasi 0040); total kuota lowongan draft/published per requisition tidak melebihi headcount (422 di aplikasi); lowongan closed tidak bisa diubah kuotanya; target tanggal masuk tidak boleh lewat saat diajukan (tanggal hari ini di zona organisasi); workflow lowongan sesuai track: workflow ber-track hanya untuk track yang sama, lowongan MT_S1_D4 wajib workflow track MT, workflow umum hanya untuk OPERATOR/STAFF (422 `workflowKey`, diperiksa setelah track diwarisi); terbit hanya bila terhubung ke permintaan tenaga kerja yang disetujui di unit yang sama dan workflow sesuai track (409 `requisition_required` / `workflow_track_mismatch`); lowongan terbit lama tanpa permintaan tetap dapat ditutup; pendidikan minimum `SMA_SMK` < `D3` < `S1_D4` < `S2` (D4 setara S1, `Lainnya` tidak memenuhi), IPK minimum 0-4 hanya bersama jenjang, lowongan MT_S1_D4 wajib minimal S1_D4 (422 `minEducation`, juga untuk track warisan), syarat tidak dapat diubah setelah lowongan dibuat; kategori histori: KUNING bila ada lamaran ditolak di track yang sama dalam masa cooldown (bawaan 6 bulan, per track, nilai berlaku sesuai `effective_at`), dihitung dari semua lamaran kandidat, detail lamaran di luar scope hanya track dan tanggal, tidak mengubah status lamaran |
| Bersamaan | Kuota dihitung setelah requisition di-lock `FOR UPDATE`, sehingga dua pembuatan lowongan paralel hanya satu yang berhasil; lamaran di-lock `FOR UPDATE`; versi basi 409; interviewer bentrok ditolak DB (termasuk serentak); lamaran tidak aktif membatalkan interview terjadwal; pemberitahuan keputusan sekali |
| Tes | `TestInterviewsScorecardDecision`, `TestRequisitionApprovalAndJob`, `TestApprovalGuardsOnRealDB`; E2E `keputusan rekrutmen`; `TestTrackRequisitionCreateRead`, `TestJobInheritsRequisitionTrack`, `TestJobQuotaWithinHeadcount`, `TestJobQuotaRace`, `TestTrackScopeNotFound`, `TestTrackQuotaAudit`, `TestJobWorkflowMatchesTrack`, `TestPublishRequiresApprovedRequisition`, `TestMTJobRequiresMinEducation`, `TestHistoryCategory`, `TestHistoryCategoryOutsideScope`, unit `TestCategorize`; E2E `education.spec.ts` (badge Kuning), `track.spec.ts` (permintaan MT, disetujui, lowongan, batas kuota, terbit dengan dan tanpa permintaan) |

### Persetujuan: SLA, eskalasi, delegasi (pekerjaan 2-3, BRD 4.4, K-03, UAT-05/06)

| Aspek | Isi |
|---|---|
| Layar | `/staf/persetujuan` (antrean: lamaran di tahap persetujuan dan PTK diajukan yang dapat saya putuskan, termasuk atas nama pemberi delegasi; tab *Tereskalasi* untuk pemegang `approvals.escalation`; status SLA berteks; PTK diputus langsung dari antrean), `/staf/delegasi` (buat, lihat, cabut delegasi), pilihan *Memutus sebagai* di dialog persetujuan detail lamaran, isian *SLA keputusan (jam)* pada tahap persetujuan di editor workflow |
| Aktor | Penyetuju (Hiring Manager untuk lamaran, HR Admin untuk PTK), penerima delegasi (staf mana pun), penerima eskalasi (HR Admin), pengelola delegasi (HR Admin unit, Super Admin) |
| API | `GET /approvals/queue`, `GET|POST /approvals/delegations` (`?all=true` untuk pengelola organisasi), `POST /approvals/delegations/{id}/revoke`, `GET /approvals/delegate-candidates`; `onBehalfOf` opsional di `POST /applications/{id}/approvals` dan `POST /requisitions/{id}/approve|reject`; `approvalCapacities` di `GET /applications/{id}` |
| Data | `approval_delegations` (pemberi, penerima, lingkup `all`/`application`/`requisition`, unit opsional, periode maks 90 hari, alasan, pencabutan), `approval_sla_breaches` (append-only, unik per subjek + entri tahap), `approvals.on_behalf_of_user_id`, `requisitions.submitted_at`, `requisitions.decided_on_behalf_of`; pengaturan `approval.sla_hours.default` dan `approval.sla_hours.requisition` (bawaan 48 jam); `approval.slaHours` per tahap di definisi workflow (ikut versi yang dipin lamaran) |
| Delegasi | Selama aktif (jam database), grant milik pemberi untuk `approvals.decide` + `applications.read` dan/atau `requisitions.approve` + `requisitions.read` ikut dimuat untuk penerima di setiap request, ditandai "atas nama". Tanpa delegasi berantai (hanya penugasan milik pemberi sendiri), pemberi harus aktif, delegasi ber-unit mempersempit grant organisasi ke unit itu. Peran delegasi tidak tampil sebagai peran penerima dan tidak memicu kewajiban MFA peran. Pencabutan atau berakhirnya periode berlaku pada request berikutnya |
| Keputusan atas nama | Kapasitas = diri sendiri (bila peran sendiri cocok) atau tiap pemberi delegasi yang perannya cocok; lebih dari satu delegasi tanpa pilihan = 422 `onBehalfOf`. Kuorum dihitung per orang yang diwakili (indeks unik `approvals_principal_unique_idx`); larangan setuju sendiri berlaku juga untuk orang yang diwakili; pemohon PTK tidak pernah dapat diwakili. Audit `application.approval`/`requisition.approve` memuat `onBehalfOf` |
| SLA | Mulai saat lamaran masuk tahap persetujuan (baris `transition_history` terakhir ke tahap itu) atau PTK diajukan (`submitted_at`). Worker memeriksa tiap menit; yang lewat SLA dicatat sekali per entri tahap (`approval.sla_breached`, aktor sistem), lalu email *pengingat* ke penyetuju yang belum memutus beserta penerima delegasinya dan email *eskalasi* ke pemegang `approvals.escalation` di scope unit/lowongan. Tidak pernah memindahkan lamaran atau mengubah status PTK. Email tanpa nama/NIK kandidat. PTK yang diajukan sebelum migrasi 0030 tanpa SLA |
| Bersamaan | Sweep mengunci lamaran/PTK dengan lock yang sama dengan engine lalu memeriksa ulang entri tahap; tabel breach unik membuat sweep aman diulang dan paralel |
| Tes | Unit `TestValidateDelegation`, `TestApprovalCapacitiesAndPick`, `TestDelegationStatus`; integrasi `TestDelegationOnBehalfApproval`, `TestDelegationGuards`, `TestApplicationSLASweep`, `TestRequisitionDelegationAndSLA`; E2E `approval.spec.ts` |

### Migrasi HRIS (pekerjaan 2-7, BRD 7.7, K-10, UAT-14, Lampiran D Onboarding/HRIS)

| Aspek | Isi |
|---|---|
| Layar | `/staf/hris`: daftar *Siap dimigrasi* (lamaran hired tanpa item aktif, NIK tersamar, daftar kekurangan data per kandidat, penanda mantan karyawan) dengan pilih + *Buat batch*; daftar *Batch migrasi* (status, jumlah berhasil/gagal/antre/batal, penanda "Perlu keputusan Anda"). `/staf/hris/:id`: detail batch, *Setujui*/*Tolak*, *Unduh berkas CSV untuk HRIS*, *Impor hasil dari HRIS* (pratinjau lalu terapkan), per kandidat *Catat hasil* dan *Batalkan migrasi*. `/staf/pengaturan-hris`: editor mapping kolom (urutan, nama kolom, wajib, tambah/hapus, alasan) dan token integrasi (buat, tampil sekali, cabut). Detail lamaran: bagian *Migrasi HRIS* (status, batch, employee ID) |
| Mapping | Disimpan di `system_settings` kunci `hris.mapping` (berversi, `system_setting_history`, audit `hris.mapping_update`), divalidasi endpoint sendiri, tidak tampil di halaman Pengaturan umum. Katalog 38 field tetap (identitas, pendidikan, jabatan/unit/lokasi/PTK, kontrak dari offer, rekening/BPJS/NPWP, ukuran, kontak darurat, nomor karyawan lama). Bawaan = semua field, nama kolom = kunci field; wajib bawaan: ref, nik, full_name, birth_date, unit_code, contract_type, join_date, bank_name, bank_account_holder, bank_account_number. Field `ref` wajib ada dan selalu wajib. Nama kolom 1-64 karakter (huruf, angka, spasi, titik, garis bawah, strip), unik tanpa membedakan huruf besar/kecil. Batch menyimpan salinan mapping saat dibuat |
| Batch | Dibuat dari 1-200 lamaran oleh `hris.manage`. Semua diperiksa dalam satu transaksi (lamaran dikunci berurutan): status hired, tugas onboarding wajib selesai, field wajib mapping terisi, belum di batch aktif, kandidat yang sama (NIK) belum dimigrasi lewat lamaran lain, tidak ganda di permintaan. Satu saja bermasalah = 422 `hris_validation_failed` dengan daftar per kandidat dan tidak ada yang dibuat. Nomor `HRIS/<tahun>/<urut>`. Status `pending_approval` -> `approved` (disetujui orang lain, `hris.approve`) atau `rejected` (catatan wajib, item antre dibatalkan) -> `closed` otomatis saat tidak ada item antre |
| Item | Satu lamaran dalam satu batch; `id` item = **referensi migrasi** sekaligus kunci idempotensi bagi HRIS. Status `queued` -> `migrated` (wajib employee ID) / `failed` (wajib pesan) -> `cancelled` (pembatalan beralasan oleh `hris.approve`, hanya dari `migrated`). Satu item aktif (`queued`/`migrated`) per lamaran dan employee ID unik di antara item `migrated` (indeks unik). Hasil sama = `unchanged`; hasil berhasil tidak dapat diganti (409 `already_migrated`); gagal boleh menjadi berhasil (HRIS mencoba ulang dengan ref yang sama). Lamaran dengan item gagal/batal kembali ke daftar siap |
| Berkas CSV | Dibuat saat diunduh dan tidak disimpan; berisi item antre dari batch yang sudah disetujui; BOM UTF-8, akhiran CRLF, kolom sesuai salinan mapping, sel teks bebas dinetralkan dari formula spreadsheet. Memuat NIK, rekening, BPJS, NPWP lengkap: audit `hris.csv_download`, `Cache-Control: private, no-store`, 30 unduhan/menit per pengguna, 503 bila `STRICT_SENSITIVE_LIMITS=true` dan limiter global (Redis) tidak tersedia |
| Hasil | Tiga jalur, aturan sama (`applyHRISResult`): impor CSV hasil (kolom `ref`, `status` berhasil/gagal, `employee_id`, `pesan`; koma atau titik koma; maks 2000 baris; pratinjau menjalankan aturan yang sama di savepoint tanpa menyimpan; baris bermasalah dilewati), API (`POST /integrations/hris/items/{ref}/result`), dan isian manual per item. Setiap hasil diaudit `hris.result` (sumber csv/api/manual) |
| API tarik | `GET /integrations/hris/items` (item antre dari batch disetujui, maks 500, `record` berisi kolom mapping dengan nilai mentah) dan `POST /integrations/hris/items/{ref}/result`. Token Bearer `atsh_...` milik klien integrasi (`credentials.manage`), hanya hash SHA-256 disimpan, tampil sekali, dicabut berlaku seketika. Tanpa sesi dan tanpa CSRF; 120 permintaan/menit per klien; audit `hris.pull` (aktor `system`, id klien); 503 tanpa limiter global bila strict. Item tetap tampil di tarikan berikutnya sampai hasilnya dilaporkan |
| Akses | `hris.manage` (HR Admin): daftar siap, buat batch, unduh, catat/impor hasil. `hris.approve` (Super Admin, atau peran kustom HR Manager): setujui/tolak batch, batalkan migrasi tercatat. Mapping: `settings.manage`. Token: `credentials.manage`. Batch hanya terlihat bila seluruh unit isinya dalam scope; di luar scope 404 |
| Privasi | Anonimisasi membatalkan item antre milik kandidat dan menghapus pesan galat; employee ID item yang sudah pindah tetap sebagai tautan ke HRIS. Ekspor DSAR memuat bagian `migrasi_hris` (batch, status, employee ID, tanggal) |
| API staf | `GET /hris/ready`, `GET /hris/batches`, `POST /hris/batches`, `GET /hris/batches/{id}`, `POST /hris/batches/{id}/decision`, `GET /hris/batches/{id}/csv`, `POST /hris/batches/{id}/results/import`, `POST /hris/items/{id}/result`, `POST /hris/items/{id}/cancel`, `GET /hris/mapping`, `PUT /hris/mapping`, `GET /hris/clients`, `POST /hris/clients`, `POST /hris/clients/{id}/revoke`; `hris` di `GET /applications/{id}` |
| Di luar cakupan | Konektor dorong ke HRIS tertentu, format Excel, penempatan/rotasi MT, sinkronisasi balik data karyawan dari HRIS |
| Tes | Unit `TestValidateHRISMapping`, `TestHRISProblems`, `TestHRISCSV`, `TestNormalizeAndParseHRISResults`; integrasi `TestHRISMigrationFlow`, `TestHRISFailedThenRetryAndManual`; E2E `hris.spec.ts` |

### Offering/PKWT dan onboarding (pekerjaan 2-6, BRD 2.4, Bab 3 tahap 5-6, 3.5, 7.8/K-07, 8.5, UAT-07)

| Aspek | Isi |
|---|---|
| Layar | Detail lamaran staf: bagian *Offering* (status, *Buat offer*, *Lihat offer* dengan dokumen Offering Letter + PKWT/PKWTT yang dapat dicetak, *Setujui dan terbitkan* / *Tolak*, *Tarik offer*, *Catat kontrak bertanda tangan*, *Buka NIK lengkap* beralasan, *Lihat data onboarding* dengan checklist). `/staf/template-kontrak`: template Offering Letter/PKWT/PKWTT per track (draf, pratinjau dengan data contoh, terbit, riwayat versi) + master tugas onboarding. Antrean `/staf/persetujuan` memuat offer (jenis *Offering*). Kandidat: *Penawaran kerja* di halaman lamaran (baca dan cetak dokumen, centang konfirmasi, *Terima penawaran* / *Tolak*), lalu *Data karyawan* + daftar tugas onboarding. Editor workflow: tipe tahap *Offering (gerbang kontrak dan onboarding)* |
| Template | `contract_template_drafts` (dapat diubah, `expectedVersion`) dan `contract_templates` (versi immutable). Jenis `offering_letter`, `pkwt`, `pkwtt`; track kosong = semua track, track spesifik mengalahkan umum. Placeholder `{{nama}}` dari katalog tetap; placeholder tak dikenal, placeholder wajib yang hilang, serta `{{lama_kontrak}}`/`{{tanggal_berakhir}}` di PKWTT ditolak saat simpan. Penerbit harus orang lain daripada penyunting draf terakhir (409 `same_author`, CHECK di DB). Seed: Offering Letter umum + MT, PKWT, PKWTT contoh |
| Offer | Satu offer berjalan per lamaran (indeks unik parsial). Nomor `OL/<tahun>/<urut>` per organisasi. Isi: PKWT (1-60 bulan, tanggal berakhir dihitung) atau PKWTT, tanggal mulai, batas jawaban (tidak setelah tanggal mulai), ketentuan yang disetujui (teks bebas 5-2000 karakter, mis. gaji/grade). Dokumen dirender dan **dibekukan** saat dibuat; `{{nik}}` tidak ikut tersimpan dan diisi saat dibuka (staf tersamar, kandidat lengkap, staf ber-`identity.reveal` lengkap dengan alasan + audit). Data profil yang kurang (mis. alamat) = 409 `profile_incomplete` dengan daftar field. Bawaan form dari PTK lowongan (PKWT + lama kontrak) |
| Status | `pending_approval` -> `issued` (disetujui orang lain, `offers.approve`) atau `rejected` (catatan wajib); `issued` -> `accepted` (konfirmasi elektronik kandidat) / `declined` (alasan opsional) / kedaluwarsa (lewat batas jawaban, kandidat tidak dapat menjawab); `accepted` -> `signed` (HR mencatat tanggal tanda tangan + nomor arsip); `withdrawn` dari `pending_approval`/`issued`/`accepted` (alasan 5-500 karakter; offer yang sudah `signed` tidak dapat ditarik). Ubah offer = tarik lalu buat baru. Email `offer_issued` / `offer_withdrawn` (yang terakhir hanya bila offer sudah terbit) tanpa gaji dan tanpa NIK |
| Konfirmasi kandidat | Centang "konfirmasi elektronik, bukan tanda tangan elektronik tersertifikasi" lalu *Terima*; idempoten (`Idempotency-Key`), audit `offer.respond` dengan metode `konfirmasi_elektronik`. Kandidat menolak tidak menolak lamaran otomatis (HR memutus) |
| Onboarding | Saat kandidat menerima, tugas master yang aktif untuk track lowongan (+ umum) disalin ke `onboarding_tasks` (perubahan master tidak mengubah onboarding berjalan). Data karyawan: bank, pemilik rekening, nomor rekening (wajib saat pertama), BPJS TK (11 digit), BPJS Kesehatan (13), NPWP (15/16), ukuran seragam, ukuran sepatu, kontak darurat. Nomor rekening/BPJS/NPWP dienkripsi (AES-256-GCM, kunci NIK, AAD `onboarding`), tampil `****1234`; nilai kosong saat ubah = nilai lama dipertahankan |
| Gerbang | Tipe tahap workflow `offering`: transisi manual keluar dari tahap itu (kecuali ke terminal penolakan) butuh offer `signed`, data karyawan tersimpan, dan semua tugas wajib selesai; selain itu 409 `offer_required`. Template track seed memakai tipe ini (`offering_pkwt`, `offering`); workflow terbit tidak berubah sampai HR mengganti tipe tahap dan menerbitkan versi baru |
| Akses | `offers.manage` (buat, tarik, catat tanda tangan), `offers.templates` (draf + master tugas), `onboarding.manage` (data tersamar, checklist): HR Admin. `offers.approve`, `offers.templates_publish`, `onboarding.reveal` (nomor lengkap untuk payroll, alasan >= 10 karakter, audit `onboarding.reveal`): Super Admin, atau peran kustom HR Manager/Legal/Payroll. Recruiter/HM hanya status ringkas (`OfferSummary`), tanpa ketentuan dan dokumen |
| Privasi | Anonimisasi mengganti ketentuan dan isi dokumen offer dengan `[dihapus]`, mengosongkan alasan menolak, menghapus `onboarding_profiles`, mengosongkan catatan tugas. Ekspor DSAR memuat offer yang pernah terbit + data onboarding tersamar |
| API | `GET /offer-templates`, `PUT /offer-templates/draft`, `POST /offer-templates/publish`, `POST /offer-templates/preview`, `GET|POST /applications/{id}/offers`, `POST /offers/{id}/decision|withdraw|signature|reveal`, `GET /applications/{id}/onboarding`, `POST /applications/{id}/onboarding/reveal`, `PUT /onboarding/tasks/{id}`, `GET|POST /onboarding/task-templates`, `PUT /onboarding/task-templates/{id}`; kandidat `POST /me/offers/{id}/respond`, `PUT /me/applications/{id}/onboarding`; `offer` di `GET /applications/{id}`, `offers` + `onboarding` di timeline kandidat |
| Di luar cakupan | Tanda tangan elektronik tersertifikasi (TTE), PDF bertanda tangan, unggah scan kontrak, pengingat SLA untuk offer di antrean (antrean hanya menampilkan umur/SLA), ekspor ke HRIS (2-7) |
| Tes | Unit `TestValidateContractTemplate`, `TestRenderContractKeepsNIKAndBlocksInjection`, `TestValidateOffer`, `TestValidateOnboarding`, `identity.TestSealValue*`; integrasi `TestOfferFlowOnboardingAndGate`, `TestOfferTemplatesDeclineExpiryWithdrawAndPrivacy`; E2E `offer.spec.ts` |

### MCU (pekerjaan 2-5, BRD Bab 3 tahap 4, 7, 8.5, M-4, UAT-22)

| Aspek | Isi |
|---|---|
| Layar | Detail lamaran staf: bagian *MCU* (status tanpa data kesehatan, *Buat rujukan MCU*, *Lihat rincian MCU* yang diaudit, *Catat hasil*, *Batalkan rujukan*). `/staf/klinik-mcu`: master klinik (tambah, ubah, nonaktifkan). Kandidat: *Surat rujukan MCU* di halaman lamaran, dapat dicetak (hanya surat yang tercetak). Editor workflow: tipe tahap *MCU (gerbang hasil)* |
| Klinik | `mcu_clinics`: nama unik per organisasi, alamat, kota, telepon, instruksi bawaan; dinonaktifkan, tidak dihapus. Seed: dua klinik fiktif |
| Rujukan | `mcu_referrals`: klinik (disalin saat dibuat agar surat tetap sama), jenis awal/ulang, jadwal + zona waktu, masa berlaku rujukan (tidak sebelum tanggal jadwal, maks 90 hari), instruksi (bawaan klinik atau khusus). Satu rujukan `scheduled` per lamaran; jadwal ulang = batalkan (alasan) lalu buat baru. Email `mcu_scheduled` / `mcu_cancelled` ke kandidat tanpa data kesehatan |
| Hasil | `fit`, `fit_restricted` (ringkasan pembatasan wajib, tanpa diagnosis), `unfit`; tanggal pemeriksaan (tidak di masa depan), berlaku sampai (opsional), nomor surat hasil klinik. Diagnosis dan berkas hasil laboratorium tidak disimpan (BRD 7). Audit `mcu.result_record` tanpa status kelayakan |
| Gerbang | Tipe tahap workflow `mcu`: transisi manual keluar dari tahap itu (kecuali ke terminal penolakan) butuh hasil `fit`/`fit_restricted` yang masih berlaku (tanggal database), selain itu 409 `mcu_required`. Hasil `unfit` tidak menolak otomatis; penolakan tetap manual dan beralasan (pengaman BRD Bab 4). Template track seed memakai tipe ini; workflow yang sudah terbit tidak berubah sampai HR mengganti tipe tahap dan menerbitkan versi baru |
| Akses | `mcu.manage` (klinik, rujukan, hasil) dan `mcu.read` (rincian hasil), keduanya HR Admin; Super Admin lewat katalog. Recruiter/HM hanya melihat ringkasan (`McuSummary`). `GET /applications/{id}/mcu` menulis audit `mcu.view` setiap akses, `Cache-Control: private, no-store`. Kandidat tidak pernah menerima hasil di portal (hasil ada di ekspor data subjek) |
| Privasi | Anonimisasi mengosongkan ringkasan pembatasan (`[dihapus]` untuk `fit_restricted`), nomor surat, dan instruksi; status dan jadwal tetap untuk statistik. Ekspor DSAR memuat rujukan + hasil |
| API | `GET|POST /mcu/clinics`, `PUT /mcu/clinics/{id}`, `GET|POST /applications/{id}/mcu`, `POST /mcu/{id}/result`, `POST /mcu/{id}/cancel`; `mcu` di `GET /applications/{id}` (ringkasan) dan di timeline kandidat (surat) |
| Di luar cakupan | R-H4 (temuan fisik ke histori) menunggu pengesahan HR/Legal/HSE (BRD 7.6); field `mcu.fit_status` tersedia di rule DSL sejak 2-8 |
| Tes | Unit `TestValidateReferral`, `TestValidateResult`; integrasi `TestMcuReferralResultAndGate`, `TestMcuAccessAuditCancelAndPrivacy`; E2E `mcu.spec.ts` |

### PTK lanjutan (pekerjaan 2-4, BRD 3.1, sisa Paket 1 B5/B6/B7)

| Aspek | Isi |
|---|---|
| Layar | `/staf/permintaan`: daftar PTK bernomor dengan status per level, form PTK (jenis hubungan kerja PKWTT/PKWT + lama kontrak, job description, kualifikasi), dialog *Rincian* (JD, kualifikasi, keputusan level berjalan, jejak persetujuan, amandemen *Ajukan tambahan kebutuhan*). `/staf/persetujuan` memuat PTK per level dan amandemen PTK. `/staf/lowongan`: dialog *JD dan kualifikasi* (ubah + riwayat perubahan); memilih PTK saat membuat lowongan mengisi deskripsi dan kualifikasi dari PTK |
| Nomor PTK | `PTK/<tahun>/<urut 4 digit>` per organisasi per tahun (zona waktu organisasi), diberikan trigger `requisition_assign_number` dengan baris penghitung `requisition_counters` yang dikunci, sehingga unik dan tanpa balapan; binary lama pun mendapat nomor. PTK lama diberi nomor saat migrasi menurut urutan dibuat |
| Hubungan kerja | `employment_type` tetap (`full_time` = PKWTT, `contract` = PKWT, `internship`, `part_time`); PKWT wajib `contract_months` 1-60; ketentuan PKWT lebih rinci (pasal, tanda tangan) di 2-6 |
| JD dan kualifikasi | Wajib untuk PTK baru (20-8000 dan 10-8000 karakter); PTK lama boleh kosong dan tetap dapat diajukan |
| Approval bertingkat | Level 1 HR (`requisitions.approve`), level 2 Manajemen (`requisitions.approve_mgmt`, bawaan Super Admin). Level 2 wajib bila headcount >= `requisition.mgmt_min_headcount` (bawaan 10; 0 = tidak dipakai). Jumlah level dibekukan saat diajukan. PTK tetap `submitted` sampai level terakhir; penolakan di level mana pun mengakhiri PTK. Pemohon tidak boleh memutus atau diwakili; pemutus level sebelumnya tidak boleh memutus level berikutnya (empat mata, 409 `same_approver`). Jejak per level di `requisition_approvals` (append-only). Delegasi lingkup `requisition` membawa kedua izin; SLA (`approval.sla_hours.requisition`) dihitung sejak masuk level berjalan (`level_entered_at`), pengingat ke pemegang izin level itu |
| Amandemen | Kuota lowongan tetap <= headcount (B5 diselesaikan, bukan dikecualikan): tambah headcount lewat `requisition_amendments` (hanya naik, alasan wajib, satu terbuka per PTK), approval bertingkat yang sama (level dihitung dari headcount baru), SLA + eskalasi, pengaju tidak boleh memutus; level terakhir menaikkan `requisitions.headcount` |
| Versi lowongan | `PUT /staff/jobs/{id}/content` mengubah deskripsi (JD) dan syarat (kualifikasi) lowongan draft/published. Lowongan tayang: alasan wajib, `job_content_versions` (append-only, `{field: {from, to}}`), email `job_content_changed` ke pelamar aktif (satu event outbox per lamaran). Perubahan kuota lowongan tayang juga berversi dan dikabarkan ke hiring manager PTK (`job_quota_changed`, B6); kandidat tidak diberi tahu |
| API | `GET /requisitions/{id}`, `POST /requisitions/{id}/amendments`, `POST /requisition-amendments/{id}/{approve,reject,cancel}`, `GET|PUT /staff/jobs/{id}/content`; antrean `kind = requisition_amendment` |
| Tes | Unit `TestApprovalLevels`; integrasi `TestRequisitionNumberAndFields` (termasuk 20 insert paralel), `TestRequisitionTwoLevelApproval`, `TestRequisitionLevelSLA`, `TestRequisitionAmendment`, `TestJobContentVersioning`; E2E `ptk.spec.ts` |

### Histori NIK lanjutan, Need Review, no-show, keberatan (pekerjaan 2-2, BRD 4.1-4.5, B.4, K-03, K-11, UAT-13/19/20)

| Aspek | Isi |
|---|---|
| Layar | Detail lamaran staf: bagian *Need Review* (kategori, alasan per rule, batas SLA, *Lanjutkan seleksi* / *Tolak lamaran* beralasan), *Ketidakhadiran* (*Catat tidak hadir*), *Kategori histori* (Hijau/Kuning/Merah). `/staf/eks-karyawan` (cari NIK/nama, tambah, ubah, arsipkan, impor CSV dengan pratinjau), `/staf/keberatan` (mulai tinjau, selesaikan dengan tanggapan, buka kembali bila layak). Antrean `/staf/persetujuan` memuat Need Review dan keberatan. Kandidat: *Dalam verifikasi administrasi* dan bagian *Keberatan atau koreksi* di halaman lamaran |
| Rule (B.4) | R-H1 ditolak di track sama dalam cooldown (Kuning); R-H2 eks-karyawan dengan rehire `perlu_verifikasi`/`tidak` (Kuning); R-H3 no-show **tanpa konfirmasi** di track sama dalam cooldown (Kuning); R-H5 disiplin eks-karyawan terverifikasi, relevan dengan track, masih berlaku (Merah). Kategori = yang paling ketat, semua alasan tampil. R-H4 (temuan fisik) tidak dikerjakan: butuh MCU (2-5) dan persetujuan HR/Legal/HSE (BRD 7.6) |
| Need Review | Dievaluasi di transaksi melamar (`recruitment.OpenHistoryReview`); Kuning/Merah membuka `history_reviews` dengan snapshot alasan. Selama `open` lamaran **ditahan**: transisi manual dan tolak 409 `history_review_pending` (engine), aksi pindah tahap disembunyikan; kandidat boleh menarik lamaran (kasus menjadi `withdrawn`). Keputusan: Kuning `history.review`, Merah `history.review_restricted` (atau delegasinya, lingkup `history_review`); tolak lewat jalur reject workflow dengan `rule_ref.source = history_review`. SLA Kuning 48 jam / Merah 72 jam (`history.review_sla_hours.*`), pengingat + eskalasi lewat mesin 2-3 |
| Data eks-karyawan | `former_employees`: NIK hanya blind index HMAC + 4 digit terakhir (tidak terenkripsi utuh), satu data aktif per NIK, disiplin terverifikasi wajib catatan + rujukan bukti, masa berlaku dan track terdampak opsional, arsip tanpa hapus. Impor CSV (koma/titik koma, maks 5000 baris) idempoten per NIK; baris galat dilewati; pratinjau tanpa menulis |
| No-show | `no_show_records` per interview/undangan ujian yang sudah lewat, alasan wajib (`tanpa_konfirmasi`, `sakit`, `bounce_email`, `jadwal_berubah`, `gangguan_sistem`, `darurat`, `lainnya`). Tidak pernah menolak lamaran (BRD 7.6); hanya `tanpa_konfirmasi` yang memicu R-H3 pada lamaran berikutnya |
| Keberatan | `candidate_objections`: kandidat atas lamaran ditolak atau yang pernah/sedang diverifikasi; satu berjalan per lamaran; dokumen pendukung dari dokumen kandidat yang lolos pindai. Staf `objections.handle`: mulai tinjau, selesaikan (dikabulkan/ditolak) dengan tanggapan yang terlihat kandidat + email `objection_resolved`. **Buka kembali** hanya bila dikabulkan, penolakan terakhir otomatis (event) atau lewat review histori, <= 30 hari, dan lowongan masih terbit: transisi `reopen` ke tahap tempat ditolak. Tenggat `objection.sla_days` (14 hari) memakai mesin SLA |
| UAT 500 NIK | `bin/historyseed -run <id> -n 500 -out hasil.csv` (non-produksi, DB berakhiran `_dev/_test/_e2e/_load/_uat`): 12 skenario x 3 track, ekspektasi vs aktual per kandidat; keluar dengan kode 1 bila ada yang tidak sesuai |
| Tes | Unit `TestEvaluateHistoryRules`, `TestValidateFormer`, `TestParseImport`; integrasi `TestHistoryUATSeed`, `TestNeedReviewHoldDecisionAndSLA`, `TestNoShowAndObjectionReopen`, `TestFormerEmployeeCRUDAndImport`; E2E `history.spec.ts` |

### Track sebagai master data (pekerjaan 2-9, BRD Bab 3)

| Aspek | Isi |
|---|---|
| Layar | `/staf/track` (Track rekrutmen, `settings.manage`): daftar track dengan jumlah pemakaian (PTK, lowongan, lowongan tayang, workflow khusus), tambah, ubah, nonaktifkan |
| Data | `tracks` (0040): kode tetap, nama, label program offer, keterangan, pendidikan minimal, wajib workflow khusus, urutan, aktif, versi. Bawaan `OPERATOR` (10), `STAFF` (20), `MT_S1_D4` (30, pendidikan minimal `S1_D4`, wajib workflow khusus) |
| API | `GET /tracks` (publik: kode, nama, keterangan, pendidikan minimal, wajib workflow, aktif; termasuk nonaktif untuk label data lama), `GET|POST /admin/tracks`, `PUT /admin/tracks/{code}` (`expectedVersion`, 409 `stale_version`; kode sama 409 `track_exists`) |
| Aturan dari atribut | Aturan MT lama kini atribut: lowongan track ber-`min_education` wajib syarat pendidikan setara atau lebih tinggi; track ber-`requires_track_workflow` wajib workflow khusus track itu. Atribut berlaku untuk lowongan yang dibuat sesudahnya. `requires_track_workflow` hanya dapat dinyalakan bila sudah ada workflow khusus track itu (workflow ber-track saat ini hanya dari seed) |
| Nonaktif | Tidak dapat dipilih untuk PTK, lowongan, pengumuman, template kontrak, tugas onboarding; draft lowongan tidak dapat terbit (409 `track_inactive`); lowongan tayang, lamaran, histori, laporan, dan filter tetap berjalan |
| Turunan otomatis | Pengaturan `history.cooldown_months.<KODE>` dan `ai.enabled.psikotes.<KODE>` tersedia untuk setiap track; pilihan field rule `job.track` di editor workflow; urutan total laporan MPP; label program offer `{{program}}` |
| Audit | `admin.track_create`, `admin.track_update` (nilai sebelum dan sesudah, jumlah lowongan tayang saat diubah) |
| Batas | Label track battery ujian (`assessment_batteries.track`, modul Developer 1) tetap tiga nilai; battery tanpa track tetap dapat dipakai untuk lowongan track tambahan |
| Tes | `TestTrackMasterDefaults`, `TestTrackMasterAdminCRUD`, `TestTrackMasterNewTrackUsable`, `TestTrackMasterMTRuleFromAttributes`; E2E `track-master.spec.ts` |

## Workflow

| Aspek | Isi |
|---|---|
| Layar | `/staf/workflow`, `/staf/workflow/:id` (editor formulir dapat dioperasikan keyboard, inspector syarat, validasi, simulasi, versi, rollback) |
| API | `GET /workflows`, `GET /workflows/{id}`, `PUT /workflows/{id}/draft`, `POST /workflows/{id}/validate|simulate|publish|rollback`, `GET /workflows/{id}/versions` |
| Data | `workflows` (draft + revision), `workflow_versions` (immutable), `workflow_stages`, `workflow_activations` |
| Akses | Baca `workflows.read`, ubah `workflows.manage`, terbit/rollback `workflows.publish` |
| Validasi | Satu start, terminal eksplisit (tepat satu `rejected`), tanpa siklus, target ada, semua terjangkau, cabang bersyarat wajib default, terminal tanpa edge keluar, approval wajib peran + kuorum, SLA approval 1 sampai 720 jam atau kosong; rule allowlist field/operator, kedalaman <= 4, node <= 32, evaluasi <= 100 per event; null = tidak memenuhi; field ujian hanya pada pemicu event dan `approval.outcome` hanya pada pemicu approval (`rule_field_trigger`) |
| Rule (pekerjaan 2-8, K-01) | Field selain ujian/persetujuan: `job.track`, `education.level` (urutan SMA_SMK < D3 < S1_D4 < S2 < S3), `education.gpa`, `education.major`, `education.meets_job_minimum`, `candidate.age`, `candidate.city`, `candidate.experience_months`, `history.category`, `history.former_employee`, `history.no_show_count`, `mcu.fit_status`. Tipe `ordinal` (operator urutan atas kode) dan `text` (eq/neq/in tanpa membedakan huruf besar/kecil dan spasi). Fakta kandidat dari snapshot profil saat melamar, lowongan dan histori dihitung saat perintah dijalankan, hasil MCU = hasil terbaik yang berlaku (sama dengan gerbang MCU); dimuat sesudah lamaran dikunci untuk transisi manual, persetujuan, dan event hasil ujian (`recruitment.RuleFacts`) |
| Penjelasan dan bukti | Syarat transisi manual yang gagal: 409 `guard_failed` dengan `details.unmet` (label, operator, nilai syarat, tanpa nilai kandidat), tampil di dialog pindah tahap. Simulasi menerima data kandidat contoh dan mengembalikan `unmet`. `transition_history.input_summary` menyimpan nilai field nonpribadi saja; field pribadi yang dipakai rule dicatat namanya di `personalFieldsEvaluated` |
| Bersamaan | Publish mengunci workflow (nomor versi unik); draft basi 409; lamaran berjalan tetap di versinya; event ber-execution ID unik |
| Tes | `definition_test.go`, `rules_test.go`, `recruitment/rulefacts_test.go`, `TestWorkflowPublishVersioningAndPin`, `TestWorkflowEventBranchesOnRealDB`, `TestRuleEngineCandidateFacts`; E2E `rules.spec.ts` |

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

### Tes Ketelitian & Kecepatan (pekerjaan 1-3a, BRD 5.2, UAT-38)

| Aspek | Isi |
|---|---|
| Soal | Jenis soal `ketelitian`: instruksi + `pairs` (20-200) dan `seconds` (60-1800) di `question_versions.config`. Dibuat lewat `POST /exam-banks/{id}/ketelitian`. Paket hanya berisi soal itu (aturan sama dengan Kraepelin, `checkGeneratedPackage`); durasi paket minimal waktu tes + 3 menit |
| Pasangan | Dibangkitkan dari seed attempt (`KetelitianAlgo = 1`): nomor panjang, kode barang (tanpa I/O/Q), atau nomor telepon berformat; sekitar separuh berbeda tepat satu karakter dengan pengganti yang mirip bentuknya (3/8, 1/7, B/8, ...). Berbeda per peserta, halaman, dan soal. Kunci SAMA/BEDA tidak dikirim; server membangkitkan ulang saat menilai |
| Protokol | Satu butir attempt per halaman 10 pasangan; jawaban `{"marks": "SB-S..."}` (S sama, B beda, - belum) lewat autosave yang sama |
| Timer | Total waktu tes di perangkat sejak "Mulai tes" (keputusan H1). Tanpa draft lokal tetapi sudah ada jawaban (perangkat lain), waktu dihitung sejak percobaan dimulai di server, sehingga pindah perangkat tidak menambah waktu |
| Skor | `score` = maks(benar - salah, 0) / pasangan x 100 (koreksi tebakan), dibandingkan ambang paket (`passed`). Metrik: dijawab, benar, salah, ketelitian (% benar dari dijawab), kecepatan (pasangan per menit), tabel per halaman |
| Tanda | `speed_implausible` (> 1,5 pasangan per detik), `duration_exceeded` (rentang simpan > waktu tes + 30 detik). Ada tanda -> `review_required = true`: rilis memberi tahu kandidat tetapi tidak menjalankan workflow. Tanpa tanda, rilis memindahkan lamaran sesuai workflow seperti ujian biasa |
| Layar | Peserta: instruksi, latihan 5 pasangan (diperiksa, tidak dikirim), halaman pasangan dengan tombol SAMA/BEDA (pilih lagi = batal), pintasan keyboard S/B, Sebelumnya/Berikutnya/Selesai, kirim otomatis saat waktu habis. Staf: formulir di bank soal; monitor menampilkan skor dan tautan "Hasil Ketelitian" |
| Hasil staf | `GET /exam-attempts/{id}/psikotes` (generik untuk tes terbangkit; `kind` menentukan bentuk `metrics`), halaman `/staf/hasil-tes/:id` tanpa identitas. `GET /exam-schedules/{id}/monitor` kini memuat `testKind` |
| Tes | Unit `TestKetelitian*`, `TestValidKetelitianMarks`, `TestBuildKetelitianScoreAndFlags`, `TestCheckGeneratedPackageKetelitian`, `TestValueEmptyMarks`; integrasi `TestKetelitianBankAndPackageRules`, `TestKetelitianAttemptScoringAndWorkflow`, `TestKetelitianFlagsRequireReview`; Vitest `ketelitian.test.ts`; E2E `ketelitian.spec.ts` (ponsel 390 px) |

### Sikap Kerja / SJT (pekerjaan 1-3b, BRD 5.2-5.4, UAT-38)

| Aspek | Isi |
|---|---|
| Soal | Jenis soal `sikap` lewat impor CSV (alias `sjt`, `likert`): `sikap;pernyataan;opsi|...;poin|...;bobot;rubrik;dimensi;pasangan`. Kolom kunci berisi poin per opsi (0-10, minimal satu > 0); dimensi wajib; kode pasangan opsional. Likert terbalik cukup ditulis poinnya terbalik. Konfigurasi di `question_versions.config` (`InsertQuestionVersion` kini menerima `config`, bawaan `{}`) |
| Paket | Boleh dicampur dengan soal lain. Opsi sikap tidak diacak walau `shuffleOptions` (urutan skala bermakna); urutan butir tetap boleh diacak |
| Skor | Butir = poin opsi terpilih / poin maksimal x bobot, masuk skor paket biasa dan dibandingkan ambang paket (`passed`). Satu pilihan saja (lebih dari satu 422) |
| Profil | `exam_results.metrics` (`kind: "sikap"`): skor per dimensi (rata-rata persen butir terjawab), indeks konsistensi = 100 - rata-rata selisih persen antarbutir berkode pasangan sama (hanya pasangan yang semua butirnya terjawab; null bila tidak ada) |
| Tanda | `inconsistent` (konsistensi < 60 dengan minimal 2 pasangan), `uniform_pattern` (>= 90% dari minimal 10 jawaban di posisi opsi yang sama). Ada tanda -> `review_required`: rilis tanpa workflow |
| Layar | Peserta: soal pilihan biasa dengan petunjuk "Tidak ada jawaban benar atau salah". Staf: template dan keterangan CSV di bank soal, kolom poin/dimensi/pasangan di daftar soal, monitor "Hasil Sikap Kerja", halaman hasil dengan skor paket, konsistensi, dan profil batang per dimensi. `GET /exam-attempts/{id}/psikotes` dan `testKind` monitor mengenali paket yang memuat butir sikap |
| Tes | Unit `TestValidateSikap`, `TestParseImportSikap`, `TestBuildSikapDimensionsAndConsistency`, `TestBuildSikapFlags`, `TestSikapOfMapsOpaqueOption`; integrasi `TestSikapImportScoringAndProfile`, `TestSikapUniformPatternRequiresReview`; E2E `sikap.spec.ts` |
| Logika | Tes Logika memakai soal pilihan tunggal/jamak yang sudah ada (impor CSV); tidak ada kode baru |

### Gambar soal / CFIT figural (pekerjaan 1-3c, BRD 5.2, UAT-38)

| Aspek | Isi |
|---|---|
| Unggah | `POST /exam-banks/{id}/images` (multipart, `exams.manage`): PNG/JPEG/WebP, maksimal 2 MB dan sisi 2000 px (dimensi diperiksa dari header sebelum dekode penuh). Server mendekode lalu menyimpan ulang sebagai PNG di `OBJECT_DIR/exam-images` dengan nama acak, sehingga metadata dan muatan tersembunyi terbuang. SVG/GIF ditolak. Diaudit `exam.image_upload` |
| Data | `exam_images` (0025): bank, nama, ukuran, sha256, object key; immutable (trigger `forbid_mutation`), tanpa hapus. Respons API tidak memuat object key atau sha256 |
| Rujukan | Token `[gambar:<id>]` di teks pertanyaan atau opsi (impor CSV dan versi soal baru). Pratinjau, impor, dan versi baru menolak token ke gambar di luar bank yang sama |
| Akses | Peserta: `GET /exam-attempts/{id}/images/{imageId}` hanya untuk percobaannya sendiri dan hanya gambar yang dirujuk butir percobaan itu (lainnya 404). Staf: `GET /exam-images/{id}` (`exams.manage`/`exams.grade`). `image/png`, `nosniff`, CSP `default-src 'none'`, cache privat 5 menit |
| Layar | Bank soal: bagian *Gambar soal* (unggah, pratinjau, token + tombol Salin), gambar tampil di daftar soal. Ruang ujian dan penilaian esai menampilkan gambar di pertanyaan/opsi (teks tetap teks biasa, tanpa HTML) dengan alt "Soal n, gambar k" / "Pilihan X, gambar k" |
| Soal | Soal CFIT berlisensi disediakan klien. Contoh orisinal 3 soal pola (titik, rotasi panah, ukuran persegi) di `docs/contoh-soal-gambar` |
| Tes | Unit `TestImageRefs`, `TestReencodePNG` (JPEG, polyglot terbuang, SVG/GIF/teks ditolak, 2001 px), `TestSafeImageName`; integrasi `TestExamImagesUploadReferencesAndAccess`; Vitest `imageTokens.test.ts`; E2E `gambar.spec.ts` |

### Assessment Battery dan generator soal (pekerjaan 1-4, BRD K-08, UAT-39/40)

| Aspek | Isi |
|---|---|
| Generator | Soal bank diberi kelompok lewat kolom CSV ke-9 (`config.group`). `POST /exam-packages/{key}/versions` menerima `drawRules` (`[{group, count}]`): tiap peserta mendapat sampel acak per kelompok dari seed attempt (deterministik, tidak bergantung urutan basis data) dengan komposisi sama. Validasi: kelompok unik, cukup soal, total <= 200, tanpa soal terbangkit. `exam_package_versions.draw_rules` (0026) |
| Battery | `assessment_batteries` (kunci, nama, track) + `battery_versions` immutable (`components` = `[{packageKey, weight, cutoff}]`, `pass_score`). `POST /batteries/{key}/versions` (`exams.manage`): subtes harus paket terbit, kunci battery tidak boleh sama dengan kunci paket. Pasang kunci battery pada tahap Ujian workflow (label editor "Kunci paket ujian atau battery") |
| Nilai subtes | Skor hasil rilis terbaru per paket untuk lamaran itu; hasil `review_required` (semua Kraepelin, hasil bertanda) memakai nilai tinjauan |
| Nilai tinjauan | `POST /exam-attempts/{id}/review-score` (`exams.manage`/`exams.grade`): kategori Kurang 40, Cukup 60, Baik 80, Baik Sekali 100 (`exam_results.manual_*`). Hanya untuk hasil wajib ditinjau (409 bila tidak). Audit `exam.review_score` dengan nilai lama. Layar: bagian *Nilai tinjauan* di `/staf/hasil-tes/:id` |
| Penilaian | Dievaluasi saat rilis nilai, nilai tinjauan, dan penilaian esai setelah rilis. Bila semua subtes lengkap: skor = jumlah(nilai x bobot) / jumlah bobot (2 desimal); lulus bila skor >= ambang DAN setiap subtes >= cut-off. `battery_results` immutable, satu per (lamaran, versi battery); event `exam.battery_completed` ditulis sekali dan worker menjalankan workflow dengan kunci battery (tanpa notifikasi tambahan; kandidat sudah diberi tahu per subtes). Perubahan nilai tinjauan setelahnya tidak mengubah hasil battery |
| Layar | `/staf/battery` (menu Battery, `exams.manage`): daftar battery dan subtesnya, formulir versi (battery baru: kunci, nama, track; subtes: paket, bobot, cut-off; ambang), tabel hasil (`GET /batteries/{key}/results`, disaring scope `applications.read`). Bank soal: kolom kelompok, label kelompok, bagian *Generator soal* saat menerbitkan paket |
| Tes | Unit `TestValidateDraw`, `TestDrawQuestionsPerParticipant`, `TestParseImportGroup`, `TestValidateComponents`, `TestScoreBattery`; integrasi `TestBatteryEndToEnd` (generator 2+1 dari 5, battery menunggu nilai tinjauan, 95 lulus, interview sekali, hasil immutable, scope HR TI), `TestDrawDiffersBetweenParticipants`; E2E `battery.spec.ts` |
| Belum | Norma lengkap (tabel konversi mentah ke standar per track) menunggu data psikolog; cut-off per subtes dipakai sebagai gantinya |

### Interpretasi AI hasil psikotes (pekerjaan 1-5, BRD K-16, UAT-40/41/42)

| Aspek | Isi |
|---|---|
| Prinsip | LLM lokal (Ollama) saja; alamat non-lokal ditolak saat konfigurasi dan saat klien dibuat. Narasi adalah bahan peninjau: tidak pernah mengubah skor, status lulus, atau tahap lamaran. Bawaan mati |
| Aktivasi | Dua syarat: server memiliki `AI_OLLAMA_URL` + `AI_OLLAMA_MODEL` (opsional `AI_TIMEOUT`, bawaan 3m; API dan worker), dan saklar `ai.enabled.psikotes.<OPERATOR|STAFF|MT_S1_D4>` dinyalakan di `/staf/pengaturan` |
| Akses | Izin `ai.interpretation` (HR Admin) dalam scope lamaran: tanpa izin 403, di luar scope atau bukan psikotes 404. Kandidat tidak punya akses |
| Alur | `POST /exam-attempts/{id}/interpretation` membuat baris `pending` + event `exam.ai_requested` (202); worker memanggil model di luar transaksi lalu menandai `done` atau `failed`. 409: `ai_unavailable`, `ai_disabled`, `not_finalized`, `already_pending` |
| Data | Yang dikirim ke model hanya `input` (skor, metrik, nilai tinjauan, hasil battery) tanpa nama, email, atau NIK; disimpan di `ai_interpretations.input`. Narasi immutable (trigger), permintaan ulang membuat baris baru |
| Peninjau | `GET /exam-attempts/{id}/interpretation`; `POST /ai-interpretations/{id}/review` (setuju/tidak setuju + catatan, append-only). Audit: `exam.ai_request`, `exam.ai_done`, `exam.ai_failed`, `exam.ai_review` |
| Layar | Bagian "Interpretasi AI" di halaman hasil psikotes (tampil hanya bila berizin dan saklar menyala), berlabel dibuat model lokal bukan keputusan, memuat panduan probing wawancara |
| Tes | Unit `internal/ai` (`TestLocalAIHost`, `TestNewOllamaRejectsRemote`, `TestOllamaGenerate`, `TestClean`, `TestBuildPrompt`); integrasi `TestAIInterpretation`, `TestAIUnavailableWithoutServer` (Ollama palsu) |
| Belum | Uji dengan Ollama asli menunggu pemilik mengaktifkannya; E2E |

### Kartu peserta dan absensi sesi (pekerjaan 1-6, BRD 5.1, UAT-09/10/26)

| Aspek | Isi |
|---|---|
| Kartu | `GET /exam-invitations/{id}/card` (kandidat pemilik undangan): kode 12 karakter (`ABCD-EFGH-IJKL`) = HMAC-SHA256 berkunci server atas id peserta, diturunkan ulang saat dicek (tidak disimpan). QR dibuat di perangkat dengan `qrcode-generator` (dependency frontend baru). Kode hanya bukti kehadiran fisik; tidak membuka akun dan tidak menggantikan PIN sesi |
| Jadwal | Opsi `attendanceRequired` ("wajib hadir") saat membuat jadwal. Peserta yang belum dicatat hadir ditolak 409 `attendance_required` saat membuat percobaan baru; percobaan yang sudah berjalan tidak terpengaruh. Berlaku bersama PIN sesi (keduanya wajib bila keduanya aktif) |
| Check-in | `POST /exam-schedules/{id}/attendance` (`exams.proctor`): `{code}` dari pindai atau ketikan (huruf kecil, spasi, tanda hubung dinormalkan), atau `{participantId, note}` untuk peserta tanpa kartu (alasan 5 sampai 500 karakter). Check-in ulang = 200 `alreadyCheckedIn` tanpa baris baru. Kode dari jadwal lain atau tidak dikenal 404. Dibatasi 120 percobaan per pengawas per 10 menit (429) |
| Data | `exam_attendance` append-only, unik per peserta; audit `exam.attendance` (metode, alasan). Monitor jadwal memuat `attendedAt` dan `attendanceMethod` per peserta |
| Layar | Kandidat: tombol "Tampilkan kartu peserta" di `/akun/ujian` (QR + kode). Staf: panel "Kehadiran" di monitor jadwal (ketik/pindai lalu Enter; pemindai USB bekerja sebagai papan ketik), kolom Kehadiran, check-in manual beralasan |
| Tes | Unit `TestCardCode`; integrasi `TestAttendanceCardAndCheckIn`; Vitest `ExamCard.test.ts`; E2E `attendance.spec.ts` |
| Belum | Pindai lewat kamera peramban (bawaan: pemindai USB atau ketik kode); pembatalan check-in (koreksi lewat audit, bukan ubah baris) |

## Dashboard dan pelaporan

| Aspek | Isi |
|---|---|
| Layar | `/staf/laporan` (kohort tanggal di zona organisasi, funnel per tahap, waktu per tahap, definisi penyebut, ekspor) |
| API | `GET /reports/recruitment?from&to&job`, `POST|GET /reports/exports`, `POST /reports/exports/{id}/link`, `GET /reports/download` |
| Akses | Scope `reports.read`; ekspor funnel `reports.export`; ekspor data pribadi `pii.export` + limiter global (503 bila Redis tidak ada dan mode ketat). Scope diperiksa saat request, generate (hak akses terbaru pemohon), dan download |
| Validasi | Rentang <= 2 tahun; sel CSV dinetralkan dari formula injection; tautan 60 detik terikat pengguna; berkas dihapus setelah 24 jam |
| Tes | `TestReportsMatchFixtureAndExport` (fixture: kandidat dua lamaran + satu withdrawal), `TestSafeCell`; E2E unduh ekspor |

### Laporan hasil tes dan ekspor metrik psikotes (pekerjaan 1-7, BRD Bab 6)

| Aspek | Isi |
|---|---|
| Rekap | `GET /reports/tests?from&to&track` (`reports.read`, scope unit/lowongan): satu baris per jadwal (batch) dan track dengan peserta, lulus, tidak lulus, tanpa keputusan (Kraepelin dan hasil wajib ditinjau), % lulus, rata-rata skor, wajib ditinjau, belum ditinjau, dan distribusi nilai tinjauan (Kurang, Cukup, Baik, Baik Sekali), ditambah baris total. Kohort = hasil yang selesai (`exam_attempts.finalized_at`) pada rentang di zona organisasi, maks 2 tahun. Definisi tiap angka ada di respons |
| Pareto | `failedPackages`: paket dengan hasil tidak lulus terhadap ambang paket. `failedBattery`: subtes di bawah cut-off (satu per subtes per hasil), atau "skor total di bawah ambang" bila semua subtes lolos cut-off. Urut dari terbanyak, dengan porsi dan kumulatif (2 desimal, setengah ke atas) |
| Ekspor | `POST /reports/exports` kind `tests` (rekap, angka sama dengan dashboard) dan `psikotes` (metrik per peserta: kecepatan, ketelitian, keajegan, ketahanan, tertinggi, terendah, dijawab, salah, per menit, konsistensi, dan deret jawaban per kolom Kraepelin). `reports.export`; filter `track` opsional. Peserta hanya dikenal lewat kode `P-XXXXXXXX` (tanpa nama, email, NIK); sel berawalan `=+-@` dinetralkan (`SafeCell`); pemisah titik koma, BOM UTF-8, desimal koma. Migrasi 0029 memperluas CHECK jenis ekspor |
| Layar | Bagian "Hasil tes" di `/staf/laporan` (rekap, dua tabel pareto, definisi, dua tombol ekspor); filter track ikut bagian MPP |
| Tes | Unit `TestPareto`, `TestBatteryReasons`, `TestFinishRow`, `TestPsikotesMetrics`, `TestTestsCSVSafeCell`; integrasi `TestTestResultsReport` (rekap, filter, izin, CSV tanpa identitas); E2E `tests-report.spec.ts` |
| Belum | Pareto battery tidak diuji end-to-end di E2E (dicakup unit `TestBatteryReasons`); rekap per batch memakai jadwal ujian sebagai batch |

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

### Hak subjek data, consent log, pembekuan akun (pekerjaan 2-10 bagian a, BRD 7.5, UAT-21, K-06)

| Aspek | Isi |
|---|---|
| Layar | Kandidat: `/akun/privasi` (*Privasi dan data saya*: status + riwayat persetujuan, ajukan/batalkan permintaan, tanggapan, unduh salinan). Staf `/staf/privasi`: antrean permintaan, detail kandidat (permintaan, consent log, bekukan/aktifkan kembali), catat permintaan dari kanal lain |
| Data | `data_subject_requests` (jenis, uraian, kanal, metode + catatan verifikasi, status, hasil, tanggapan, penangan, tenggat, `export_until`, `version`), satu terbuka per jenis per kandidat; `consent_events` append-only (`privacy_notice`, `whatsapp`; backfill dari audit registrasi dan opt-in WhatsApp); `users.frozen_at/frozen_reason`. Migrasi `0036_hak_subjek_data` |
| Aturan | Pengajuan portal wajib email terverifikasi; catatan manual wajib catatan verifikasi; mulai/tutup dengan `expectedVersion`; tenggat `privacy.dsar_due_hours` (bawaan 72); penghapusan hanya dipenuhi seluruhnya dan menjalankan anonimisasi di transaksi yang sama (lamaran aktif/legal hold = 409); akses dipenuhi = unduhan mandiri 7 hari (diaudit `privacy.export`); pembekuan mencabut sesi, login ditolak |
| Notifikasi | Email `data_request_closed` (subjek + tautan halaman privasi, tanpa isi tanggapan) saat ditutup, kecuali penghapusan |
| Akses | `privacy.manage` scope organisasi (bawaan Super Admin); kandidat hanya miliknya (permintaan milik orang lain = 404). Batas laju 10/menit per akun untuk pengajuan dan unduhan |
| API | `GET /me/privacy`, `POST /me/data-requests`, `POST /me/data-requests/{id}/cancel`, `GET /me/data-requests/{id}/export`, `GET /admin/privacy/candidates/{id}`, `POST /admin/privacy/candidates/{id}/requests|freeze`, `GET /admin/privacy/requests`, `POST /admin/privacy/requests/{id}/start|complete|reject` |
| Tes | Integrasi `TestDataSubjectRequests`; E2E `privacy.spec.ts` (permintaan akses dari portal sampai unduh salinan) |

### Koreksi NIK berapproval (pekerjaan 2-10 bagian b, BRD 4.1, UAT-16, K-06)

| Aspek | Isi |
|---|---|
| Layar | Detail lamaran staf: bagian *Koreksi NIK* (riwayat, *Ajukan koreksi NIK*, *Batalkan koreksi*). `/staf/privasi` -> kandidat: bagian yang sama untuk akun tanpa lamaran. Antrean `/staf/persetujuan`: jenis *Koreksi NIK* dengan NIK tersamar lama/baru, alasan, bukti, *Setujui koreksi* / *Tolak* |
| Data | `nik_corrections` (NIK baru terenkripsi + blind index hanya selama `pending`, 4 digit terakhir lama/baru, alasan, bukti, pengaju, pemutus, catatan, `reconciliation` jsonb, `version`); satu `pending` per kandidat (indeks unik parsial) |
| Aturan | Pemutus bukan pengaju (CHECK DB + 409 `same_approver`); `expectedVersion` (409 `stale_version`); NIK sama dengan yang tercatat 422; NIK milik akun lain 409 `nik_in_use` (dicek saat mengajukan dan lagi saat menyetujui); sudah diputus 409 `correction_closed`; akun anonim 409. Snapshot lamaran tidak diubah. Disetujui = identitas diganti/dibuat (`verified`), klaim terbuka diselesaikan, evaluasi histori ulang untuk lamaran aktif tanpa kasus bila NIK baru cocok eks-karyawan. Anonimisasi membatalkan koreksi menunggu dan menghapus alasan/bukti/4 digit |
| Notifikasi | Email `nik_corrected` ke kandidat saat disetujui (tanpa nilai NIK) |
| Akses | Mengajukan/membatalkan `identity.correct` (HR Admin per unit); memutus `identity.correct_approve` (bawaan Super Admin, atau peran kustom). Jalur lamaran: lamaran di luar scope 404, tanpa izin 403. Jalur kandidat (`/candidates/{id}`): hanya scope seluruh organisasi, selain itu 404 |
| API | `GET/POST /applications/{id}/nik-corrections`, `GET/POST /candidates/{id}/nik-corrections`, `POST /nik-corrections/{id}/approve|reject|cancel`; item antrean `kind: nik_correction` di `GET /approvals/queue` |
| Tes | Integrasi `TestNikCorrectionFourEyes`; E2E `nik-correction.spec.ts` |

### Status pengiriman email dan kirim ulang (pekerjaan 2-10 bagian c, BRD 2.5, K-02, K-09, UAT-11)

| Aspek | Isi |
|---|---|
| Layar | Detail lamaran staf: *Riwayat email* (template, hasil kirim, status penyedia + kode, *Kirim ulang*). `/staf/komunikasi`: *Ringkasan per template* (7/30/90 hari), kolom status penyedia, aksi *Kirim ulang*, *Catat status*, *Rincian*, dan *Token webhook status email* |
| Data | `email_deliveries.provider_status` (deferred < delivered < bounced < complaint, hanya naik), `provider_status_at`, `bounce_code`, `resend_of`, `resent_by`; `email_delivery_events` append-only (sumber webhook/manual, dedup per `external_id`); `integration_clients.purpose` (`hris`/`email_events`) |
| Aturan | Webhook semua-atau-tidak per kiriman (maks 100); `messageId` asing dihitung, bukan galat; kode tanpa spasi dan tanpa `@` (teks diagnostik diambil kode SMTP-nya saja). Kirim ulang = event `notify.resend`, dirender dari event asal ke alamat akun saat ini, tanpa menggandakan inbox/WhatsApp; ditolak untuk template tautan sekali pakai, `pending`, kirim ulang yang sudah diantre, `complaint`, akun anonim |
| Akses | Riwayat email: `applications.read` dalam scope (tanpa isi dan alamat). Kirim ulang per kandidat: `deliveries.resend` (HR Admin per unit). Komunikasi, catat status, kirim ulang apa pun: `settings.manage`. Token webhook: `credentials.manage`. Webhook: token `atse_` (Bearer atau Basic), terpisah dari token HRIS `atsh_` |
| API | `POST /integrations/email-events`, `GET /applications/{id}/deliveries`, `POST /applications/{id}/deliveries/{deliveryId}/resend`, `GET /admin/deliveries/summary`, `GET/POST /admin/deliveries/{id}/events`, `POST /admin/deliveries/{id}/resend`, `GET/POST /admin/email-event-clients`, `POST /admin/email-event-clients/{id}/revoke` |
| Operasional | `docs/operations/email-deliverability.md` (SPF/DKIM/DMARC, format webhook, pemetaan penyedia, gejala) |
| Tes | Integrasi `TestEmailDeliveryStatusAndResend`; E2E `email-status.spec.ts` |

## Akses, komunikasi, pengaturan

| Aspek | Isi |
|---|---|
| Layar | `/staf/pengguna` (pengguna, peran berscope, matriks), `/staf/pengaturan` (organisasi, brand, kebijakan berversi), `/staf/komunikasi` (riwayat email, dead-letter, replay), `/staf/audit` |
| API | `/admin/users`, `/admin/users/{id}/assignments|status`, `/admin/assignments/{id}/revoke`, `/admin/roles`, `/admin/audit`, `/admin/settings[/{key}[/history]]`, `/admin/organization`, `/admin/units|locations/{id}/active`, `/admin/deliveries`, `/admin/outbox/{id}/replay` |
| Aturan | Cegah penghapusan/penonaktifan Super Admin aktif terakhir (lock baris); staf baru tanpa sandi default (undangan atur sandi); pencabutan berlaku request berikutnya; pengaturan dengan `expectedVersion`, waktu efektif, alasan, riwayat; nilai yang berlaku = versi terbaru yang `effective_at`-nya sudah tiba (jam database; tanpa `effectiveAt` berlaku sekarang), dipakai cooldown histori dan retensi privasi; master data dinonaktifkan tanpa menghapus histori |
| Komunikasi | Template berversi di kode dengan placeholder allowlist (teks polos), inbox kandidat, `email_deliveries` dengan status `pending/sent/failed/ambiguous` (+ status penyedia, 2-10c), dedup per event; email tidak pernah dikirim di dalam transaksi |
| Tes | `TestAdminAccessSettingsAudit`; E2E admin |
