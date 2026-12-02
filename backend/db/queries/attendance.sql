-- name: ListScheduleParticipantIDs :many
-- Peserta jadwal (untuk mencocokkan kode kartu); nama dari akun kandidat.
SELECT ep.id, c.display_name AS candidate_name
FROM exam_participants ep JOIN users c ON c.id = ep.candidate_user_id
WHERE ep.schedule_id = $1;

-- name: InsertAttendance :execrows
INSERT INTO exam_attendance (org_id, schedule_id, participant_id, method, note, checked_in_by)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (participant_id) DO NOTHING;

-- name: GetAttendance :one
SELECT * FROM exam_attendance WHERE participant_id = $1;

-- name: AttendanceExists :one
SELECT EXISTS (SELECT 1 FROM exam_attendance WHERE participant_id = $1);

-- name: CandidateCard :one
-- Kartu milik kandidat sendiri: jadwal dan status hadir.
SELECT ep.id, ep.schedule_id, s.name AS schedule_name, s.opens_at, s.closes_at, s.attendance_required,
       j.title AS job_title, att.checked_in_at AS attended_at
FROM exam_participants ep
JOIN exam_schedules s ON s.id = ep.schedule_id
JOIN job_applications ja ON ja.id = ep.application_id
JOIN job_openings j ON j.id = ja.job_id
LEFT JOIN exam_attendance att ON att.participant_id = ep.id
WHERE ep.id = $1 AND ep.candidate_user_id = $2;
