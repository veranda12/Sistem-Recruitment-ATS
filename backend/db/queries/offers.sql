-- Pekerjaan 2-6: template kontrak, offer, dan onboarding (migrasi 0034).

-- ---- Template kontrak

-- name: ListContractTemplateDrafts :many
SELECT d.*, u.display_name AS updated_by_name
FROM contract_template_drafts d JOIN users u ON u.id = d.updated_by
WHERE d.org_id = $1 ORDER BY d.kind, d.track;

-- name: GetContractTemplateDraft :one
SELECT * FROM contract_template_drafts WHERE org_id = $1 AND kind = $2 AND track = $3;

-- name: LockContractTemplateDraft :one
SELECT * FROM contract_template_drafts WHERE org_id = $1 AND kind = $2 AND track = $3 FOR UPDATE;

-- name: InsertContractTemplateDraft :one
INSERT INTO contract_template_drafts (org_id, kind, track, title, body, note, updated_by)
VALUES (@org_id, @kind, @track, @title, @body, @note, @updated_by)
RETURNING *;

-- name: UpdateContractTemplateDraft :one
UPDATE contract_template_drafts SET title = @title, body = @body, note = @note, updated_by = @updated_by,
       updated_at = now(), version = version + 1
WHERE org_id = @org_id AND kind = @kind AND track = @track AND version = @expected_version
RETURNING *;

-- name: LatestContractTemplateVersion :one
SELECT COALESCE(max(version), 0)::int FROM contract_templates WHERE org_id = $1 AND kind = $2 AND track = $3;

-- name: InsertContractTemplate :one
INSERT INTO contract_templates (org_id, kind, track, version, title, body, note, drafted_by, published_by)
VALUES (@org_id, @kind, @track, @version, @title, @body, @note, @drafted_by, @published_by)
RETURNING *;

-- name: ListContractTemplates :many
-- Semua versi terbit (terbaru dulu) untuk halaman template.
SELECT t.*, db.display_name AS drafted_by_name, pb.display_name AS published_by_name
FROM contract_templates t
JOIN users db ON db.id = t.drafted_by
JOIN users pb ON pb.id = t.published_by
WHERE t.org_id = $1
ORDER BY t.kind, t.track, t.version DESC;

-- name: ResolveContractTemplate :one
-- Versi terbit terbaru untuk jenis dan track; template khusus track menang atas template umum (track kosong).
SELECT * FROM contract_templates
WHERE org_id = @org_id AND kind = @kind AND track IN (@track::text, '')
ORDER BY (track <> '') DESC, version DESC
LIMIT 1;

-- name: GetContractTemplate :one
SELECT * FROM contract_templates WHERE id = $1;

-- ---- Offer

-- name: OfferContext :one
-- Data render dokumen: lamaran, lowongan, PTK (opsional), unit, lokasi, profil kandidat, organisasi.
SELECT a.id AS application_id, a.status AS application_status, a.candidate_user_id,
       j.title AS job_title, j.track, j.employment_type,
       COALESCE(r.employment_type, '')::text AS ptk_employment_type, r.contract_months AS ptk_contract_months,
       r.target_join_date AS ptk_target_join_date, COALESCE(r.number, '')::text AS ptk_number,
       un.name AS unit_name, l.name AS location_name, l.city AS location_city,
       COALESCE(cp.full_name, '')::text AS candidate_full_name, COALESCE(cp.address, '')::text AS candidate_address,
       COALESCE(cp.city, '')::text AS candidate_city, c.display_name AS candidate_display_name,
       o.name AS org_name, o.timezone AS org_timezone, tr.program_label AS track_program_label
FROM job_applications a
JOIN job_openings j ON j.id = a.job_id
JOIN tracks tr ON tr.org_id = j.org_id AND tr.code = j.track
LEFT JOIN requisitions r ON r.org_id = j.org_id AND r.id = j.requisition_id
JOIN units un ON un.id = j.unit_id
JOIN locations l ON l.id = j.location_id
JOIN users c ON c.id = a.candidate_user_id
LEFT JOIN candidate_profiles cp ON cp.user_id = a.candidate_user_id
JOIN organizations o ON o.id = a.org_id
WHERE a.id = $1;

-- name: NextOfferNumber :one
-- Nomor offer berikutnya (OL/<tahun>/<urut>) di transaksi pemanggil; rollback ikut membatalkan kenaikan penghitung.
-- Dipakai sebelum render agar {{nomor}} ada di dokumen. Trigger offers_assign_number tetap menjadi cadangan.
WITH y AS (
    SELECT extract(year FROM now() AT TIME ZONE o.timezone)::int AS yr FROM organizations o WHERE o.id = @org_id
), c AS (
    INSERT INTO offer_counters (org_id, year, last_no) SELECT @org_id, y.yr, 1 FROM y
    ON CONFLICT (org_id, year) DO UPDATE SET last_no = offer_counters.last_no + 1
    RETURNING year, last_no
)
SELECT ('OL/' || year || '/' || CASE WHEN last_no < 10000 THEN lpad(last_no::text, 4, '0') ELSE last_no::text END)::text FROM c;

