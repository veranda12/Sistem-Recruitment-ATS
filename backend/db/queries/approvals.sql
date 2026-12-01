-- Pekerjaan 2-3: delegasi approval, SLA, antrean persetujuan (migrasi 0030).

-- name: ListDelegatedGrants :many
-- Grant milik pemberi delegasi yang aktif untuk penerima: hanya izin approval dan izin baca pasangannya, hanya dari
-- penugasan milik pemberi sendiri (tanpa delegasi berantai), pemberi harus aktif. Delegasi berunit mempersempit grant
-- organisasi ke unit itu (dilakukan di auth.loadGrants) dan membuang grant unit/lowongan di luar unit tersebut. Jam = jam database.
SELECT d.delegator_user_id, dr.display_name AS delegator_name, rp.permission_key, r.key AS role_key,
       a.unit_id, a.job_id, d.unit_id AS delegation_unit_id
FROM approval_delegations d
JOIN users dr ON dr.id = d.delegator_user_id AND dr.status = 'active'
JOIN scoped_role_assignments a ON a.user_id = d.delegator_user_id AND a.revoked_at IS NULL
JOIN roles r ON r.id = a.role_id
JOIN role_permissions rp ON rp.role_id = r.id
LEFT JOIN job_openings j ON j.id = a.job_id
WHERE d.delegate_user_id = $1
  AND d.revoked_at IS NULL AND d.starts_at <= now() AND now() < d.ends_at
  AND ((d.scope_kind IN ('all', 'application') AND rp.permission_key IN ('approvals.decide', 'applications.read'))
    OR (d.scope_kind IN ('all', 'requisition') AND rp.permission_key IN ('requisitions.approve', 'requisitions.approve_mgmt', 'requisitions.read'))
    OR (d.scope_kind IN ('all', 'history_review') AND rp.permission_key IN ('history.review', 'history.review_restricted', 'applications.read')))
  AND (d.unit_id IS NULL
    OR (a.job_id IS NULL AND (a.unit_id IS NULL OR a.unit_id = d.unit_id))
    OR (a.job_id IS NOT NULL AND j.unit_id = d.unit_id));

-- name: InsertDelegation :one
INSERT INTO approval_delegations (org_id, delegator_user_id, delegate_user_id, scope_kind, unit_id, starts_at, ends_at, reason, created_by)
VALUES (@org_id, @delegator_user_id, @delegate_user_id, @scope_kind, sqlc.narg(unit_id), @starts_at, @ends_at, @reason, @created_by)
RETURNING *;

-- name: LockDelegation :one
SELECT * FROM approval_delegations WHERE id = $1 AND org_id = $2 FOR UPDATE;

-- name: RevokeDelegation :one
UPDATE approval_delegations SET revoked_at = now(), revoked_by = @revoked_by, revoke_reason = @reason
WHERE id = @id AND revoked_at IS NULL
RETURNING *;

-- name: ListDelegations :many
-- all=true untuk pengelola delegasi berlingkup organisasi; selain itu delegasi tempat user menjadi pemberi, penerima,
-- atau pembuat.
-- db_now dipakai menghitung status (terjadwal/aktif/berakhir) dengan jam yang sama.
SELECT d.*, dr.display_name AS delegator_name, de.display_name AS delegate_name, cb.display_name AS created_by_name,
       un.name AS unit_name, un.code AS unit_code, now()::timestamptz AS db_now
FROM approval_delegations d
JOIN users dr ON dr.id = d.delegator_user_id
JOIN users de ON de.id = d.delegate_user_id
JOIN users cb ON cb.id = d.created_by
LEFT JOIN units un ON un.id = d.unit_id
WHERE d.org_id = @org_id AND (@all_rows::bool OR d.delegator_user_id = @user_id OR d.delegate_user_id = @user_id OR d.created_by = @user_id)
ORDER BY d.created_at DESC
LIMIT 200;

