-- Pekerjaan 2-7: migrasi kandidat diterima ke HRIS (BRD 7.7, K-10, UAT-14).

-- name: NextHRISBatchNumber :one
-- Nomor batch berikutnya (HRIS/<tahun>/<urut>) di transaksi pemanggil; rollback ikut membatalkan kenaikan penghitung.
WITH y AS (
    SELECT extract(year FROM now() AT TIME ZONE o.timezone)::int AS yr FROM organizations o WHERE o.id = @org_id
), c AS (
    INSERT INTO hris_batch_counters (org_id, year, last_no) SELECT @org_id, y.yr, 1 FROM y
    ON CONFLICT (org_id, year) DO UPDATE SET last_no = hris_batch_counters.last_no + 1
    RETURNING year, last_no
)
SELECT ('HRIS/' || year || '/' || CASE WHEN last_no < 10000 THEN lpad(last_no::text, 4, '0') ELSE last_no::text END)::text FROM c;

-- name: InsertHRISBatch :one
INSERT INTO hris_batches (org_id, number, mapping, mapping_version, note, created_by)
VALUES (@org_id, @number, @mapping, @mapping_version, @note, @created_by)
RETURNING *;

-- name: InsertHRISItem :one
INSERT INTO hris_items (org_id, batch_id, application_id) VALUES (@org_id, @batch_id, @application_id) RETURNING *;

-- name: HRISSource :one
-- Data satu lamaran untuk baris migrasi: lamaran, lowongan, unit, lokasi, PTK, profil + identitas kandidat, pendidikan
-- tertinggi, offer bertanda tangan terakhir, data karyawan, waktu hired, dan nomor karyawan lama (rehire) bila NIK
-- cocok dengan data eks-karyawan aktif.
SELECT a.id AS application_id, a.org_id, a.status AS application_status, a.candidate_user_id, a.unit_id, a.job_id,
       j.title AS job_title, j.track, un.code AS unit_code, un.name AS unit_name, l.name AS location_name,
       COALESCE(r.number, '')::text AS ptk_number,
       c.email AS candidate_email, COALESCE(cp.full_name, '')::text AS full_name, COALESCE(cp.phone, '')::text AS phone,
       COALESCE(to_char(cp.birth_date, 'YYYY-MM-DD'), '')::text AS birth_date, COALESCE(cp.address, '')::text AS address, COALESCE(cp.city, '')::text AS city,
       ci.nik_ciphertext, ci.nik_nonce, ci.key_version AS nik_key_version, COALESCE(ci.nik_last4, '')::text AS nik_last4,
       COALESCE(ed.level, '')::text AS education_level, COALESCE(ed.institution, '')::text AS education_institution,
       COALESCE(ed.major, '')::text AS education_major,
       COALESCE(o.number, '')::text AS offer_number, COALESCE(o.contract_type, '')::text AS contract_type,
       COALESCE(o.contract_months::text, '')::text AS contract_months, COALESCE(to_char(o.join_date, 'YYYY-MM-DD'), '')::text AS join_date,
       COALESCE(to_char(o.end_date, 'YYYY-MM-DD'), '')::text AS end_date, COALESCE(to_char(o.signed_on, 'YYYY-MM-DD'), '')::text AS signed_on,
       COALESCE(o.signed_ref, '')::text AS signed_ref,
       (op.application_id IS NOT NULL)::bool AS has_onboarding,
       COALESCE(op.bank_name, '')::text AS bank_name, COALESCE(op.bank_account_holder, '')::text AS bank_account_holder,
       op.sensitive_ciphertext, op.sensitive_nonce, op.key_version AS sensitive_key_version,
       COALESCE(op.uniform_size, '')::text AS uniform_size, COALESCE(op.shoe_size::text, '')::text AS shoe_size,
       COALESCE(op.emergency_name, '')::text AS emergency_name, COALESCE(op.emergency_relation, '')::text AS emergency_relation,
       COALESCE(op.emergency_phone, '')::text AS emergency_phone,
       COALESCE(to_char((SELECT max(th.created_at) FROM transition_history th WHERE th.application_id = a.id AND th.to_status = 'hired')
                        AT TIME ZONE org.timezone, 'YYYY-MM-DD'), '')::text AS hired_on,
       COALESCE((SELECT fe.employee_no FROM former_employees fe
                 WHERE fe.org_id = a.org_id AND fe.nik_blind_index = ci.nik_blind_index AND fe.blind_key_version = ci.blind_key_version
                   AND fe.archived_at IS NULL LIMIT 1), '')::text AS previous_employee_no,
       (SELECT count(*) FROM onboarding_tasks t WHERE t.application_id = a.id AND t.required AND t.done_at IS NULL)::bigint AS open_required_tasks