-- name: InsertOffer :one
INSERT INTO offers (org_id, application_id, number, contract_type, contract_months, join_date, end_date, respond_by, terms,
                    letter_template_id, contract_template_id, letter_body, contract_body, created_by)
VALUES (@org_id, @application_id, @number, @contract_type, sqlc.narg(contract_months), @join_date, sqlc.narg(end_date), @respond_by,
        @terms, @letter_template_id, @contract_template_id, @letter_body, @contract_body, @created_by)
RETURNING *;

-- name: LockOffer :one
SELECT * FROM offers WHERE id = $1 FOR UPDATE;

-- name: DecideOffer :one
UPDATE offers SET status = @status, decided_by = @decided_by, decided_at = now(), decision_note = @note,
       issued_at = CASE WHEN @status::text = 'issued' THEN now() ELSE NULL END, version = version + 1, updated_at = now()
WHERE id = @id AND version = @expected_version AND status = 'pending_approval'
RETURNING *;

-- name: RespondOffer :one
UPDATE offers SET status = @status, responded_at = now(), decline_reason = @decline_reason, version = version + 1, updated_at = now()
WHERE id = @id AND version = @expected_version AND status = 'issued'
RETURNING *;

-- name: SignOffer :one
UPDATE offers SET status = 'signed', signed_on = @signed_on, signed_ref = @signed_ref, signed_recorded_by = @recorded_by,
       signed_recorded_at = now(), version = version + 1, updated_at = now()
WHERE id = @id AND version = @expected_version AND status = 'accepted'
RETURNING *;

-- name: WithdrawOffer :one
UPDATE offers SET status = 'withdrawn', withdrawn_reason = @reason, withdrawn_by = @withdrawn_by, withdrawn_at = now(),
       version = version + 1, updated_at = now()
WHERE id = @id AND version = @expected_version AND status IN ('pending_approval', 'issued', 'accepted')
RETURNING *;

-- name: ListOffers :many
SELECT o.*, cb.display_name AS created_by_name, db.display_name AS decided_by_name
FROM offers o
JOIN users cb ON cb.id = o.created_by
LEFT JOIN users db ON db.id = o.decided_by
WHERE o.application_id = $1
ORDER BY o.created_at DESC;

-- name: CandidateOffers :many
-- Untuk kandidat: offer yang sudah terbit ke kandidat (draf menunggu persetujuan/ditolak penyetuju tidak terlihat).
SELECT id, number, status, contract_type, contract_months, join_date, end_date, respond_by, terms, letter_body, contract_body,
       issued_at, responded_at, decline_reason, signed_on, withdrawn_reason, withdrawn_at, version
FROM offers
WHERE application_id = $1 AND issued_at IS NOT NULL
ORDER BY created_at DESC;

-- name: OfferSummary :one
-- Ringkasan untuk detail lamaran (tanpa ketentuan/gaji): offer berjalan + status gerbang HIRED.
SELECT COALESCE((SELECT o.status FROM offers o WHERE o.application_id = @application_id
        AND o.status IN ('pending_approval', 'issued', 'accepted', 'signed')), '')::text AS open_status,
       COALESCE((SELECT o.number FROM offers o WHERE o.application_id = @application_id
        AND o.status IN ('pending_approval', 'issued', 'accepted', 'signed')), '')::text AS open_number,
       COALESCE((SELECT to_char(o.respond_by, 'YYYY-MM-DD') FROM offers o WHERE o.application_id = @application_id
        AND o.status = 'issued'), '')::text AS respond_by,
       (SELECT count(*) FROM offers o WHERE o.application_id = @application_id)::int AS total,
       EXISTS (SELECT 1 FROM offers o WHERE o.application_id = @application_id AND o.status = 'signed')::bool AS signed,
       EXISTS (SELECT 1 FROM onboarding_profiles p WHERE p.application_id = @application_id
               AND p.bank_name <> '' AND p.bank_account_holder <> '' AND p.bank_account_last4 <> ''
               AND p.emergency_name <> '' AND p.emergency_phone <> '')::bool AS profile_complete,
       (SELECT count(*) FROM onboarding_tasks t WHERE t.application_id = @application_id AND t.required)::int AS required_tasks,
       (SELECT count(*) FROM onboarding_tasks t WHERE t.application_id = @application_id AND t.required AND t.done_at IS NOT NULL)::int AS required_done;

-- name: ListPendingOffers :many
-- Antrean persetujuan: offer menunggu persetujuan dalam scope (unit/lowongan) dengan SLA jam bawaan.
SELECT o.id, o.version, o.number, o.created_by, o.created_at, o.application_id, a.unit_id, a.job_id,
       j.title AS job_title, c.display_name AS candidate_name, un.name AS unit_name,
       (now() > o.created_at + make_interval(hours => @sla_hours::int))::bool AS breached