-- name: HasOwnApprovalGrant :one
-- Pemberi delegasi harus memegang sendiri izin yang didelegasikan (sesuai jenis dan unit) saat delegasi dibuat.
SELECT EXISTS (
    SELECT 1 FROM scoped_role_assignments a
    JOIN role_permissions rp ON rp.role_id = a.role_id
    LEFT JOIN job_openings j ON j.id = a.job_id
    WHERE a.user_id = @user_id AND a.revoked_at IS NULL
      AND ((@scope_kind::text IN ('all', 'application') AND rp.permission_key = 'approvals.decide')
        OR (@scope_kind::text IN ('all', 'requisition') AND rp.permission_key IN ('requisitions.approve', 'requisitions.approve_mgmt'))
        OR (@scope_kind::text IN ('all', 'history_review') AND rp.permission_key IN ('history.review', 'history.review_restricted')))
      AND (sqlc.narg(unit_id)::uuid IS NULL
        OR (a.job_id IS NULL AND (a.unit_id IS NULL OR a.unit_id = sqlc.narg(unit_id)))
        OR (a.job_id IS NOT NULL AND j.unit_id = sqlc.narg(unit_id)))
)::bool;

-- name: DueApplicationApprovals :many
-- Lamaran aktif di tahap approval yang sudah lewat SLA dan belum tercatat breach-nya untuk entri tahap ini.
-- Entri tahap = baris transition_history terakhir ke tahap itu (sama dengan LastStageEntrySeq di engine). SLA dari
-- approval.slaHours versi workflow yang dipin lamaran, bawaan default_hours.
SELECT a.id, a.unit_id, a.job_id, a.stage_key, t.id AS entry_ref, t.created_at AS entered_at, sla.hours::int AS sla_hours
FROM job_applications a
JOIN workflow_stages s ON s.workflow_version_id = a.workflow_version_id AND s.key = a.stage_key AND s.type = 'approval'
JOIN workflow_versions wv ON wv.id = a.workflow_version_id
CROSS JOIN LATERAL (SELECT th.id, th.created_at FROM transition_history th
                    WHERE th.application_id = a.id AND th.to_stage = a.stage_key ORDER BY th.id DESC LIMIT 1) t
CROSS JOIN LATERAL (SELECT coalesce((jsonb_path_query_first(wv.definition, '$.stages[*] ? (@.key == $k).approval.slaHours',
                    jsonb_build_object('k', a.stage_key)))::text::int, @default_hours::int) AS hours) sla
WHERE a.org_id = @org_id AND a.status = 'active'
  AND t.created_at + make_interval(hours => sla.hours) <= @as_of::timestamptz
  AND NOT EXISTS (SELECT 1 FROM approval_sla_breaches b
                  WHERE b.subject_type = 'application' AND b.subject_id = a.id AND b.entry_ref = t.id)
ORDER BY t.created_at
LIMIT @lim::int;

-- name: DueRequisitions :many
-- PTK diajukan yang lewat SLA di level yang sedang berjalan (pekerjaan 2-4: SLA dihitung sejak masuk level itu).
-- entered_at = level_entered_at, atau submitted_at untuk PTK yang diajukan binary lama. entry_ref = detik epoch entered_at.
SELECT r.id, r.unit_id, r.title, r.number, r.requested_by, r.approval_level,
       coalesce(r.level_entered_at, r.submitted_at)::timestamptz AS entered_at,
       extract(epoch FROM coalesce(r.level_entered_at, r.submitted_at))::bigint AS entry_ref
FROM requisitions r
WHERE r.org_id = @org_id AND r.status = 'submitted' AND coalesce(r.level_entered_at, r.submitted_at) IS NOT NULL
  AND coalesce(r.level_entered_at, r.submitted_at) + make_interval(hours => @sla_hours::int) <= @as_of::timestamptz
  AND NOT EXISTS (SELECT 1 FROM approval_sla_breaches b
                  WHERE b.subject_type = 'requisition' AND b.subject_id = r.id
                    AND b.entry_ref = extract(epoch FROM coalesce(r.level_entered_at, r.submitted_at))::bigint)
ORDER BY entered_at
LIMIT @lim::int;

