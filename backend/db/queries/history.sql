-- Pekerjaan 2-2: histori NIK lanjutan, Need Review, no-show, keberatan (migrasi 0031).

-- ---- Data eks-karyawan

-- name: GetActiveFormerEmployeeByBlindIndex :one
SELECT * FROM former_employees
WHERE org_id = @org_id AND nik_blind_index = @nik_blind_index AND blind_key_version = @blind_key_version AND archived_at IS NULL;

-- name: GetFormerEmployee :one
SELECT * FROM former_employees WHERE id = $1 AND org_id = $2;

-- name: LockFormerEmployee :one
SELECT * FROM former_employees WHERE id = $1 AND org_id = $2 FOR UPDATE;

-- name: ListFormerEmployees :many
-- Pencarian: NIK persis (blind index) atau potongan nama/nomor karyawan. Diarsipkan hanya bila diminta.
SELECT f.*, cu.display_name AS updated_by_name
FROM former_employees f JOIN users cu ON cu.id = f.updated_by
WHERE f.org_id = @org_id
  AND (@include_archived::bool OR f.archived_at IS NULL)
  AND (sqlc.narg(nik_blind_index)::bytea IS NULL OR f.nik_blind_index = sqlc.narg(nik_blind_index))
  AND (sqlc.narg(q)::text IS NULL OR f.full_name ILIKE '%' || sqlc.narg(q) || '%' OR f.employee_no ILIKE '%' || sqlc.narg(q) || '%')
ORDER BY f.updated_at DESC
LIMIT 200;

-- name: InsertFormerEmployee :one
INSERT INTO former_employees (org_id, nik_blind_index, blind_key_version, nik_last4, full_name, employee_no, last_position, last_unit,
    ended_on, end_reason, rehire_status, disciplinary_verified, disciplinary_note, affected_track, valid_until, evidence_ref, source,
    created_by, updated_by)
VALUES (@org_id, @nik_blind_index, @blind_key_version, @nik_last4, @full_name, @employee_no, @last_position, @last_unit,
    @ended_on, @end_reason, @rehire_status, @disciplinary_verified, @disciplinary_note, sqlc.narg(affected_track), sqlc.narg(valid_until),
    @evidence_ref, @source, @actor, @actor)
ON CONFLICT (org_id, nik_blind_index) WHERE archived_at IS NULL DO NOTHING
RETURNING *;

-- name: UpdateFormerEmployee :one
UPDATE former_employees SET full_name = @full_name, employee_no = @employee_no, last_position = @last_position, last_unit = @last_unit,
    ended_on = @ended_on, end_reason = @end_reason, rehire_status = @rehire_status, disciplinary_verified = @disciplinary_verified,
    disciplinary_note = @disciplinary_note, affected_track = sqlc.narg(affected_track), valid_until = sqlc.narg(valid_until),
    evidence_ref = @evidence_ref, source = @source, updated_by = @actor, updated_at = now(), version = version + 1
WHERE id = @id AND org_id = @org_id AND archived_at IS NULL AND version = @expected_version
RETURNING *;

-- name: ArchiveFormerEmployee :one
UPDATE former_employees SET archived_at = now(), archive_reason = @reason, updated_by = @actor, updated_at = now(), version = version + 1
WHERE id = @id AND org_id = @org_id AND archived_at IS NULL AND version = @expected_version
RETURNING *;

-- ---- No-show

-- name: InsertNoShow :one
INSERT INTO no_show_records (org_id, application_id, candidate_user_id, kind, ref_id, reason, note, recorded_by)
VALUES (@org_id, @application_id, @candidate_user_id, @kind, @ref_id, @reason, @note, @recorded_by)
ON CONFLICT (kind, ref_id) DO NOTHING
RETURNING *;

-- name: ListCandidateNoShows :many
-- Semua no-show kandidat (lintas lamaran) beserta track lowongan untuk rule R-H3.
SELECT n.id, n.application_id, n.kind, n.reason, n.note, n.created_at, j.track AS job_track, j.title AS job_title,
       a.unit_id, a.job_id
FROM no_show_records n
JOIN job_applications a ON a.id = n.application_id
JOIN job_openings j ON j.id = a.job_id
WHERE n.candidate_user_id = $1
ORDER BY n.created_at DESC;