FROM offers o
JOIN job_applications a ON a.id = o.application_id
JOIN job_openings j ON j.id = a.job_id
JOIN users c ON c.id = a.candidate_user_id
JOIN units un ON un.id = a.unit_id
WHERE o.org_id = @org_id AND o.status = 'pending_approval'
  AND (@org_wide::bool OR a.unit_id = ANY(@unit_ids::uuid[]) OR a.job_id = ANY(@job_ids::uuid[]))
ORDER BY o.created_at;

-- ---- Onboarding

-- name: ListOnboardingTaskTemplates :many
SELECT * FROM onboarding_task_templates WHERE org_id = $1 ORDER BY track, sort_order, created_at;

-- name: GetOnboardingTaskTemplate :one
SELECT * FROM onboarding_task_templates WHERE id = $1 AND org_id = $2;

-- name: InsertOnboardingTaskTemplate :one
INSERT INTO onboarding_task_templates (org_id, track, label, description, required, sort_order, created_by, updated_by)
VALUES (@org_id, @track, @label, @description, @required, @sort_order, @actor, @actor)
RETURNING *;

-- name: UpdateOnboardingTaskTemplate :one
UPDATE onboarding_task_templates SET label = @label, description = @description, required = @required, active = @active,
       sort_order = @sort_order, updated_by = @actor, version = version + 1, updated_at = now()
WHERE id = @id AND org_id = @org_id AND version = @expected_version
RETURNING *;

-- name: CopyOnboardingTasks :execrows
-- Salin tugas aktif untuk track lowongan (dan tugas umum) ke lamaran; aman diulang.
INSERT INTO onboarding_tasks (org_id, application_id, template_id, label, description, required, sort_order)
SELECT t.org_id, @application_id, t.id, t.label, t.description, t.required, t.sort_order
FROM onboarding_task_templates t
WHERE t.org_id = @org_id AND t.active AND t.track IN (@track::text, '')
ON CONFLICT (application_id, template_id) DO NOTHING;

-- name: ListOnboardingTasks :many
SELECT t.*, u.display_name AS done_by_name
FROM onboarding_tasks t LEFT JOIN users u ON u.id = t.done_by
WHERE t.application_id = $1
ORDER BY t.sort_order, t.created_at;

-- name: LockOnboardingTask :one
SELECT * FROM onboarding_tasks WHERE id = $1 FOR UPDATE;

-- name: SetOnboardingTask :one
UPDATE onboarding_tasks SET done_at = CASE WHEN @done::bool THEN now() ELSE NULL END,
       done_by = CASE WHEN @done::bool THEN sqlc.narg(actor)::uuid ELSE NULL END, note = @note, version = version + 1
WHERE id = @id AND version = @expected_version
RETURNING *;

-- name: GetOnboardingProfile :one
SELECT * FROM onboarding_profiles WHERE application_id = $1;

-- name: LockOnboardingProfile :one
SELECT * FROM onboarding_profiles WHERE application_id = $1 FOR UPDATE;

-- name: UpsertOnboardingProfile :one
INSERT INTO onboarding_profiles (application_id, org_id, bank_name, bank_account_holder, bank_account_last4, bpjs_tk_last4,
                                 bpjs_kes_last4, npwp_last4, sensitive_ciphertext, sensitive_nonce, key_version, uniform_size,
                                 shoe_size, emergency_name, emergency_relation, emergency_phone)
VALUES (@application_id, @org_id, @bank_name, @bank_account_holder, @bank_account_last4, @bpjs_tk_last4, @bpjs_kes_last4,
        @npwp_last4, @sensitive_ciphertext, @sensitive_nonce, sqlc.narg(key_version), @uniform_size, sqlc.narg(shoe_size),
        @emergency_name, @emergency_relation, @emergency_phone)
ON CONFLICT (application_id) DO UPDATE SET
    bank_name = EXCLUDED.bank_name, bank_account_holder = EXCLUDED.bank_account_holder,
    bank_account_last4 = EXCLUDED.bank_account_last4, bpjs_tk_last4 = EXCLUDED.bpjs_tk_last4,
    bpjs_kes_last4 = EXCLUDED.bpjs_kes_last4, npwp_last4 = EXCLUDED.npwp_last4,
    sensitive_ciphertext = EXCLUDED.sensitive_ciphertext, sensitive_nonce = EXCLUDED.sensitive_nonce,
    key_version = EXCLUDED.key_version, uniform_size = EXCLUDED.uniform_size, shoe_size = EXCLUDED.shoe_size,
    emergency_name = EXCLUDED.emergency_name, emergency_relation = EXCLUDED.emergency_relation,
    emergency_phone = EXCLUDED.emergency_phone, version = onboarding_profiles.version + 1, updated_at = now()
RETURNING *;

-- name: JobTrackForApplication :one
SELECT j.track FROM job_applications a JOIN job_openings j ON j.id = a.job_id WHERE a.id = $1;

-- name: OpenOfferStatus :one
-- Status offer berjalan (kosong bila tidak ada); data onboarding hanya dapat diisi setelah offer diterima.
SELECT COALESCE((SELECT status FROM offers WHERE application_id = $1
                 AND status IN ('pending_approval', 'issued', 'accepted', 'signed')), '')::text;
