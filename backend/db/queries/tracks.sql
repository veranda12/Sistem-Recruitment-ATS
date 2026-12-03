-- Master track (Pekerjaan 2-9). Kode tidak dapat diubah; tidak ada hapus, hanya nonaktif.

-- name: ListTracks :many
SELECT * FROM tracks WHERE org_id = $1 ORDER BY sort_order, code;

-- name: GetTrack :one
SELECT * FROM tracks WHERE org_id = $1 AND code = $2;

-- name: InsertTrack :one
INSERT INTO tracks (org_id, code, name, program_label, description, min_education, requires_track_workflow, sort_order,
                    created_by, updated_by)
VALUES (@org_id, @code, @name, @program_label, @description, sqlc.narg('min_education'), @requires_track_workflow,
        @sort_order, @actor, @actor)
ON CONFLICT (org_id, code) DO NOTHING
RETURNING *;

-- name: UpdateTrack :one
UPDATE tracks
SET name = @name, program_label = @program_label, description = @description, min_education = sqlc.narg('min_education'),
    requires_track_workflow = @requires_track_workflow, sort_order = @sort_order, active = @active,
    version = version + 1, updated_by = @actor, updated_at = now()
WHERE org_id = @org_id AND code = @code AND version = @expected_version
RETURNING *;

-- name: TrackUsage :one
-- Jumlah pemakaian track di data rekrutmen, ditampilkan sebelum menonaktifkan.
SELECT
    (SELECT count(*) FROM requisitions r WHERE r.org_id = @org_id AND r.track = @code)::int AS requisitions,
    (SELECT count(*) FROM job_openings j WHERE j.org_id = @org_id AND j.track = @code)::int AS jobs,
    (SELECT count(*) FROM job_openings j WHERE j.org_id = @org_id AND j.track = @code AND j.status = 'published')::int AS published_jobs,
    (SELECT count(*) FROM workflows w WHERE w.org_id = @org_id AND w.track = @code)::int AS workflows;

-- name: LockTrack :one
SELECT * FROM tracks WHERE org_id = $1 AND code = $2 FOR UPDATE;