FROM job_applications a
JOIN job_openings j ON j.id = a.job_id
JOIN units un ON un.id = j.unit_id
JOIN locations l ON l.id = j.location_id
LEFT JOIN requisitions r ON r.org_id = j.org_id AND r.id = j.requisition_id
JOIN users c ON c.id = a.candidate_user_id
JOIN organizations org ON org.id = a.org_id
LEFT JOIN candidate_profiles cp ON cp.user_id = a.candidate_user_id
LEFT JOIN candidate_identities ci ON ci.user_id = a.candidate_user_id
LEFT JOIN LATERAL (
    SELECT e.level, e.institution, e.major FROM education e WHERE e.user_id = a.candidate_user_id
    ORDER BY CASE e.level WHEN 'S3' THEN 8 WHEN 'S2' THEN 7 WHEN 'S1' THEN 6 WHEN 'D4' THEN 6 WHEN 'D3' THEN 5
                          WHEN 'SMK' THEN 4 WHEN 'SMA' THEN 4 ELSE 1 END DESC, e.end_year DESC NULLS LAST
    LIMIT 1
) ed ON true
LEFT JOIN LATERAL (
    SELECT * FROM offers x WHERE x.application_id = a.id AND x.status = 'signed' ORDER BY x.signed_recorded_at DESC LIMIT 1
) o ON true
LEFT JOIN onboarding_profiles op ON op.application_id = a.id
WHERE a.id = $1;

-- name: ListHRISReady :many
-- Lamaran hired tanpa item aktif (antre/sudah pindah), dalam scope. Item gagal/batal boleh dimigrasi ulang.
SELECT a.id AS application_id, a.unit_id, a.job_id, j.title AS job_title, j.track, un.code AS unit_code,
       COALESCE(cp.full_name, '')::text AS full_name, COALESCE(ci.nik_last4, '')::text AS nik_last4,
       COALESCE((SELECT max(th.created_at) FROM transition_history th WHERE th.application_id = a.id AND th.to_status = 'hired'), a.updated_at)::timestamptz AS hired_at,
       COALESCE((SELECT x.status FROM hris_items x WHERE x.application_id = a.id ORDER BY x.created_at DESC LIMIT 1), '')::text AS last_item_status
FROM job_applications a
JOIN job_openings j ON j.id = a.job_id
JOIN units un ON un.id = j.unit_id
LEFT JOIN candidate_profiles cp ON cp.user_id = a.candidate_user_id
LEFT JOIN candidate_identities ci ON ci.user_id = a.candidate_user_id
WHERE a.org_id = @org_id AND a.status = 'hired'
  AND NOT EXISTS (SELECT 1 FROM hris_items x WHERE x.application_id = a.id AND x.status IN ('queued', 'migrated'))
  AND (@org_wide::bool OR a.unit_id = ANY(@unit_ids::uuid[]) OR a.job_id = ANY(@job_ids::uuid[]))
ORDER BY hired_at DESC
LIMIT 500;

-- name: CandidateMigratedElsewhere :one
-- Kandidat (NIK yang sama) sudah punya item aktif di lamaran lain: cegah karyawan ganda di HRIS.
SELECT COALESCE((SELECT b.number FROM hris_items x JOIN hris_batches b ON b.id = x.batch_id
                 JOIN job_applications o ON o.id = x.application_id
                 WHERE o.candidate_user_id = @candidate_user_id AND x.application_id <> @application_id
                   AND x.status IN ('queued', 'migrated') LIMIT 1), '')::text;

-- name: ListHRISBatches :many
SELECT b.id, b.number, b.status, b.note, b.mapping_version, b.created_by, b.decided_by, b.decided_at, b.decision_note,
       b.closed_at, b.version, b.created_at, cu.display_name AS created_by_name, du.display_name AS decided_by_name,
       count(x.id)::bigint AS total,
       count(x.id) FILTER (WHERE x.status = 'queued')::bigint AS queued,
       count(x.id) FILTER (WHERE x.status = 'migrated')::bigint AS migrated,
       count(x.id) FILTER (WHERE x.status = 'failed')::bigint AS failed,
       count(x.id) FILTER (WHERE x.status = 'cancelled')::bigint AS cancelled,
       array_agg(DISTINCT a.unit_id)::uuid[] AS unit_ids
FROM hris_batches b
JOIN users cu ON cu.id = b.created_by
LEFT JOIN users du ON du.id = b.decided_by
JOIN hris_items x ON x.batch_id = b.id
JOIN job_applications a ON a.id = x.application_id
WHERE b.org_id = @org_id
GROUP BY b.id, cu.display_name, du.display_name
ORDER BY b.created_at DESC
LIMIT 200;

-- name: GetHRISBatch :one
SELECT b.*, cu.display_name AS created_by_name, du.display_name AS decided_by_name
FROM hris_batches b JOIN users cu ON cu.id = b.created_by LEFT JOIN users du ON du.id = b.decided_by
WHERE b.id = $1;

-- name: LockHRISBatch :one
SELECT * FROM hris_batches WHERE id = $1 FOR UPDATE;

-- name: ListHRISBatchItems :many
SELECT x.*, a.unit_id, a.job_id, a.candidate_user_id, j.title AS job_title, COALESCE(cp.full_name, '')::text AS full_name,
       COALESCE(ci.nik_last4, '')::text AS nik_last4, ru.display_name AS result_by_name, ic.name AS result_client_name
