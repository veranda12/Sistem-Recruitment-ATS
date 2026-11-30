-- name: CreateAnnouncement :one
INSERT INTO announcements (org_id, title, body, target_type, target_track, target_job_id, visible_from, visible_until, created_by, updated_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9)
RETURNING *;

-- name: LockAnnouncement :one
SELECT * FROM announcements WHERE id = $1 AND org_id = $2 FOR UPDATE;

-- name: UpdateAnnouncement :one
UPDATE announcements
SET title = $3, body = $4, target_type = $5, target_track = $6, target_job_id = $7, visible_from = $8, visible_until = $9,
    updated_by = $10, version = version + 1, updated_at = now()
WHERE id = $1 AND version = $2 AND status <> 'withdrawn'
RETURNING *;

-- name: PublishAnnouncement :one
UPDATE announcements SET status = 'published', published_at = now(), updated_by = $3, version = version + 1, updated_at = now()
WHERE id = $1 AND version = $2 AND status = 'draft'
RETURNING *;

-- name: WithdrawAnnouncement :one
UPDATE announcements
SET status = 'withdrawn', withdrawn_at = now(), withdraw_reason = $3, updated_by = $4, version = version + 1, updated_at = now()
WHERE id = $1 AND version = $2 AND status <> 'withdrawn'
RETURNING *;

-- name: ListStaffAnnouncements :many
SELECT a.*, j.title AS job_title, j.slug AS job_slug, j.unit_id AS job_unit_id, u.display_name AS updated_by_name
FROM announcements a
LEFT JOIN job_openings j ON j.id = a.target_job_id
JOIN users u ON u.id = a.updated_by
WHERE a.org_id = $1
ORDER BY CASE a.status WHEN 'published' THEN 0 WHEN 'draft' THEN 1 ELSE 2 END, a.visible_from DESC, a.created_at DESC
LIMIT 200;

-- Pengumuman portal: target 'all' dan 'track' yang terbit dan dalam periode tampil (jam database).
-- track NULL = semua track; diisi = 'all' ditambah track itu saja.
-- name: ListPublicAnnouncements :many
SELECT id, title, body, target_type, target_track, visible_from, visible_until, published_at
FROM announcements
WHERE org_id = $1 AND status = 'published' AND visible_from <= now() AND (visible_until IS NULL OR visible_until > now())
  AND (target_type = 'all' OR (target_type = 'track' AND (sqlc.narg(track)::text IS NULL OR target_track = sqlc.narg(track)::text)))
ORDER BY visible_from DESC, id DESC
LIMIT 20;

-- name: ListJobAnnouncements :many
SELECT id, title, body, visible_from, visible_until, published_at
FROM announcements
WHERE org_id = $1 AND target_job_id = $2 AND status = 'published' AND visible_from <= now() AND (visible_until IS NULL OR visible_until > now())
ORDER BY visible_from DESC, id DESC
LIMIT 20;

-- Pengumuman untuk lowongan yang pernah dilamar kandidat (apa pun status lamarannya).
-- name: ListCandidateAnnouncements :many
SELECT a.id, a.title, a.body, a.visible_from, a.visible_until, a.published_at, j.title AS job_title, j.slug AS job_slug
FROM announcements a
JOIN job_openings j ON j.id = a.target_job_id
WHERE a.org_id = $1 AND a.status = 'published' AND a.visible_from <= now() AND (a.visible_until IS NULL OR a.visible_until > now())
  AND EXISTS (SELECT 1 FROM job_applications ja WHERE ja.job_id = a.target_job_id AND ja.candidate_user_id = $2)
ORDER BY a.visible_from DESC, a.id DESC
LIMIT 50;

-- name: LockUserForConsent :one
SELECT id FROM users WHERE id = $1 FOR UPDATE;

-- name: LatestTalentPoolConsent :one
SELECT * FROM talent_pool_consents WHERE user_id = $1 ORDER BY id DESC LIMIT 1;

-- name: InsertTalentPoolConsent :one
INSERT INTO talent_pool_consents (user_id, opted_in, consent_version, source) VALUES ($1, $2, $3, $4) RETURNING *;