-- name: ListApplicationNoShows :many
SELECT n.*, u.display_name AS recorded_by_name
FROM no_show_records n JOIN users u ON u.id = n.recorded_by
WHERE n.application_id = $1 ORDER BY n.created_at;

-- name: NoShowCandidatesForApplication :many
-- Jadwal yang sudah lewat dan belum dicatat: interview terjadwal/selesai yang dimulai sebelum sekarang, undangan ujian
-- yang tidak pernah dimulai sampai jadwal tutup. Tabel ujian hanya dibaca.
SELECT 'interview'::text AS kind, i.id AS ref_id, i.starts_at AS at
FROM interviews i
WHERE i.application_id = @application_id AND i.status IN ('scheduled', 'completed') AND i.starts_at < now()
  AND NOT EXISTS (SELECT 1 FROM no_show_records n WHERE n.kind = 'interview' AND n.ref_id = i.id)
UNION ALL
SELECT 'exam'::text AS kind, ep.id AS ref_id, s.closes_at AS at
FROM exam_participants ep JOIN exam_schedules s ON s.id = ep.schedule_id
WHERE ep.application_id = @application_id AND ep.status = 'invited' AND s.closes_at < now()
  AND NOT EXISTS (SELECT 1 FROM no_show_records n WHERE n.kind = 'exam' AND n.ref_id = ep.id)
ORDER BY at;

-- ---- Need Review

-- name: InsertHistoryReview :one
INSERT INTO history_reviews (org_id, application_id, unit_id, category, reasons)
VALUES (@org_id, @application_id, @unit_id, @category, @reasons)
RETURNING *;

-- name: GetHistoryReviewByApplication :one
SELECT r.*, d.display_name AS decided_by_name, ob.display_name AS decided_on_behalf_name,
       EXISTS (SELECT 1 FROM approval_sla_breaches b WHERE b.subject_type = 'history_review' AND b.subject_id = r.id)::bool AS breached
FROM history_reviews r
LEFT JOIN users d ON d.id = r.decided_by
LEFT JOIN users ob ON ob.id = r.decided_on_behalf_of
WHERE r.application_id = $1;

-- name: LockHistoryReview :one
SELECT * FROM history_reviews WHERE id = $1 AND org_id = $2 FOR UPDATE;

-- name: DecideHistoryReview :one
UPDATE history_reviews SET status = @status, decided_by = @decided_by, decided_on_behalf_of = sqlc.narg(decided_on_behalf_of),
    decided_at = now(), decision_note = @note, version = version + 1
WHERE id = @id AND status = 'open' AND version = @expected_version
RETURNING *;

-- name: WithdrawHistoryReview :exec
UPDATE history_reviews SET status = 'withdrawn', version = version + 1 WHERE application_id = $1 AND status = 'open';

-- name: ListOpenHistoryReviews :many
-- Bahan antrean: kasus terbuka dalam scope (lamaran), dengan status lewat SLA. Penyaringan izin per kategori di Go.
SELECT r.id, r.version, r.application_id, r.category, r.opened_at, a.unit_id, a.job_id, j.title AS job_title, un.name AS unit_name,
       c.display_name AS candidate_name,
       EXISTS (SELECT 1 FROM approval_sla_breaches b WHERE b.subject_type = 'history_review' AND b.subject_id = r.id)::bool AS breached
FROM history_reviews r
JOIN job_applications a ON a.id = r.application_id
JOIN job_openings j ON j.id = a.job_id
JOIN units un ON un.id = a.unit_id
JOIN users c ON c.id = a.candidate_user_id
WHERE r.org_id = @org_id AND r.status = 'open'
  AND (@org_wide::bool OR a.unit_id = ANY(@unit_ids::uuid[]) OR a.job_id = ANY(@job_ids::uuid[]))
ORDER BY r.opened_at
LIMIT 500;

-- name: DueHistoryReviews :many
SELECT r.id, r.application_id, r.category, r.opened_at, a.unit_id, a.job_id, j.title AS job_title
FROM history_reviews r
JOIN job_applications a ON a.id = r.application_id
JOIN job_openings j ON j.id = a.job_id
WHERE r.org_id = @org_id AND r.status = 'open'
  AND r.opened_at + make_interval(hours => CASE WHEN r.category = 'MERAH' THEN @merah_hours::int ELSE @kuning_hours::int END) <= @as_of::timestamptz
  AND NOT EXISTS (SELECT 1 FROM approval_sla_breaches b WHERE b.subject_type = 'history_review' AND b.subject_id = r.id)
