-- name: CreateRequisition :one
INSERT INTO requisitions (org_id, unit_id, location_id, title, headcount, employment_type, justification, requested_by, hiring_manager_id,
                          track, line, target_join_date, reason_category, contract_months, job_description, qualifications)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
RETURNING *;

-- name: ListRequisitions :many
-- Scope unit/organisasi dari requisitions.read, ditambah requisition milik sendiri (pemohon atau hiring manager).
-- unit_code opsional dicocokkan lewat join ke units (ID unit). Filter ini hanya mempersempit hasil di dalam scope.
SELECT r.*, u.name AS unit_name, l.name AS location_name, rq.display_name AS requested_by_name, hm.display_name AS hiring_manager_name
FROM requisitions r
JOIN units u ON u.id = r.unit_id
JOIN locations l ON l.id = r.location_id
JOIN users rq ON rq.id = r.requested_by
LEFT JOIN users hm ON hm.id = r.hiring_manager_id
WHERE r.org_id = @org_id
  AND (@org_wide::bool OR r.unit_id = ANY(@unit_ids::uuid[]) OR r.requested_by = @user_id OR r.hiring_manager_id = @user_id)
  AND (sqlc.narg(unit_code)::text IS NULL OR u.code = sqlc.narg(unit_code))
ORDER BY r.created_at DESC
LIMIT 200;

-- name: LockRequisition :one
SELECT * FROM requisitions WHERE id = $1 FOR UPDATE;

-- name: SetRequisitionStatus :one
UPDATE requisitions SET status = @status, decided_by = CASE WHEN @status IN ('approved', 'rejected') THEN sqlc.narg(decided_by) ELSE decided_by END,
       decided_at = CASE WHEN @status IN ('approved', 'rejected') THEN now() ELSE decided_at END,
       decided_on_behalf_of = CASE WHEN @status IN ('approved', 'rejected') THEN sqlc.narg(decided_on_behalf_of)::uuid ELSE decided_on_behalf_of END,
       submitted_at = CASE WHEN @status = 'submitted' THEN now() ELSE submitted_at END,
       approval_levels = CASE WHEN @status = 'submitted' THEN sqlc.arg(approval_levels)::smallint ELSE approval_levels END,
       approval_level = CASE WHEN @status = 'submitted' THEN 1 ELSE approval_level END,
       level_entered_at = CASE WHEN @status = 'submitted' THEN now() ELSE level_entered_at END,
       decision_note = @note, version = version + 1, updated_at = now()
WHERE id = @id AND version = @expected_version
RETURNING *;

-- name: AdvanceRequisitionLevel :one
-- Level sebelumnya disetujui; PTK tetap submitted dan SLA level berikutnya dihitung sejak sekarang.
UPDATE requisitions SET approval_level = approval_level + 1, level_entered_at = now(), version = version + 1, updated_at = now()
WHERE id = @id AND version = @expected_version AND status = 'submitted' AND approval_level < approval_levels
RETURNING *;

-- name: InsertRequisitionApproval :exec
INSERT INTO requisition_approvals (org_id, requisition_id, amendment_id, level, decision, decided_by, decided_on_behalf_of, note)
VALUES (@org_id, @requisition_id, sqlc.narg(amendment_id), @level, @decision, @decided_by, sqlc.narg(decided_on_behalf_of), @note);

-- name: ListRequisitionApprovals :many
SELECT a.id, a.amendment_id, a.level, a.decision, a.note, a.created_at, a.decided_by, u.display_name AS decided_by_name,
       ob.display_name AS on_behalf_of_name
FROM requisition_approvals a
JOIN users u ON u.id = a.decided_by
LEFT JOIN users ob ON ob.id = a.decided_on_behalf_of
WHERE a.requisition_id = $1
ORDER BY a.id;

-- name: InsertAmendment :one
INSERT INTO requisition_amendments (org_id, requisition_id, headcount_from, headcount_to, reason, requested_by, approval_levels)
VALUES (@org_id, @requisition_id, @headcount_from, @headcount_to, @reason, @requested_by, @approval_levels)
RETURNING *;

-- name: LockAmendment :one
SELECT * FROM requisition_amendments WHERE id = $1 FOR UPDATE;

-- name: AdvanceAmendmentLevel :one
UPDATE requisition_amendments SET approval_level = approval_level + 1, level_entered_at = now(), version = version + 1, updated_at = now()
WHERE id = @id AND version = @expected_version AND status = 'submitted' AND approval_level < approval_levels
RETURNING *;

-- name: FinishAmendment :one
UPDATE requisition_amendments SET status = @status, decided_at = now(), version = version + 1, updated_at = now()
WHERE id = @id AND version = @expected_version AND status = 'submitted'
RETURNING *;

-- name: ListAmendments :many
SELECT m.id, m.headcount_from, m.headcount_to, m.reason, m.status, m.approval_level, m.approval_levels, m.version,
       m.requested_by, m.created_at, m.decided_at, rq.display_name AS requested_by_name
FROM requisition_amendments m
JOIN users rq ON rq.id = m.requested_by
WHERE m.requisition_id = $1
ORDER BY m.created_at DESC;

-- name: SetRequisitionHeadcount :one
-- Amandemen disetujui: headcount naik dan versi PTK naik (tampilan lama yang basi ditolak).
UPDATE requisitions SET headcount = @headcount, version = version + 1, updated_at = now()
WHERE id = @id AND status = 'approved'
RETURNING *;

-- name: GetRequisition :one
SELECT * FROM requisitions WHERE id = $1;
