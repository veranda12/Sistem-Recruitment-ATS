# Model Otorisasi

Deny-by-default di service dan di query. Hak akses = gabungan *grant* (permission pada scope). Scope: seluruh organisasi (unit dan lowongan kosong), satu unit, atau satu lowongan. Grant dibaca ulang dari database pada setiap request, sehingga pencabutan berlaku pada permintaan berikutnya. Objek di luar scope dijawab 404 agar ID tidak dapat ditebak; aksi tanpa izin pada objek yang terlihat dijawab 403.

## Matriks peran x permission (seed)

| Permission | Super Admin | HR Admin | Recruiter | Hiring Manager | Examiner | Kandidat |
|---|---|---|---|---|---|---|
| jobs.read / jobs.manage / jobs.publish | ya | ya / ya / ya | read | - | - | - |
| requisitions.read / manage / approve | ya | read, approve | read | read, manage | - | - |
| applications.read / transition / assign | ya | ya | read, transition | read | - | milik sendiri lewat `/me` |
| approvals.decide | ya | - | - | ya | - | - |
| identity.reveal (khusus) | ya | ya | - | - | - | - |
| pii.export (khusus) | ya | ya | - | - | - | - |
| talentpool.use (cari talent pool, undang melamar lowongan dalam scope; migrasi 0039) | ya | ya | ya | - | - | - |
| deliveries.resend (kirim ulang email ke kandidat dalam scope; migrasi 0038) | ya | ya | - | - | - | - |
| identity.correct (mengajukan koreksi NIK; migrasi 0037) | ya | ya | - | - | - | - |
| identity.correct_approve (memutus koreksi NIK, bukan pengaju; migrasi 0037) | ya | - (tetapkan lewat peran kustom HR Manager) | - | - | - | - |
| workflows.read / manage / publish (khusus) | ya | ya | - | - | - | - |
| exams.manage / exams.grade | ya | manage | - | - | ya / ya | - |
| exams.proctor (PIN sesi; migrasi 0019) | ya | ya | - | - | - | - |
| announcements.manage (migrasi 0020) | ya | ya | - | - | - | - |
| approvals.escalation / approvals.delegate_manage (migrasi 0030) | ya | ya / ya (unit) | - | - | - | - |
| history.review / history.manage / objections.handle (migrasi 0031) | ya | ya | - | - | - | - |
| history.review_restricted (memutus Merah, migrasi 0031) | ya | - (tetapkan lewat peran kustom, mis. HR Manager) | - | - | - | - |
| requisitions.approve_mgmt (PTK/amandemen level Manajemen, migrasi 0032) | ya | - (tetapkan lewat peran kustom, mis. Manajer Pabrik/Direksi) | - | - | - | - |
| mcu.manage / mcu.read (migrasi 0033) | ya | ya / ya | - | - | - | - |
| offers.manage / offers.templates / onboarding.manage (migrasi 0034) | ya | ya / ya / ya | - | - | - | menjawab offer dan mengisi data karyawan milik sendiri lewat `/me` |
| offers.approve / offers.templates_publish / onboarding.reveal (migrasi 0034) | ya | - (tetapkan lewat peran kustom HR Manager/Legal/Payroll) | - | - | - | - |
| hris.manage (migrasi 0035) | ya | ya | - | - | - | - |
| hris.approve (menyetujui batch migrasi HRIS, membatalkan migrasi tercatat; migrasi 0035) | ya | - (tetapkan lewat peran kustom HR Manager) | - | - | - | - |
| results.release (khusus) | ya | ya | - | - | - | - |
| users.manage / roles.manage / settings.manage / credentials.manage (khusus) | ya | - | - | - | - | - |
| audit.read | ya | ya (unit) | - | - | - | - |
| reports.read / reports.export | ya | ya | - | - | - | - |

Scope seed: HR Admin per unit (OPS, TI); Recruiter OPS per unit, Recruiter TI per lowongan; Hiring Manager per lowongan; Super Admin dan Examiner seluruh organisasi.

