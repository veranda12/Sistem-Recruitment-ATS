-- Pekerjaan 2-10 bagian a: permintaan hak subjek data, consent log, pembekuan akun.

-- name: InsertDataSubjectRequest :one
-- Satu permintaan terbuka per jenis per kandidat (indeks unik parsial): bentrok = tidak ada baris.
INSERT INTO data_subject_requests (org_id, user_id, kind, detail, channel, verification_method, verification_note, created_by, due_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (user_id, kind) WHERE status IN ('submitted', 'in_progress') DO NOTHING
RETURNING *;

-- name: ListDataSubjectRequestsByUser :many
SELECT * FROM data_subject_requests WHERE user_id = $1 ORDER BY created_at DESC, id DESC LIMIT 100;

-- name: LockDataSubjectRequest :one
SELECT * FROM data_subject_requests WHERE id = $1 AND org_id = $2 FOR UPDATE;

-- name: ListDataSubjectRequestQueue :many
-- Antrean petugas: terbuka (urut tenggat) atau selesai 90 hari terakhir (terbaru dulu). Tanpa isi permintaan di daftar.
SELECT r.id, r.user_id, r.kind, r.channel, r.status, r.outcome, r.due_at, r.closed_at, r.created_at, r.version,
       u.display_name AS candidate_name, u.email AS candidate_email, h.display_name AS handler_name
FROM data_subject_requests r
JOIN users u ON u.id = r.user_id
LEFT JOIN users h ON h.id = r.handled_by
WHERE r.org_id = @org_id
  AND ((@open::boolean AND r.status IN ('submitted', 'in_progress'))
    OR (NOT @open::boolean AND r.status NOT IN ('submitted', 'in_progress') AND r.closed_at > now() - interval '90 days'))
ORDER BY CASE WHEN @open::boolean THEN r.due_at END ASC, r.closed_at DESC NULLS LAST, r.id
LIMIT 200;

-- name: StartDataSubjectRequest :one
UPDATE data_subject_requests SET status = 'in_progress', handled_by = $2, version = version + 1, updated_at = now()
WHERE id = $1 RETURNING *;

-- name: CloseDataSubjectRequest :one
UPDATE data_subject_requests SET status = $2, outcome = $3, response = $4, handled_by = $5, export_until = $6,
       closed_at = now(), version = version + 1, updated_at = now()
WHERE id = $1 RETURNING *;

-- name: CancelDataSubjectRequest :one
UPDATE data_subject_requests SET status = 'cancelled', closed_at = now(), version = version + 1, updated_at = now()
WHERE id = $1 AND user_id = $2 AND status = 'submitted' RETURNING *;

-- name: InsertConsentEvent :exec
INSERT INTO consent_events (user_id, purpose, granted, version, source) VALUES ($1, $2, $3, $4, $5);

-- name: ListConsentLog :many
-- Gabungan consent log dan riwayat talent pool (0020), terbaru dulu.
SELECT purpose, granted, version, source, created_at FROM (
    SELECT c.purpose, c.granted, c.version, c.source, c.created_at, c.id FROM consent_events c WHERE c.user_id = @user_id
    UNION ALL
    SELECT 'talent_pool'::text, t.opted_in, t.consent_version, t.source, t.created_at, t.id FROM talent_pool_consents t WHERE t.user_id = @user_id
) x ORDER BY created_at DESC, id DESC LIMIT 200;

-- name: FreezeCandidate :execrows
UPDATE users SET status = 'disabled', frozen_at = now(), frozen_reason = $3, version = version + 1, updated_at = now()
WHERE id = $1 AND org_id = $2 AND kind = 'candidate' AND anonymized_at IS NULL AND frozen_at IS NULL;

-- name: UnfreezeCandidate :execrows
UPDATE users SET status = 'active', frozen_at = NULL, frozen_reason = '', version = version + 1, updated_at = now()
WHERE id = $1 AND org_id = $2 AND kind = 'candidate' AND anonymized_at IS NULL AND frozen_at IS NOT NULL;
