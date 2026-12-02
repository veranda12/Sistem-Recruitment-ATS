-- name: CreateBattery :one
INSERT INTO assessment_batteries (org_id, key, name, track) VALUES ($1, $2, $3, $4) RETURNING *;

-- name: GetBatteryByKey :one
SELECT * FROM assessment_batteries WHERE org_id = $1 AND key = $2;

-- name: LockBattery :one
SELECT * FROM assessment_batteries WHERE id = $1 FOR UPDATE;

-- name: NextBatteryVersionNo :one
SELECT coalesce(max(version_no), 0)::int + 1 FROM battery_versions WHERE battery_id = $1;

-- name: InsertBatteryVersion :one
INSERT INTO battery_versions (org_id, battery_id, version_no, components, pass_score, published_by)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: ListBatteries :many
SELECT b.*, v.id AS version_id, v.version_no, v.components, v.pass_score, v.published_at
FROM assessment_batteries b
LEFT JOIN battery_versions v ON v.battery_id = b.id AND v.version_no = (SELECT max(x.version_no) FROM battery_versions x WHERE x.battery_id = b.id)
WHERE b.org_id = $1
ORDER BY b.name;

-- name: LatestBatteryVersions :many
-- Versi terbaru setiap battery organisasi; penyaringan per kunci paket dilakukan di Go.
SELECT DISTINCT ON (v.battery_id) v.*, b.key AS battery_key
FROM battery_versions v JOIN assessment_batteries b ON b.id = v.battery_id
WHERE b.org_id = $1
ORDER BY v.battery_id, v.version_no DESC;

-- name: ApplicationReleasedResults :many
-- Hasil subtes yang sudah dirilis untuk satu lamaran, terbaru dulu (satu paket bisa dikerjakan ulang di jadwal lain).
SELECT r.attempt_id, r.score, r.review_required, r.manual_score, r.updated_at, p.key AS package_key
FROM exam_results r
JOIN exam_attempts a ON a.id = r.attempt_id
JOIN exam_packages p ON p.id = (SELECT v.package_id FROM exam_package_versions v WHERE v.id = a.package_version_id)
WHERE r.application_id = $1 AND r.status = 'released'
ORDER BY r.updated_at DESC;

-- name: InsertBatteryResult :execrows
INSERT INTO battery_results (org_id, application_id, battery_version_id, score, passed, components)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (application_id, battery_version_id) DO NOTHING;

-- name: ListBatteryResults :many
SELECT br.*, v.version_no, b.key AS battery_key, b.name AS battery_name, ja.unit_id, ja.job_id, u.display_name AS candidate_name, j.title AS job_title
FROM battery_results br
JOIN battery_versions v ON v.id = br.battery_version_id
JOIN assessment_batteries b ON b.id = v.battery_id
JOIN job_applications ja ON ja.id = br.application_id
JOIN users u ON u.id = ja.candidate_user_id
JOIN job_openings j ON j.id = ja.job_id
WHERE b.id = $1
ORDER BY br.computed_at DESC
LIMIT 500;

-- name: SetManualScore :one
-- Nilai tinjauan hanya untuk hasil yang wajib ditinjau. Nilai sebelumnya tercatat di audit.
UPDATE exam_results SET manual_score = $2, manual_category = $3, manual_by = $4, manual_at = now(), version = version + 1, updated_at = now()
WHERE attempt_id = $1 AND review_required
RETURNING *;