**Super Admin memegang semua izin** (sejak migrasi 0015), termasuk `applications.read`, `identity.reveal`, dan `pii.export`. Izin baru yang ditambahkan migrasi berikutnya otomatis diberikan lewat trigger `permissions_grant_super_admin`. Konsekuensinya, akun Super Admin dapat membuka data pribadi kandidat. Batasi jumlah pemegangnya, wajibkan MFA (`MFA_REQUIRED_ROLES`), dan pantau audit. Untuk admin sistem tanpa akses data kandidat, buat peran kustom berisi izin administrasi saja.

## Aturan khusus

| Aturan | Implementasi | Tes |
|---|---|---|
| HM hanya requisition dan keputusan miliknya | Grant lowongan; requisition terlihat bila unit dalam scope atau pemohon/HM = dirinya | `TestRequisitionApprovalAndJob`, `TestCandidateToRecruiterSlice` |
| Master track | Tambah/ubah/nonaktif `settings.manage` (tanpa scope unit: berlaku seluruh organisasi); daftar publik `GET /tracks` tanpa login (tanpa data pribadi) | `TestTrackMasterAdminCRUD`, `track-master.spec.ts` |
| Examiner tidak mendapat NIK/identitas | Tidak punya `applications.read`; review esai memakai kode peserta | `TestExamProtocolOnRealDB` |
| Reveal NIK | `identity.reveal` + alasan >= 10 karakter + audit | `TestCandidateToRecruiterSlice` |
| Talent pool staf | Daftar `talentpool.use` scope apa pun (anggota pool tingkat organisasi, data terbatas); undangan ke lowongan di luar scope 422 `jobId`; kandidat bukan anggota 404; examiner/kandidat 403 | `TestTalentPoolStaffSearchAndInvite` |
| Status dan kirim ulang email | Riwayat email lamaran `applications.read` dalam scope (tanpa isi dan alamat); kirim ulang `deliveries.resend` dalam scope lamaran, email kandidat lain lewat lamaran itu 404; Komunikasi `settings.manage`; webhook hanya token `atse_` (token HRIS 401) | `TestEmailDeliveryStatusAndResend` |
| Koreksi NIK | Ajukan `identity.correct`, putus `identity.correct_approve` dalam scope lamaran (di luar scope 404, tanpa izin 403); jalur tanpa lamaran hanya scope organisasi; pemutus bukan pengaju (CHECK DB) | `TestNikCorrectionFourEyes` |
| Self-approval | Penyetuju bukan pelaku yang memindahkan ke tahap persetujuan; requisition tidak disetujui pemohon | `TestApprovalGuardsOnRealDB`, `TestRequisitionApprovalAndJob` |
| Delegasi approval | Grant pemberi (`approvals.decide` + `applications.read`, `requisitions.approve` + `requisitions.read`) dimuat untuk penerima selama periode aktif, ditandai atas nama; tanpa delegasi berantai; pencabutan langsung berlaku. Membuat delegasi atas nama orang lain butuh `approvals.delegate_manage` (organisasi, atau unit bila delegasi ber-unit) dan tidak boleh ke diri sendiri. Delegasi tidak memberi `identity.reveal` | `TestDelegationOnBehalfApproval`, `TestDelegationGuards`, `TestRequisitionDelegationAndSLA` |
| Eskalasi SLA | Pemegang `approvals.escalation` menerima email dan tab *Tereskalasi* untuk scope-nya; tidak otomatis berhak memutus (aturan peran dan kuorum workflow tetap) | `TestApplicationSLASweep` |
| Need Review dan data histori | Kasus dan rincian lamaran lain mengikuti scope `applications.read`; catatan disiplin dan rujukan bukti hanya untuk `history.review_restricted` (disamarkan untuk yang lain); kandidat hanya melihat "Dalam verifikasi administrasi". Data eks-karyawan: `history.manage` (tanpa NIK utuh di respons) | `TestNeedReviewHoldDecisionAndSLA`, `TestFormerEmployeeCRUDAndImport` |
| Migrasi HRIS | Batch hanya terlihat bila seluruh unit isinya dalam scope `hris.manage`/`hris.approve` (di luar scope 404, tanpa izin 403); penyetuju wajib orang lain (CHECK DB); berkas CSV/API berisi data pribadi lengkap hanya dari batch yang disetujui, diaudit, dan dibatasi laju; mapping `settings.manage`; token integrasi `credentials.manage`, hanya untuk `/integrations/hris` | `TestHRISMigrationFlow`, `hris.spec.ts` |
| Offer dan data karyawan | Ketentuan dan dokumen offer hanya `offers.manage`/`offers.approve` dalam scope lamaran (di luar scope 404, tanpa izin 403); penyetuju dan penerbit template wajib orang lain (CHECK DB); NIK di dokumen tersamar kecuali `identity.reveal` + alasan; nomor rekening/BPJS/NPWP lengkap hanya `onboarding.reveal` + alasan, diaudit; recruiter/HM hanya status | `TestOfferFlowOnboardingAndGate`, `offer.spec.ts` |
| Data MCU (kesehatan) | Rincian hasil hanya `mcu.read` atau `mcu.manage` dalam scope lamaran (tanpa izin 403, di luar scope 404), setiap akses diaudit `mcu.view`; recruiter/HM hanya ringkasan tanpa status kelayakan; kandidat hanya surat rujukan | `TestMcuAccessAuditCancelAndPrivacy`, `mcu.spec.ts` |
| PTK bertingkat dan amandemen | Rincian PTK hanya untuk pemohon, hiring manager, atau `requisitions.read` di unit (selain itu 404); level 1 `requisitions.approve`, level 2 `requisitions.approve_mgmt` di unit PTK; pemohon/pengaju tidak memutus atau diwakili, pemutus level sebelumnya tidak memutus level berikutnya; amandemen diajukan pemohon, hiring manager, atau `jobs.manage` di unit | `TestRequisitionTwoLevelApproval`, `TestRequisitionAmendment` |
| Konten lowongan | Ubah JD/kualifikasi `jobs.manage`, riwayat `jobs.read`, keduanya dalam scope lowongan (di luar scope 404) | `TestJobContentVersioning` |
| Keberatan | Kandidat hanya atas lamarannya sendiri; staf `objections.handle` dalam scope unit/lowongan lamaran (di luar scope 404) | `TestNoShowAndObjectionReopen` |
| Rincian audit | `GET /admin/audit` mengirim `detail` hanya untuk allowlist aksi persetujuan (`application.approval`, `requisition.*`, `approval.*`) beserta nama orang yang diwakili, pemberi, dan penerima delegasi; aksi lain `detail = null` karena isinya belum ditinjau untuk privasi | `TestApprovalQADefectRegressions` |
| Tombol sesuai scope | Detail lamaran mengirim `canNotifyDecision` dan kapasitas approval yang sudah menerapkan aturan setuju-sendiri, sehingga UI tidak menawarkan tindakan yang akan ditolak server | `TestApprovalQADefectRegressions` |
| Admin aktif terakhir | Lock baris super_admin aktif; cabut/nonaktifkan terakhir -> 409 | `TestAdminAccessSettingsAudit` |
| Tindakan massal | Undangan ujian memeriksa scope tiap lamaran; hasil per item | `TestExamProtocolOnRealDB` |
| Pengumuman lowongan | Sasaran `job` mengikuti scope lowongan: di luar scope pengelola = 422 saat membuat, 404 saat mengubah/terbit/tarik, tidak tampil di daftar staf. Sasaran `all`/`track` = konten organisasi | `TestAnnouncementValidationAndAccess` |
| Persetujuan talent pool | Hanya kandidat atas dirinya lewat `/me/talent-pool`; staf 403 dan hanya melihat status di detail lamaran | `TestTalentPoolConsent` |
| PIN sesi ujian | `exams.proctor` terpisah dari `exams.manage`: examiner (penyusun soal) tidak dapat menerbitkan atau memperpanjang PIN. Jadwal ujian berlaku seluruh organisasi (tanpa unit), sehingga jadwal tidak dikenal = 404 dan tidak ada scope unit untuk jadwal | `TestExamSessionPIN` |
| File, ekspor, metrik | Dokumen: pemilik atau staf dalam scope lamaran pemilik; ekspor: scope saat request/generate/download; `/metrics` hanya port internal | `TestDocumentUploadScanAndScopedDownload`, `TestReportsMatchFixtureAndExport`, `TestAdminAccessSettingsAudit` |
| Dua unit, dua kandidat, ID valid | Recruiter OPS vs TI, kandidat A vs B memakai ID objek nyata | `TestCandidateToRecruiterSlice` |
