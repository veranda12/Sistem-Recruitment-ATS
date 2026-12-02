-- Laporan memakai scope yang sama dengan daftar lamaran (deny-by-default).
-- Kohort = lamaran dengan applied_at dalam [from, to) yang dihitung dari tanggal zona organisasi.

-- name: FunnelByStage :many
-- Jumlah lamaran unik yang PERNAH mencapai tiap tahap (dari histori append-only), per lowongan.
SELECT j.id AS job_id, j.title AS job_title, th.to_stage AS stage_key, count(DISTINCT th.application_id)::bigint AS reached
FROM job_applications a
JOIN job_openings j ON j.id = a.job_id
JOIN transition_history th ON th.application_id = a.id
WHERE a.org_id = @org_id
  AND (@org_wide::bool OR a.unit_id = ANY(@unit_ids::uuid[]) OR a.job_id = ANY(@job_ids::uuid[]))
  AND a.applied_at >= @from_at::timestamptz AND a.applied_at < @to_at::timestamptz
  AND (sqlc.narg(job_id)::uuid IS NULL OR a.job_id = sqlc.narg(job_id))
GROUP BY j.id, j.title, th.to_stage
ORDER BY j.title, th.to_stage;

-- name: StatusByJob :many
SELECT j.id AS job_id, j.title AS job_title,
       count(*)::bigint AS applications,
       count(DISTINCT a.candidate_user_id)::bigint AS candidates,
       count(*) FILTER (WHERE a.status = 'active')::bigint AS active,
       count(*) FILTER (WHERE a.status = 'withdrawn')::bigint AS withdrawn,
       count(*) FILTER (WHERE a.status = 'rejected')::bigint AS rejected,
       count(*) FILTER (WHERE a.status = 'hired')::bigint AS hired
FROM job_applications a JOIN job_openings j ON j.id = a.job_id
WHERE a.org_id = @org_id
  AND (@org_wide::bool OR a.unit_id = ANY(@unit_ids::uuid[]) OR a.job_id = ANY(@job_ids::uuid[]))
  AND a.applied_at >= @from_at::timestamptz AND a.applied_at < @to_at::timestamptz
  AND (sqlc.narg(job_id)::uuid IS NULL OR a.job_id = sqlc.narg(job_id))
GROUP BY j.id, j.title
ORDER BY j.title;

-- name: StageDurations :many
-- Rata-rata dan median jam di tiap tahap untuk perpindahan yang sudah selesai (tahap berikutnya tercatat).
WITH t AS (
    SELECT th.application_id, th.to_stage, th.created_at,
           lead(th.created_at) OVER (PARTITION BY th.application_id ORDER BY th.id) AS left_at
    FROM transition_history th
    JOIN job_applications a ON a.id = th.application_id
    WHERE a.org_id = @org_id
      AND (@org_wide::bool OR a.unit_id = ANY(@unit_ids::uuid[]) OR a.job_id = ANY(@job_ids::uuid[]))
      AND a.applied_at >= @from_at::timestamptz AND a.applied_at < @to_at::timestamptz
      AND (sqlc.narg(job_id)::uuid IS NULL OR a.job_id = sqlc.narg(job_id))
)
SELECT to_stage AS stage_key, count(*)::bigint AS samples,
       (avg(extract(epoch FROM left_at - created_at)) / 3600)::float8 AS avg_hours,
       (percentile_cont(0.5) WITHIN GROUP (ORDER BY extract(epoch FROM left_at - created_at)) / 3600)::float8 AS median_hours
FROM t WHERE left_at IS NOT NULL AND left_at > created_at
GROUP BY to_stage ORDER BY to_stage;

-- name: ApplicationsForExport :many
SELECT a.id, j.title AS job_title, u.name AS unit_name, c.display_name AS candidate_name, c.email AS candidate_email,
       a.stage_key, a.status, a.applied_at, a.stage_entered_at
FROM job_applications a
JOIN job_openings j ON j.id = a.job_id
JOIN units u ON u.id = a.unit_id
JOIN users c ON c.id = a.candidate_user_id
WHERE a.org_id = @org_id
  AND (@org_wide::bool OR a.unit_id = ANY(@unit_ids::uuid[]) OR a.job_id = ANY(@job_ids::uuid[]))
  AND a.applied_at >= @from_at::timestamptz AND a.applied_at < @to_at::timestamptz
ORDER BY a.applied_at, a.id
LIMIT 100000;

-- name: CreateExport :one
INSERT INTO exports (org_id, requested_by, kind, params) VALUES ($1, $2, $3, $4) RETURNING *;

-- name: GetExport :one
SELECT * FROM exports WHERE id = $1;

-- name: ListMyExports :many
SELECT * FROM exports WHERE requested_by = $1 ORDER BY created_at DESC LIMIT 20;

-- name: MarkExportRunning :execrows
UPDATE exports SET status = 'running' WHERE id = $1 AND status = 'queued';

-- name: FinishExport :exec
UPDATE exports SET status = $2, file_key = $3, row_count = $4, error = $5, finished_at = now(), expires_at = $6 WHERE id = $1;

-- name: ExpiredExports :many
SELECT id, file_key FROM exports WHERE status = 'ready' AND expires_at < now() LIMIT 100;

-- name: MarkExportExpired :exec
UPDATE exports SET status = 'expired', file_key = NULL WHERE id = $1;

-- name: CandidatesInCohort :one
-- Kandidat unik lintas lowongan (tidak bisa dijumlahkan dari baris per lowongan).
SELECT count(DISTINCT a.candidate_user_id)::bigint FROM job_applications a
WHERE a.org_id = @org_id
  AND (@org_wide::bool OR a.unit_id = ANY(@unit_ids::uuid[]) OR a.job_id = ANY(@job_ids::uuid[]))
  AND a.applied_at >= @from_at::timestamptz AND a.applied_at < @to_at::timestamptz
  AND (sqlc.narg(job_id)::uuid IS NULL OR a.job_id = sqlc.narg(job_id));

