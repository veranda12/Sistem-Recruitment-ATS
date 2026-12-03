# ERD dan Kamus Data

Sumber kebenaran skema: `backend/db/migrations/*.up.sql` (versi 29 di branch ini). Diagram ini merangkum relasi utama sampai migrasi 0006; kolom audit (`created_at`, `updated_at`, `version`) tidak semuanya ditampilkan. Tabel dan kolom dari migrasi 0007 sampai 0029 dirangkum di bagian [Tambahan setelah migrasi 0006](#tambahan-setelah-migrasi-0006).

```mermaid
erDiagram
    organizations ||--o{ units : memiliki
    organizations ||--o{ locations : memiliki
    organizations ||--o{ users : memiliki
    users ||--o{ sessions : login
    users ||--o{ scoped_role_assignments : diberi
    roles ||--o{ role_permissions : berisi
    roles ||--o{ scoped_role_assignments : dipakai
    units ||--o{ scoped_role_assignments : scope
    job_openings ||--o{ scoped_role_assignments : scope

    users ||--|| candidate_profiles : profil
    users ||--o| candidate_identities : "NIK terenkripsi"
    candidate_profiles ||--o{ education : riwayat
    candidate_profiles ||--o{ experiences : riwayat
    candidate_profiles ||--o{ certifications : riwayat
    users ||--o{ documents : unggah
    users ||--o{ identity_claims : "klaim manual"

    units ||--o{ requisitions : meminta
    requisitions ||--o{ job_openings : "dipublikasikan sebagai"
    workflows ||--o{ workflow_versions : versi
    workflow_versions ||--o{ workflow_stages : materialisasi
    workflows ||--o{ job_openings : dipakai
    job_openings ||--o{ job_applications : menerima
    users ||--o{ job_applications : melamar
    workflow_versions ||--o{ job_applications : "dipin saat apply"
    job_applications ||--|| application_snapshots : snapshot
    job_applications ||--o{ transition_history : histori
    job_applications ||--o{ approvals : persetujuan
    job_applications ||--o{ interviews : interview
    interviews ||--o{ interview_panelists : panel
    interviews ||--o{ interview_changes : riwayat
    interviews ||--o{ evaluations : scorecard

    question_banks ||--o{ questions : berisi
    questions ||--o{ question_versions : versi
    exam_packages ||--o{ exam_package_versions : versi
    exam_package_versions ||--o{ exam_schedules : dijadwalkan
    exam_schedules ||--o{ exam_participants : undangan
    job_applications ||--o{ exam_participants : diundang
    exam_participants ||--o{ exam_attempts : attempt
    exam_attempts ||--o{ attempt_items : "urutan item/opsi"
    attempt_items ||--o| exam_answers : jawaban
    exam_attempts ||--o{ exam_save_receipts : "receipt autosave"
    exam_attempts ||--o| exam_submissions : "receipt final"
    exam_attempts ||--o| exam_results : nilai
    attempt_items ||--o{ essay_grades : "nilai esai"

    users ||--o{ notifications : inbox
    organizations ||--o{ outbox : event
    organizations ||--o{ audit_logs : audit
    organizations ||--o{ system_settings : pengaturan
    system_settings ||--o{ system_setting_history : riwayat
    users ||--o{ exports : ekspor
```

## Kamus kolom penting

| Tabel.kolom | Tipe | Makna / aturan |
|---|---|---|
| `users.kind` | text | `staff` atau `candidate`; email unik per organisasi (`lower`). |
| `users.password_hash` | text | Argon2id m=19 MiB, t=2, p=1. Tidak pernah diserialisasi ke JSON. |
| `sessions.token_digest` | bytea | SHA-256 token cookie; token mentah hanya di browser. `idle_expires_at`, `absolute_expires_at`, `revoked_at`. |
| `scoped_role_assignments.unit_id / job_id` | uuid null | Keduanya null = seluruh organisasi; `job_id` membatasi ke satu lowongan. `revoked_at` mencabut pada request berikutnya. |
| `candidate_identities.nik_ciphertext / nik_nonce / key_version` | bytea, int | AES-256-GCM, nonce 12 byte acak per baris, AAD = org. |
| `candidate_identities.nik_blind_index` | bytea(32) | HMAC-SHA256 kunci terpisah; `UNIQUE(org_id, nik_blind_index)` = satu master per NIK. |
| `candidate_identities.nik_last4` | text | Untuk tampilan tersamar. |
| `job_applications.workflow_version_id, stage_key` | uuid, text | Versi workflow dipin saat apply; FK komposit ke `workflow_stages`. `UNIQUE(job_id, candidate_user_id)`. |
| `job_applications.applied_at / stage_entered_at` | timestamptz | Terpisah untuk metrik waktu per tahap. |
| `application_snapshots.profile` | jsonb | Salinan profil saat melamar; trigger menolak UPDATE/DELETE. |
| `transition_history.execution_id` | uuid unik | Event/perintah duplikat menjadi no-op. Append-only. `rule_ref` = edge, rule, versi; `input_summary` = nilai fakta allowlist nonpribadi; field pribadi yang dipakai rule hanya namanya (`personalFieldsEvaluated`, sejak 2-8). |
| `workflow_versions.definition` | jsonb | Graph immutable (trigger). `workflows.draft_definition` dapat diubah. |
| `exam_attempts.seed / algo_version` | bytea, int | Seed privat + versi algoritma pengacakan; tidak pernah dikirim ke klien. |
| `exam_attempts.started_at / deadline_at` | timestamptz | Dari jam DB, termasuk akomodasi, dibatasi penutupan jadwal. |
| `exam_attempts.revision` | bigint | Naik satu per batch commit; = jumlah `exam_save_receipts` attempt. |
| `attempt_items.option_map` | jsonb | ID opsi opaque per attempt -> ID opsi asli; kunci jawaban tidak ikut ke peserta. |
| `exam_answers.revision` | int | Revisi per butir; `baseRevision` basi -> 409 dengan state server. |
| `exam_save_receipts.response` | bytea | Byte ACK persis; retry `op_id` sama mengembalikan byte yang sama. |
| `exam_submissions.answers_digest` | bytea | `sha256(snapshot::jsonb::text)` dihitung PostgreSQL; dapat diverifikasi ulang. Satu baris per attempt (PK). |
| `interview_panelists.period` | tstzrange | Exclusion constraint GiST mencegah bentrok jadwal interviewer aktif. |
| `outbox.status / attempts / available_at / locked_until` | | `pending/done/dead`, backoff + jitter, lease klaim. Indeks parsial `WHERE status='pending'`. |
| `processed_events(consumer, event_id)` | | Dedup per consumer. |
| `audit_logs` | | Actor, action, target, scope unit, outcome, reason, request ID, detail. Append-only (trigger). |
| `idempotency_keys` | | Scope aktor + operasi + resource + key; digest payload + respons disimpan di transaksi yang sama. |

## Tambahan setelah migrasi 0006

| Migrasi | Tabel / kolom | Makna / aturan |
|---|---|---|
| 0007_mfa | `users.mfa_last_step`, `mfa_recovery_codes` | TOTP staf; langkah terakhir yang dipakai mencegah replay kode; kode pemulihan disimpan sebagai digest, sekali pakai |
| 0008_cv_parsing | `cv_parse_runs`, `cv_parse_pages`, `cv_parse_artifacts`, `cv_field_suggestions`, `cv_evidence_refs`, `cv_suggestion_evidence`, `cv_review_events`; `candidate_skills`, `candidate_languages`, `candidate_links`, `candidate_projects` | Run pembacaan CV adalah sumber kebenaran antrean: `fence` naik setiap klaim, `lease_owner`/`lease_until`; worker yang kehilangan lease tidak dapat menulis hasil. Detail di `docs/cv-parsing.md` |
| 0009_cv_parse_timing | `cv_parse_runs.claimed_at` | Waktu proses dihitung sejak klaim |
| 0010_message_templates | `message_templates` | Template email/WhatsApp berversi yang dapat diubah admin |
| 0011_whatsapp | `candidate_profiles.whatsapp_opt_in_at`, `email_deliveries.channel` (`email`/`whatsapp`) | Persetujuan kandidat untuk WhatsApp; log pengiriman per kanal |
| 0012_exam_activity | `exam_attempt_events` | Log perilaku peserta (pindah tab, keluar layar penuh, tempel teks), urut per `client_seq` |
| 0013_custom_roles | `roles.version`, `roles.updated_at`, `roles.archived_at` | Peran kustom dengan versi dan arsip |
| 0014_privacy | `users.anonymized_at`, `users.legal_hold_at`, `users.legal_hold_reason`; izin `privacy.manage` | Anonimisasi dan legal hold; lihat Kebijakan penghapusan |
| 0015_super_admin_all | trigger `permissions_grant_super_admin` | Super Admin memegang semua izin, termasuk izin baru dari migrasi berikutnya |
| 0016_track_ptk | `requisitions.track`, `line`, `target_join_date`, `reason_category`; `job_openings.track`, `job_openings.quota` | Track `OPERATOR`/`STAFF`/`MT_S1_D4` (sejak 0040 master data `tracks`, CHECK diganti FK). FK komposit `(org_id, requisition_id, track)` memaksa track lowongan sama dengan requisition. `quota >= 1`; total kuota lowongan draft/published per requisition tidak melebihi headcount (diperiksa aplikasi setelah requisition di-lock) |
| 0017_workflow_track | `workflows.track` | NULL = workflow umum (OPERATOR/STAFF). Workflow ber-track hanya untuk lowongan track yang sama; lowongan `MT_S1_D4` wajib workflow track MT. Diperiksa aplikasi saat lowongan dibuat dan diterbitkan |
| 0040_track_master | `tracks` (PK `(org_id, code)`; kode `^[A-Z][A-Z0-9_]{1,31}$` tidak dapat diubah; `name`, `program_label` untuk `{{program}}` offer, `description`, `min_education` (NULL/`SMA_SMK`/`D3`/`S1_D4`/`S2`), `requires_track_workflow`, `sort_order`, `active`, `version`, pembuat/pengubah); fungsi `insert_default_tracks` + trigger `organizations_default_tracks` (tiga track bawaan untuk organisasi lama dan baru) | CHECK tiga nilai di `requisitions.track`, `job_openings.track`, `workflows.track`, `announcements.target_track`, `former_employees.affected_track` diganti FK komposit `(org_id, kolom) -> tracks(org_id, code)` (`NOT VALID` lalu `VALIDATE`). Tidak ada hapus, hanya nonaktif. `assessment_batteries.track` (modul ujian) tetap CHECK tiga nilai. Kompatibel mundur: binary lama tetap berjalan karena tiga kode lama tetap ada |
| 0039_talent_pool_pengumuman | `talent_pool_invitations` (append-only, satu undangan per kandidat per lowongan); `announcements.notified_at`, `notified_count` (CHECK keduanya terisi bersama); izin `talentpool.use` (HR Admin, Recruiter) | Talent pool untuk staf dan pengumuman lewat email/WhatsApp (BRD 2.1, 7.5, UAT-23) |
| 0038_status_email | `email_deliveries.provider_status` (deferred/delivered/bounced/complaint), `provider_status_at`, `bounce_code` (pola tanpa spasi dan @), `resend_of`, `resent_by`; `email_delivery_events` (append-only, sumber webhook/manual, `external_id` unik per pengiriman, klien atau pencatat); `integration_clients.purpose` (`hris`/`email_events`, bawaan `hris`); izin `deliveries.resend` (HR Admin) | Status penyedia email, kirim ulang per kandidat, ringkasan per template (BRD 2.5, UAT-11) |
| 0037_koreksi_nik | `nik_corrections` (kandidat, lamaran + unit opsional (keduanya NULL = jalur tingkat kandidat), 4 digit terakhir lama/baru, NIK baru terenkripsi + blind index hanya saat `pending`, alasan, bukti, pengaju, status pending/approved/rejected/cancelled, pemutus, catatan, `reconciliation`, `version`); CHECK empat mata `decided_by <> requested_by`; indeks unik satu `pending` per kandidat; izin `identity.correct` (HR Admin) dan `identity.correct_approve` | Koreksi NIK berapproval (UAT-16); nilai rahasia tidak tinggal di tabel setelah diputus |
| 0036_hak_subjek_data | `data_subject_requests` (jenis access/correction/erasure/restriction, uraian, kanal portal/manual, metode + catatan verifikasi, pembuat, status, hasil, tanggapan, penangan, tenggat, waktu tutup, `export_until`, `version`), `consent_events` (tujuan `privacy_notice`/`whatsapp`, setuju/cabut, versi teks, sumber candidate/erasure/backfill; append-only `forbid_mutation`), `users.frozen_at` + `frozen_reason` | Satu permintaan terbuka per kandidat per jenis (indeks unik parsial); CHECK status-hasil konsisten (ditutup wajib hasil + waktu tutup); `export_until` hanya untuk akses yang selesai; backfill consent dari audit `candidate.register` dan `candidate_profiles.whatsapp_opt_in_at` |
| 0035_migrasi_hris | `hris_batch_counters`, `hris_batches` (nomor `HRIS/<tahun>/<urut>`, salinan mapping + versi, catatan, status, pembuat/penyetuju/catatan keputusan, waktu tutup), `integration_clients` (nama, `token_hash` SHA-256 unik, `token_hint` 4 karakter, pembuat, terakhir dipakai, pencabutan), `hris_items` (batch, lamaran, status, employee ID, pesan, sumber hasil csv/api/manual, pencatat staf atau klien, pembatalan); izin `hris.manage` (HR Admin) dan `hris.approve` | CHECK empat mata (`decided_by <> created_by`) dan status-keputusan konsisten; satu item aktif (`queued`/`migrated`) per lamaran dan employee ID unik tanpa membedakan huruf besar/kecil di antara item `migrated` (indeks unik parsial); berhasil wajib employee ID, gagal wajib pesan >= 3 karakter; mapping di `system_settings` kunci `hris.mapping` |
| 0034_offering_onboarding | `contract_template_drafts` + `contract_templates` (Offering Letter/PKWT/PKWTT per track, versi append-only `forbid_mutation`), `offer_counters`, `offers` (nomor `OL/<tahun>/<urut>`, jenis kontrak, tanggal mulai/berakhir/batas jawaban, ketentuan, dokumen beku, status, persetujuan, tanda tangan, penarikan), `onboarding_task_templates`, `onboarding_tasks`, `onboarding_profiles` (`sensitive_ciphertext/nonce/key_version` + `*_last4`); CHECK `workflow_stages.type` + `offering`; enam izin baru (HR Admin: manage, templates, onboarding.manage) | Satu offer berjalan per lamaran (indeks unik parsial); CHECK empat mata di template (`drafted_by <> published_by`) dan offer (`decided_by <> created_by`); PKWT wajib lama + tanggal berakhir, PKWTT tanpa keduanya; `signed` wajib tanggal + pencatat; tugas onboarding unik per lamaran + template |
| 0033_mcu | `mcu_clinics` (nama unik per organisasi, aktif/nonaktif), `mcu_referrals` (salinan klinik, jadwal + zona waktu, masa berlaku rujukan, status `scheduled/completed/cancelled`, hasil `fit_status`, `restriction_summary`, `examined_on`, `result_valid_until`, `authorized_ref`); CHECK `workflow_stages.type` + `mcu`; izin `mcu.manage`, `mcu.read` (HR Admin) | Satu rujukan `scheduled` per lamaran (indeks unik parsial); CHECK `completed` wajib hasil lengkap, `fit_restricted` wajib ringkasan, berlaku hasil >= tanggal periksa; FK komposit ke klinik organisasi yang sama. Tidak ada kolom diagnosis |
| 0032_ptk_lanjutan | `requisitions` + `number` (unik per organisasi, trigger `requisition_assign_number` + `requisition_counters`), `contract_months`, `job_description`, `qualifications`, `approval_levels`, `approval_level`, `level_entered_at`; `requisition_amendments` (satu `submitted` per PTK); `requisition_approvals` (jejak keputusan per level, `forbid_mutation`); `job_content_versions` (`forbid_mutation`); CHECK `approval_sla_breaches.subject_type` + `requisition_amendment`; izin `requisitions.approve_mgmt` | Nomor PTK lama diisi menurut urutan dibuat; keputusan PTK lama disalin ke `requisition_approvals` level 1; CHECK `approval_level <= approval_levels`, amandemen `headcount_to > headcount_from` dan keputusan lengkap. Binary lama: nomor tetap diberikan trigger, tetapi persetujuan level 2 dapat dilewati (lihat rollback di daily report Pengerjaan 20) |
| 0031_histori_need_review | `former_employees` (indeks unik aktif per `(org_id, nik_blind_index)`), `no_show_records` (unik `(kind, ref_id)`), `history_reviews` (unik per lamaran), `candidate_objections` (satu yang belum selesai per lamaran); CHECK `approval_sla_breaches.subject_type` + `history_review`/`objection`; CHECK `approval_delegations.scope_kind` + `history_review`; izin `history.review`, `history.review_restricted`, `history.manage`, `objections.handle` | Eks-karyawan: tanpa NIK utuh, CHECK disiplin terverifikasi wajib catatan + bukti, arsip lewat `archived_at` (tidak dihapus). Review: status `open/cleared/rejected/withdrawn`, CHECK keputusan lengkap. Keberatan: CHECK `resolved` wajib `outcome` + `resolved_at`. `nik_blind_index` disembunyikan dari JSON (override sqlc) |
| 0030_sla_delegasi | `approvals.on_behalf_of_user_id` + indeks unik `approvals_principal_unique_idx` (aplikasi, tahap, entri, coalesce(on_behalf, approver)); `requisitions.submitted_at`, `requisitions.decided_on_behalf_of`; `approval_delegations`; `approval_sla_breaches` (trigger `approval_sla_breaches_append_only`); izin `approvals.escalation`, `approvals.delegate_manage` | Delegasi: CHECK pemberi berbeda dari penerima, periode `ends_at > starts_at` dan maks 90 hari, `revoked_at`/`revoked_by` terisi bersamaan; FK komposit `(org_id, user)` dan `(org_id, unit_id)`. Breach: unik `(subject_type, subject_id, entry_ref)`, `entry_ref` = id `transition_history` (lamaran) atau epoch `submitted_at` (PTK). PTK lama tanpa `submitted_at` tidak punya SLA |
| 0026_battery | `exam_package_versions.draw_rules`; `exam_results.manual_score/manual_category/manual_by/manual_at`; `assessment_batteries`; `battery_versions` (immutable); `battery_results` (immutable, unik per lamaran + versi) | Generator per kelompok, nilai tinjauan, Assessment Battery |
| 0027_ai_interpretation | izin `ai.interpretation`; `ai_interpretations` (pending ke done/failed sekali, lalu immutable; `input` tanpa identitas); `ai_interpretation_reviews` (append-only) | Interpretasi AI psikotes (LLM lokal, bawaan mati) |
| 0028_attendance | `exam_schedules.attendance_required`; `exam_attendance` (append-only, unik per peserta; metode `qr`/`manual`, alasan wajib untuk manual) | Kartu peserta (kode QR diturunkan dari HMAC, tidak disimpan) dan absensi sesi |
| 0029_ekspor_hasil_tes | `exports.kind` menerima `tests` dan `psikotes` | Ekspor rekap hasil tes dan metrik psikotes |
| 0025_exam_images | `exam_images` (FK komposit `(org_id, bank_id)` ke `question_banks`; trigger `exam_images_immutable`) | Gambar soal disimpan ulang sebagai PNG di `OBJECT_DIR/exam-images`; dirujuk token `[gambar:<id>]` di teks soal/opsi |
| 0024_sikap | CHECK `question_versions.kind` + `sikap` | Sikap Kerja/SJT: poin per opsi, dimensi, kode pasangan di `config`; profil di `exam_results.metrics` |
| 0023_ketelitian | CHECK `question_versions.kind` + `ketelitian` | Tes Ketelitian & Kecepatan; konfigurasi di `config`, pasangan dibangkitkan dari seed attempt; tanpa tabel atau kolom baru |
| 0022_kraepelin | `question_versions.config` (jsonb, bawaan `{}`), CHECK `kind` + `kraepelin`; `exam_results.review_required` (bawaan false), `exam_results.metrics` (jsonb) | Psikotes Kraepelin: konfigurasi soal immutable, deret dibangkitkan dari `exam_attempts.seed` (tidak disimpan), metrik kurva kerja untuk ditinjau manusia (`score`/`passed` NULL) |
| 0021_ekspor_mpp | CHECK `exports.kind` + `mpp` | Ekspor laporan MPP Fulfillment per PTK; tanpa tabel atau kolom baru |
| 0020_pengumuman_talent_pool | `announcements`; `talent_pool_consents` (trigger `talent_pool_consents_immutable`); izin `announcements.manage` | Pengumuman: CHECK sasaran konsisten (`all` tanpa track/job, `track` dengan track, `job` dengan FK komposit `(org_id, target_job_id)`), CHECK periode, `published_at`/`withdrawn_at` wajib sesuai status, tidak pernah dihapus. Talent pool: append-only, status = baris terbaru per `user_id` (indeks `(user_id, id DESC)`) |
| 0019_exam_device_pin | `exam_schedules.device_policy`, `pin_required`, `pin_digest`, `pin_expires_at`, `pin_issued_at`, `pin_issued_by`; CHECK `exam_attempt_events.kind` + `fullscreen_enter`/`fullscreen_exit`; izin `exams.proctor` | Kebijakan perangkat `any`/`desktop_only` (bawaan `any`). `pin_digest` = HMAC-SHA256 berkunci (32 byte), tidak pernah dikirim ke klien (`json:"-"`); CHECK digest dan kedaluwarsa terisi bersamaan. Izin diberikan ke HR Admin; Super Admin lewat trigger 0015 |
| 0018_pendidikan_minimum | `job_openings.min_education`, `job_openings.min_gpa` | Jenjang minimum `SMA_SMK` < `D3` < `S1_D4` < `S2` (NULL = tanpa syarat); IPK minimum 0 sampai 4, hanya bersama jenjang (CHECK). Diperiksa aplikasi saat melamar terhadap profil terkini. Cooldown histori disimpan sebagai pengaturan `history.cooldown_months.<TRACK>` di `system_settings`, bukan kolom |

## Kebijakan penghapusan

FK histori penting memakai `ON DELETE RESTRICT`. Tabel bukti (`audit_logs`, `transition_history`, `application_snapshots`, `workflow_versions`, `question_versions`, `exam_package_versions`, `exam_submissions`, `essay_grades`, `interview_changes`, `system_setting_history`) menolak UPDATE/DELETE lewat trigger `forbid_mutation`. Sejak migrasi 0014, `application_snapshots` dan `exam_submissions` memakai `forbid_mutation_unless_erasure`: UPDATE hanya diizinkan di transaksi anonimisasi yang menjalankan `SET LOCAL ats.privacy_erasure = 'on'`, DELETE tetap ditolak. Penghapusan data pribadi atas permintaan subjek data mengikuti prosedur di `docs/product/privacy.md` (anonimisasi kolom identitas, bukan penghapusan baris bukti). Retensi otomatis tersedia tetapi mati secara bawaan sampai nilai retensi diputuskan pemilik kebijakan.

## Indeks akses utama

`(job_id, stage_key, applied_at, id)`, `(candidate_user_id, applied_at, id)`, `(org_id, unit_id, applied_at desc, id desc)`, `(schedule_id, status)`, `UNIQUE(attempt_id, item_id)` (PK), outbox pending parsial, `exam_attempts(deadline_at) WHERE status='in_progress'` untuk worker expiry, `audit_logs(org_id, created_at desc, id desc)`. Daftar besar memakai keyset pagination dengan tie-breaker ID.
