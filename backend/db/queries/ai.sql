-- name: AttemptApplicationScope :one
-- Lamaran, unit, lowongan, dan track dari sebuah percobaan ujian (untuk pemeriksaan scope dan saklar AI per track).
SELECT a.id AS attempt_id, a.org_id, ep.application_id, ja.unit_id, ja.job_id, j.track, a.package_version_id
FROM exam_attempts a
JOIN exam_participants ep ON ep.id = a.participant_id
JOIN job_applications ja ON ja.id = ep.application_id
JOIN job_openings j ON j.id = ja.job_id
WHERE a.id = $1;

-- name: ApplicationBatteryResults :many
-- Hasil battery lamaran (untuk konteks interpretasi); komponen berisi kunci paket dan nilai saja.
SELECT br.score, br.passed, br.components, b.key AS battery_key, v.version_no
FROM battery_results br
JOIN battery_versions v ON v.id = br.battery_version_id
JOIN assessment_batteries b ON b.id = v.battery_id
WHERE br.application_id = $1
ORDER BY br.computed_at DESC
LIMIT 3;

-- name: InsertAIInterpretation :one
INSERT INTO ai_interpretations (org_id, attempt_id, input, prompt_version, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetAIInterpretation :one
SELECT * FROM ai_interpretations WHERE id = $1;

-- name: LockAIInterpretation :one
SELECT * FROM ai_interpretations WHERE id = $1 FOR UPDATE;

-- name: ListAIInterpretations :many
SELECT i.*, u.display_name AS created_by_name
FROM ai_interpretations i LEFT JOIN users u ON u.id = i.created_by
WHERE i.attempt_id = $1
ORDER BY i.created_at DESC
LIMIT 20;

-- name: HasPendingAIInterpretation :one
SELECT EXISTS (SELECT 1 FROM ai_interpretations WHERE attempt_id = $1 AND status = 'pending');

-- name: CompleteAIInterpretation :exec
UPDATE ai_interpretations SET status = 'done', narrative = $2, model = $3, completed_at = now() WHERE id = $1 AND status = 'pending';

-- name: FailAIInterpretation :exec
UPDATE ai_interpretations SET status = 'failed', error = $2, model = $3, completed_at = now() WHERE id = $1 AND status = 'pending';

-- name: InsertAIReview :exec
INSERT INTO ai_interpretation_reviews (org_id, interpretation_id, verdict, note, reviewer_id) VALUES ($1, $2, $3, $4, $5);

-- name: ListAIReviews :many
SELECT r.id, r.interpretation_id, r.verdict, r.note, r.created_at, u.display_name AS reviewer_name
FROM ai_interpretation_reviews r JOIN users u ON u.id = r.reviewer_id
WHERE r.interpretation_id = ANY(@ids::uuid[])
ORDER BY r.id;