-- name: DueAmendments :many
-- Amandemen headcount yang lewat SLA di level berjalan; SLA sama dengan PTK.
SELECT m.id, r.unit_id, r.title, r.number, m.requested_by, m.approval_level, m.level_entered_at AS entered_at,
       extract(epoch FROM m.level_entered_at)::bigint AS entry_ref
FROM requisition_amendments m
JOIN requisitions r ON r.id = m.requisition_id
WHERE m.org_id = @org_id AND m.status = 'submitted'
  AND m.level_entered_at + make_interval(hours => @sla_hours::int) <= @as_of::timestamptz
  AND NOT EXISTS (SELECT 1 FROM approval_sla_breaches b
                  WHERE b.subject_type = 'requisition_amendment' AND b.subject_id = m.id
                    AND b.entry_ref = extract(epoch FROM m.level_entered_at)::bigint)
ORDER BY m.level_entered_at
LIMIT @lim::int;

-- name: InsertSLABreach :one
INSERT INTO approval_sla_breaches (org_id, subject_type, subject_id, entry_ref, unit_id, due_at, sla_hours)
VALUES (@org_id, @subject_type, @subject_id, @entry_ref, @unit_id, @due_at, @sla_hours)
ON CONFLICT (subject_type, subject_id, entry_ref) DO NOTHING
RETURNING id;

-- name: ListUsersWithPermission :many
-- Staf aktif yang memegang perm pada resource (unit, lowongan opsional) lewat penugasan sendiri; roles opsional
-- membatasi peran. Aturan scope sama dengan auth.Principal.Can: grant lowongan hanya cocok dengan lowongan itu.
SELECT DISTINCT u.id, u.email, u.display_name
FROM scoped_role_assignments a
JOIN roles r ON r.id = a.role_id
JOIN role_permissions rp ON rp.role_id = r.id AND rp.permission_key = @perm
JOIN users u ON u.id = a.user_id AND u.status = 'active' AND u.kind = 'staff'
WHERE a.org_id = @org_id AND a.revoked_at IS NULL
  AND (sqlc.narg(roles)::text[] IS NULL OR r.key = ANY(sqlc.narg(roles)::text[]))
  AND ((a.job_id IS NOT NULL AND a.job_id = sqlc.narg(job_id)::uuid)
    OR (a.job_id IS NULL AND (a.unit_id IS NULL OR a.unit_id = @unit_id)))
ORDER BY u.display_name;

-- name: ListActiveDelegates :many
-- Penerima delegasi aktif dari para pemberi (untuk tembusan pengingat SLA).
SELECT DISTINCT u.id, u.email, u.display_name
FROM approval_delegations d
JOIN users u ON u.id = d.delegate_user_id AND u.status = 'active'
WHERE d.delegator_user_id = ANY(@delegators::uuid[])
  AND d.scope_kind IN ('all', @scope_kind::text)
  AND (d.unit_id IS NULL OR d.unit_id = @unit_id)
  AND d.revoked_at IS NULL AND d.starts_at <= now() AND now() < d.ends_at;

-- name: ListPendingApprovalApplications :many
-- Bahan antrean: lamaran aktif di tahap approval dalam scope. Penyaringan peran dilakukan di Go (Principal.RolesFor).
-- principals = orang yang sudah memutus (diwakili) dan actors = pelaku, keduanya untuk entri tahap saat ini.
SELECT a.id, a.version, a.unit_id, a.job_id, a.stage_key, s.name AS stage_name, j.title AS job_title, un.name AS unit_name,
       c.display_name AS candidate_name, t.id AS entry_ref, t.created_at AS entered_at, t.actor_user_id AS entered_by,
       sla.hours::int AS sla_hours, wv.definition AS workflow_definition,
       EXISTS (SELECT 1 FROM approval_sla_breaches b WHERE b.subject_type = 'application' AND b.subject_id = a.id AND b.entry_ref = t.id)::bool AS breached,
       ARRAY(SELECT coalesce(ap.on_behalf_of_user_id, ap.approver_user_id) FROM approvals ap
             WHERE ap.application_id = a.id AND ap.stage_key = a.stage_key AND ap.stage_entry_seq = t.id AND ap.invalidated_at IS NULL)::uuid[] AS principals,
       ARRAY(SELECT ap.approver_user_id FROM approvals ap
             WHERE ap.application_id = a.id AND ap.stage_key = a.stage_key AND ap.stage_entry_seq = t.id AND ap.invalidated_at IS NULL)::uuid[] AS actors