-- name: MPPFulfillment :many
-- Laporan MPP per PTK (Paket 5): PTK disetujui dengan decided_at dalam [from, to), scope sama dengan laporan lain.
-- Waktu hire = transisi terakhir ke status hired di histori (bukan updated_at). filled_at = waktu hire ke-headcount
-- (urut waktu); NULL bila hire < headcount.
WITH r AS (
    SELECT q.id, q.title, q.track, q.headcount, q.decided_at, u.code AS unit_code, u.name AS unit_name,
           l.name AS location_name, l.city
    FROM requisitions q
    JOIN units u ON u.id = q.unit_id
    JOIN locations l ON l.id = q.location_id
    WHERE q.org_id = @org_id AND q.status = 'approved'
      AND q.decided_at >= @from_at::timestamptz AND q.decided_at < @to_at::timestamptz
      AND (sqlc.narg(track)::text IS NULL OR q.track = sqlc.narg(track)::text)
      AND (sqlc.narg(unit_id)::uuid IS NULL OR q.unit_id = sqlc.narg(unit_id)::uuid)
      AND (@org_wide::bool OR q.unit_id = ANY(@unit_ids::uuid[])
           OR EXISTS (SELECT 1 FROM job_openings jx WHERE jx.requisition_id = q.id AND jx.id = ANY(@job_ids::uuid[])))
),
apps AS (
    SELECT j.requisition_id, a.id, a.candidate_user_id, a.status
    FROM job_applications a JOIN job_openings j ON j.id = a.job_id
    WHERE j.requisition_id IN (SELECT id FROM r)
),
hires AS (
    SELECT h.requisition_id, h.hired_at, row_number() OVER (PARTITION BY h.requisition_id ORDER BY h.hired_at, h.id) AS n
    FROM (SELECT a.requisition_id, a.id,
                 (SELECT max(th.created_at) FROM transition_history th WHERE th.application_id = a.id AND th.to_status = 'hired')::timestamptz AS hired_at
          FROM apps a WHERE a.status = 'hired') h
    WHERE h.hired_at IS NOT NULL
)
SELECT r.id, r.title, r.track, r.headcount, r.decided_at, r.unit_code, r.unit_name, r.location_name, r.city,
       COALESCE((SELECT sum(j.quota) FROM job_openings j WHERE j.requisition_id = r.id), 0)::bigint AS total_quota,
       (SELECT count(*) FROM apps x WHERE x.requisition_id = r.id)::bigint AS applications,
       (SELECT count(DISTINCT x.candidate_user_id) FROM apps x WHERE x.requisition_id = r.id)::bigint AS candidates,
       (SELECT count(*) FROM apps x WHERE x.requisition_id = r.id AND x.status = 'active')::bigint AS active,
       (SELECT count(*) FROM apps x WHERE x.requisition_id = r.id AND x.status = 'hired')::bigint AS hired,
       f.hired_at AS filled_at
FROM r
LEFT JOIN hires f ON f.requisition_id = r.id AND f.n = r.headcount
ORDER BY r.track, r.decided_at, r.id;

-- name: TestResultsReport :many
-- Laporan hasil tes (pekerjaan 1-7): satu baris per hasil ujian yang selesai dalam [from, to), scope sama dengan laporan lain.
-- metrics hanya dipakai ekspor metrik psikotes (tanpa identitas kandidat).
SELECT r.attempt_id, r.score, r.passed, r.review_required, r.manual_category, r.metrics,
       s.id AS schedule_id, s.name AS schedule_name, j.track, p.key AS package_key, p.name AS package_name
FROM exam_results r
JOIN exam_attempts a ON a.id = r.attempt_id
JOIN exam_participants ep ON ep.id = a.participant_id
JOIN exam_schedules s ON s.id = ep.schedule_id
JOIN exam_package_versions v ON v.id = a.package_version_id
JOIN exam_packages p ON p.id = v.package_id
JOIN job_applications ja ON ja.id = ep.application_id
JOIN job_openings j ON j.id = ja.job_id
WHERE r.org_id = @org_id AND a.finalized_at >= @from_at::timestamptz AND a.finalized_at < @to_at::timestamptz
  AND (sqlc.narg(track)::text IS NULL OR j.track = sqlc.narg(track)::text)
  AND (@org_wide::bool OR ja.unit_id = ANY(@unit_ids::uuid[]) OR ja.job_id = ANY(@job_ids::uuid[]))
ORDER BY s.opens_at, s.id, a.finalized_at, r.attempt_id;

-- name: BatteryFailuresReport :many
-- Battery yang tidak lulus dalam [from, to) menurut waktu penilaian; komponen memuat subtes di bawah cut-off.
SELECT b.key AS battery_key, br.components
FROM battery_results br
JOIN battery_versions v ON v.id = br.battery_version_id
JOIN assessment_batteries b ON b.id = v.battery_id
JOIN job_applications ja ON ja.id = br.application_id
JOIN job_openings j ON j.id = ja.job_id
WHERE br.org_id = @org_id AND NOT br.passed AND br.computed_at >= @from_at::timestamptz AND br.computed_at < @to_at::timestamptz
  AND (sqlc.narg(track)::text IS NULL OR j.track = sqlc.narg(track)::text)
  AND (@org_wide::bool OR ja.unit_id = ANY(@unit_ids::uuid[]) OR ja.job_id = ANY(@job_ids::uuid[]))
ORDER BY br.computed_at, br.id;