ORDER BY r.opened_at
LIMIT @lim::int;

-- ---- Keberatan

-- name: InsertObjection :one
INSERT INTO candidate_objections (org_id, application_id, candidate_user_id, unit_id, subject, body, document_id)
VALUES (@org_id, @application_id, @candidate_user_id, @unit_id, @subject, @body, sqlc.narg(document_id))
ON CONFLICT (application_id) WHERE status <> 'resolved' DO NOTHING
RETURNING *;

-- name: ListObjectionsForApplication :many
SELECT * FROM candidate_objections WHERE application_id = $1 ORDER BY created_at;

-- name: LockObjection :one
SELECT * FROM candidate_objections WHERE id = $1 AND org_id = $2 FOR UPDATE;

-- name: StartObjection :one
UPDATE candidate_objections SET status = 'in_review', handled_by = @actor, updated_at = now(), version = version + 1
WHERE id = @id AND status = 'open' AND version = @expected_version
RETURNING *;

-- name: ResolveObjection :one
UPDATE candidate_objections SET status = 'resolved', outcome = @outcome, response = @response, reopened = @reopened,
    handled_by = @actor, resolved_at = now(), updated_at = now(), version = version + 1
WHERE id = @id AND status IN ('open', 'in_review') AND version = @expected_version
RETURNING *;

-- name: ListObjections :many
-- Antrean staf dalam scope unit/lowongan lamaran; all=false hanya yang belum selesai.
SELECT o.*, j.title AS job_title, un.name AS unit_name, c.display_name AS candidate_name, a.status AS application_status,
       h.display_name AS handled_by_name, d.file_name AS document_name, a.job_id,
       EXISTS (SELECT 1 FROM approval_sla_breaches b WHERE b.subject_type = 'objection' AND b.subject_id = o.id)::bool AS breached
FROM candidate_objections o
JOIN job_applications a ON a.id = o.application_id
JOIN job_openings j ON j.id = a.job_id
JOIN units un ON un.id = a.unit_id
JOIN users c ON c.id = o.candidate_user_id
LEFT JOIN users h ON h.id = o.handled_by
LEFT JOIN documents d ON d.id = o.document_id
WHERE o.org_id = @org_id AND (@all_rows::bool OR o.status <> 'resolved')
  AND (@org_wide::bool OR a.unit_id = ANY(@unit_ids::uuid[]) OR a.job_id = ANY(@job_ids::uuid[]))
ORDER BY o.created_at
LIMIT 500;

-- name: DueObjections :many
SELECT o.id, o.application_id, o.created_at, a.unit_id, a.job_id, j.title AS job_title
FROM candidate_objections o
JOIN job_applications a ON a.id = o.application_id
JOIN job_openings j ON j.id = a.job_id
WHERE o.org_id = @org_id AND o.status <> 'resolved'
  AND o.created_at + make_interval(hours => @sla_hours::int) <= @as_of::timestamptz
  AND NOT EXISTS (SELECT 1 FROM approval_sla_breaches b WHERE b.subject_type = 'objection' AND b.subject_id = o.id)
ORDER BY o.created_at
LIMIT @lim::int;

-- name: LastRejection :one
-- Transisi terakhir yang menolak lamaran: dasar kelayakan buka kembali (otomatis atau lewat review histori, <= 30 hari).
SELECT t.id, t.from_stage, t.trigger, t.created_at, t.rule_ref, now()::timestamptz AS db_now
FROM transition_history t
WHERE t.application_id = $1 AND t.to_status = 'rejected'
ORDER BY t.id DESC
LIMIT 1;

-- name: GetHistoryReviewApp :one
-- ID lamaran sebuah kasus tanpa lock: pemanggil mengunci lamaran dulu, lalu kasusnya (urutan lock sama dengan engine).
SELECT application_id FROM history_reviews WHERE id = $1 AND org_id = $2;

-- name: GetObjectionApp :one
SELECT application_id FROM candidate_objections WHERE id = $1 AND org_id = $2;

-- name: GetOwnedCleanDocument :one
SELECT id FROM documents WHERE id = $1 AND owner_user_id = $2 AND deleted_at IS NULL AND scan_status = 'clean';