FROM job_applications a
JOIN job_openings j ON j.id = a.job_id
JOIN units un ON un.id = a.unit_id
JOIN users c ON c.id = a.candidate_user_id
JOIN workflow_stages s ON s.workflow_version_id = a.workflow_version_id AND s.key = a.stage_key AND s.type = 'approval'
JOIN workflow_versions wv ON wv.id = a.workflow_version_id
CROSS JOIN LATERAL (SELECT th.id, th.created_at, th.actor_user_id FROM transition_history th
                    WHERE th.application_id = a.id AND th.to_stage = a.stage_key ORDER BY th.id DESC LIMIT 1) t
CROSS JOIN LATERAL (SELECT coalesce((jsonb_path_query_first(wv.definition, '$.stages[*] ? (@.key == $k).approval.slaHours',
                    jsonb_build_object('k', a.stage_key)))::text::int, @default_hours::int) AS hours) sla
WHERE a.org_id = @org_id AND a.status = 'active'
  AND (@org_wide::bool OR a.unit_id = ANY(@unit_ids::uuid[]) OR a.job_id = ANY(@job_ids::uuid[]))
ORDER BY t.created_at
LIMIT 500;

-- name: ListPendingRequisitions :many
-- Bahan antrean: PTK diajukan dalam scope unit. sla_from = masuk level berjalan; NULL (diajukan sebelum migrasi 0030)
-- = tanpa SLA.
SELECT r.id, r.version, r.unit_id, r.title, r.number, r.headcount, r.requested_by, rq.display_name AS requested_by_name,
       un.name AS unit_name, r.approval_level, r.approval_levels,
       coalesce(r.level_entered_at, r.submitted_at) AS sla_from,
       coalesce(r.level_entered_at, r.submitted_at, r.updated_at)::timestamptz AS entered_at,
       EXISTS (SELECT 1 FROM approval_sla_breaches b WHERE b.subject_type = 'requisition' AND b.subject_id = r.id
               AND coalesce(r.level_entered_at, r.submitted_at) IS NOT NULL
               AND b.entry_ref = extract(epoch FROM coalesce(r.level_entered_at, r.submitted_at))::bigint)::bool AS breached
FROM requisitions r
JOIN users rq ON rq.id = r.requested_by
JOIN units un ON un.id = r.unit_id
WHERE r.org_id = @org_id AND r.status = 'submitted'
  AND (@org_wide::bool OR r.unit_id = ANY(@unit_ids::uuid[]))
ORDER BY entered_at
LIMIT 500;

-- name: ListPendingAmendments :many
SELECT m.id, m.version, m.requisition_id, r.unit_id, r.title, r.number, m.headcount_from, m.headcount_to, m.reason,
       m.requested_by, rq.display_name AS requested_by_name, un.name AS unit_name, m.approval_level, m.approval_levels,
       m.level_entered_at AS entered_at,
       EXISTS (SELECT 1 FROM approval_sla_breaches b WHERE b.subject_type = 'requisition_amendment' AND b.subject_id = m.id
               AND b.entry_ref = extract(epoch FROM m.level_entered_at)::bigint)::bool AS breached
FROM requisition_amendments m
JOIN requisitions r ON r.id = m.requisition_id
JOIN users rq ON rq.id = m.requested_by
JOIN units un ON un.id = r.unit_id
WHERE m.org_id = @org_id AND m.status = 'submitted'
  AND (@org_wide::bool OR r.unit_id = ANY(@unit_ids::uuid[]))
ORDER BY m.level_entered_at
LIMIT 500;
