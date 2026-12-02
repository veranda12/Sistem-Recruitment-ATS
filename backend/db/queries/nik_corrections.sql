-- Koreksi NIK berapproval (pekerjaan 2-10 bagian b).

-- name: InsertNikCorrection :one
INSERT INTO nik_corrections (org_id, user_id, application_id, unit_id, old_last4, new_last4, new_nik_ciphertext, new_nik_nonce,
    new_key_version, new_blind_index, new_blind_key_version, reason, evidence_note, requested_by)
VALUES (@org_id, @user_id, @application_id, @unit_id, @old_last4, @new_last4, @new_nik_ciphertext, @new_nik_nonce,
    @new_key_version, @new_blind_index, @new_blind_key_version, @reason, @evidence_note, @requested_by)
ON CONFLICT (user_id) WHERE status = 'pending' DO NOTHING
RETURNING *;

-- name: LockNikCorrection :one
SELECT c.*, a.job_id FROM nik_corrections c LEFT JOIN job_applications a ON a.id = c.application_id
WHERE c.id = @id AND c.org_id = @org_id
FOR UPDATE OF c;

-- name: ListNikCorrectionsByUser :many
SELECT c.id, c.application_id, c.old_last4, c.new_last4, c.reason, c.evidence_note, c.status, c.decision_note, c.decided_at,
       c.reconciliation, c.version, c.created_at, c.requested_by, rq.display_name AS requested_by_name,
       dc.display_name AS decided_by_name
FROM nik_corrections c
JOIN users rq ON rq.id = c.requested_by
LEFT JOIN users dc ON dc.id = c.decided_by
WHERE c.user_id = @user_id
ORDER BY c.created_at DESC;

-- name: ListPendingNikCorrections :many
SELECT c.id, c.application_id, c.unit_id, a.job_id, c.old_last4, c.new_last4, c.reason, c.evidence_note, c.version,
       c.created_at, c.requested_by, rq.display_name AS requested_by_name, cp.full_name AS candidate_name,
       COALESCE(j.title, '')::text AS job_title, COALESCE(u.name, '')::text AS unit_name
FROM nik_corrections c
LEFT JOIN job_applications a ON a.id = c.application_id
LEFT JOIN job_openings j ON j.id = a.job_id
LEFT JOIN units u ON u.id = c.unit_id
JOIN users rq ON rq.id = c.requested_by
JOIN candidate_profiles cp ON cp.user_id = c.user_id
WHERE c.org_id = @org_id AND c.status = 'pending'
  AND (@org_wide::bool OR c.unit_id = ANY(@unit_ids::uuid[]) OR a.job_id = ANY(@job_ids::uuid[]))
ORDER BY c.created_at;

-- name: CloseNikCorrection :one
UPDATE nik_corrections
SET status = @status, decided_by = sqlc.narg(decided_by), decision_note = @decision_note,
    decided_at = CASE WHEN @status::text IN ('approved', 'rejected') THEN now() END,
    reconciliation = @reconciliation, new_nik_ciphertext = NULL, new_nik_nonce = NULL, new_key_version = NULL,
    new_blind_index = NULL, new_blind_key_version = NULL, version = version + 1, updated_at = now()
WHERE id = @id AND status = 'pending'
RETURNING *;

-- name: LockCandidateIdentity :one
SELECT * FROM candidate_identities WHERE user_id = @user_id FOR UPDATE;

-- name: IdentityOwnerByBlindIndex :one
SELECT user_id FROM candidate_identities WHERE org_id = @org_id AND nik_blind_index = @nik_blind_index;

-- name: UpdateCandidateIdentityNik :exec
UPDATE candidate_identities
SET nik_ciphertext = @nik_ciphertext, nik_nonce = @nik_nonce, key_version = @key_version, nik_blind_index = @nik_blind_index,
    blind_key_version = @blind_key_version, nik_last4 = @nik_last4, verification = 'verified', updated_at = now()
WHERE user_id = @user_id;

-- name: ResolveIdentityClaims :execrows
UPDATE identity_claims SET status = 'resolved', resolved_by = @resolved_by, resolved_at = now(),
       note = left(note || ' | diselesaikan lewat koreksi NIK', 1000)
WHERE claimant_user_id = @user_id AND status = 'open';

-- name: ListActiveApplicationsWithoutReview :many
SELECT sqlc.embed(a), j.track
FROM job_applications a
JOIN job_openings j ON j.id = a.job_id
WHERE a.candidate_user_id = @candidate_user_id AND a.status = 'active'
  AND NOT EXISTS (SELECT 1 FROM history_reviews r WHERE r.application_id = a.id)
ORDER BY a.applied_at;