FROM hris_items x
JOIN job_applications a ON a.id = x.application_id
JOIN job_openings j ON j.id = a.job_id
LEFT JOIN candidate_profiles cp ON cp.user_id = a.candidate_user_id
LEFT JOIN candidate_identities ci ON ci.user_id = a.candidate_user_id
LEFT JOIN users ru ON ru.id = x.result_by
LEFT JOIN integration_clients ic ON ic.id = x.result_client
WHERE x.batch_id = $1
ORDER BY x.created_at, x.id;

-- name: DecideHRISBatch :one
UPDATE hris_batches SET status = @status, decided_by = @decided_by, decided_at = now(), decision_note = @decision_note,
       version = version + 1, updated_at = now()
WHERE id = @id AND version = @expected_version AND status = 'pending_approval'
RETURNING *;

-- name: CancelQueuedItemsOfBatch :exec
-- Batch ditolak: item antre dibatalkan sehingga lamarannya dapat dimasukkan ke batch lain.
UPDATE hris_items SET status = 'cancelled', cancel_reason = @reason, cancelled_by = @cancelled_by, cancelled_at = now(),
       version = version + 1
WHERE batch_id = @batch_id AND status = 'queued';

-- name: CloseHRISBatchIfDone :exec
-- Batch disetujui tertutup otomatis begitu tidak ada item antre.
UPDATE hris_batches SET status = 'closed', closed_at = now(), version = version + 1, updated_at = now()
WHERE hris_batches.id = @id AND hris_batches.status = 'approved'
  AND NOT EXISTS (SELECT 1 FROM hris_items x WHERE x.batch_id = hris_batches.id AND x.status = 'queued');

-- name: LockHRISItem :one
SELECT * FROM hris_items WHERE id = $1 FOR UPDATE;

-- name: EmployeeIDTaken :one
SELECT EXISTS (SELECT 1 FROM hris_items h WHERE h.org_id = @org_id AND lower(h.employee_id) = lower(@employee_id) AND h.status = 'migrated' AND h.id <> @item_id::uuid)::bool;

-- name: SetHRISItemResult :one
UPDATE hris_items SET status = @status, employee_id = @employee_id, message = @message, result_source = @result_source,
       result_by = sqlc.narg(result_by), result_client = sqlc.narg(result_client), result_at = now(), version = version + 1
WHERE id = @id
RETURNING *;

-- name: CancelHRISItem :one
UPDATE hris_items SET status = 'cancelled', cancel_reason = @reason, cancelled_by = @cancelled_by, cancelled_at = now(),
       version = version + 1
WHERE id = @id AND version = @expected_version AND status = 'migrated'
RETURNING *;

-- name: HRISActiveForApplication :one
-- Item aktif lamaran (antre atau sudah pindah): data karyawan dikunci selama ada.
SELECT EXISTS (SELECT 1 FROM hris_items WHERE application_id = $1 AND status IN ('queued', 'migrated'))::bool;

-- name: HRISSummaryForApplication :one
SELECT x.id, x.status, x.employee_id, x.result_at, b.number AS batch_number, b.status AS batch_status, b.id AS batch_id
FROM hris_items x JOIN hris_batches b ON b.id = x.batch_id
WHERE x.application_id = $1
ORDER BY x.created_at DESC
LIMIT 1;

-- name: ListPullableHRISItems :many
-- Item antre dari batch yang sudah disetujui, untuk API tarik HRIS.
SELECT x.id, x.application_id, b.id AS batch_id, b.number AS batch_number, b.mapping
FROM hris_items x JOIN hris_batches b ON b.id = x.batch_id
WHERE x.org_id = @org_id AND x.status = 'queued' AND b.status = 'approved'
ORDER BY x.created_at, x.id
LIMIT 500;

-- name: InsertIntegrationClient :one
INSERT INTO integration_clients (org_id, name, token_hash, token_hint, created_by)
VALUES (@org_id, @name, @token_hash, @token_hint, @created_by)
RETURNING *;

-- name: ListIntegrationClients :many
SELECT ic.id, ic.name, ic.token_hint, ic.created_at, ic.last_used_at, ic.revoked_at,
       cu.display_name AS created_by_name, ru.display_name AS revoked_by_name
FROM integration_clients ic JOIN users cu ON cu.id = ic.created_by LEFT JOIN users ru ON ru.id = ic.revoked_by
WHERE ic.org_id = @org_id AND ic.purpose = @purpose
ORDER BY ic.revoked_at IS NOT NULL, ic.created_at DESC;

-- name: RevokeIntegrationClient :one
UPDATE integration_clients SET revoked_at = now(), revoked_by = @revoked_by
WHERE id = @id AND org_id = @org_id AND revoked_at IS NULL
RETURNING *;

-- name: IntegrationClientByHash :one
SELECT * FROM integration_clients WHERE token_hash = $1 AND revoked_at IS NULL;

-- name: TouchIntegrationClient :exec
-- Dicatat paling sering per menit agar tarikan beruntun tidak menulis tiap request.
UPDATE integration_clients SET last_used_at = now()
WHERE id = $1 AND (last_used_at IS NULL OR last_used_at < now() - interval '1 minute');
