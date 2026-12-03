-- Talent pool untuk staf (pekerjaan 2-10 bagian d). Anggota = kandidat aktif yang persetujuan terakhirnya opt-in.
-- Data dibatasi: nama, kota, jenjang tertinggi, ringkasan lamaran terakhir. Tanpa NIK, email, telepon.
-- Peringkat jenjang sama dengan profileLevelRank di recruitment/education.go.

-- name: SearchTalentPool :many
WITH pool AS (
    SELECT DISTINCT ON (c.user_id) c.user_id, c.opted_in, c.created_at
    FROM talent_pool_consents c
    JOIN users u ON u.id = c.user_id
    WHERE u.org_id = @org_id
    ORDER BY c.user_id, c.id DESC
), m AS (
    SELECT p.user_id, p.created_at AS since, cp.full_name, cp.city,
           COALESCE((SELECT max(CASE e.level WHEN 'SMA' THEN 1 WHEN 'SMK' THEN 1 WHEN 'D3' THEN 2 WHEN 'D4' THEN 3
                                 WHEN 'S1' THEN 3 WHEN 'S2' THEN 4 WHEN 'S3' THEN 5 ELSE 0 END)
                     FROM education e WHERE e.user_id = p.user_id), 0)::int AS education_rank
    FROM pool p
    JOIN users u ON u.id = p.user_id
    JOIN candidate_profiles cp ON cp.user_id = p.user_id
    WHERE p.opted_in AND u.kind = 'candidate' AND u.status = 'active' AND u.anonymized_at IS NULL AND u.frozen_at IS NULL
)
SELECT m.user_id, m.since, m.full_name, m.city, m.education_rank,
       (SELECT count(*) FROM job_applications ja WHERE ja.candidate_user_id = m.user_id)::int AS applications
FROM m
WHERE (@q::text = '' OR m.full_name ILIKE '%' || @q::text || '%' ESCAPE '\' OR m.city ILIKE '%' || @q::text || '%' ESCAPE '\')
  AND m.education_rank >= @min_rank::int
  AND (@track::text = '' OR EXISTS (
        SELECT 1 FROM job_applications ja JOIN job_openings j ON j.id = ja.job_id
        WHERE ja.candidate_user_id = m.user_id AND j.track = @track::text))
ORDER BY m.since DESC, m.user_id
LIMIT 100;

-- Lamaran terakhir per kandidat hasil pencarian (kolom nyata, bukan LEFT JOIN, agar tipe hasil tidak nullable).
-- name: TalentPoolLastApplications :many
SELECT DISTINCT ON (ja.candidate_user_id) ja.candidate_user_id, j.title AS job_title, ja.status, ja.applied_at
FROM job_applications ja JOIN job_openings j ON j.id = ja.job_id
WHERE ja.candidate_user_id = ANY(@user_ids::uuid[])
ORDER BY ja.candidate_user_id, ja.applied_at DESC;

-- name: TalentPoolInvitationsFor :many
SELECT i.user_id, i.job_id, i.created_at
FROM talent_pool_invitations i
WHERE i.org_id = @org_id AND i.user_id = ANY(@user_ids::uuid[])
ORDER BY i.created_at DESC;

-- Anggota talent pool aktif (dikunci baris user-nya agar undangan tidak berpacu dengan pencabutan persetujuan).
-- name: LockTalentPoolMember :one
SELECT u.id, u.display_name
FROM users u
WHERE u.id = @user_id AND u.org_id = @org_id AND u.kind = 'candidate' AND u.status = 'active'
  AND u.anonymized_at IS NULL AND u.frozen_at IS NULL
  AND (SELECT c.opted_in FROM talent_pool_consents c WHERE c.user_id = u.id ORDER BY c.id DESC LIMIT 1)
FOR UPDATE OF u;

-- name: ApplicationExistsForJob :one
SELECT EXISTS (SELECT 1 FROM job_applications WHERE job_id = @job_id AND candidate_user_id = @user_id);

-- name: InsertTalentPoolInvitation :one
INSERT INTO talent_pool_invitations (org_id, user_id, job_id, invited_by)
VALUES (@org_id, @user_id, @job_id, @invited_by)
ON CONFLICT (job_id, user_id) DO NOTHING
RETURNING *;

-- name: ListTalentPoolInvitations :many
SELECT i.id, i.job_id, j.title AS job_title, i.created_at, u.display_name AS invited_by_name
FROM talent_pool_invitations i
JOIN job_openings j ON j.id = i.job_id
JOIN users u ON u.id = i.invited_by
WHERE i.user_id = @user_id AND i.org_id = @org_id
ORDER BY i.created_at DESC
LIMIT 50;

-- Penerima pengumuman: kandidat aktif dengan lamaran berjalan pada lowongan sasaran. Satu event outbox per penerima,
-- tersedia mulai waktu tampil (pengumuman terjadwal tidak terkirim lebih awal).
-- name: EnqueueAnnouncementRecipients :execrows
INSERT INTO outbox (org_id, topic, aggregate_type, aggregate_id, payload, available_at)
SELECT @org_id::uuid, 'announcement.published', 'announcement', (@announcement_id::uuid)::text,
       jsonb_build_object('announcementId', @announcement_id::uuid, 'userId', r.user_id),
       GREATEST(now(), @visible_from::timestamptz)
FROM (
    SELECT DISTINCT ja.candidate_user_id AS user_id
    FROM job_applications ja
    JOIN job_openings j ON j.id = ja.job_id
    JOIN users u ON u.id = ja.candidate_user_id
    WHERE ja.org_id = @org_id::uuid AND ja.status = 'active'
      AND u.status = 'active' AND u.anonymized_at IS NULL AND u.frozen_at IS NULL
      AND (@target_type::text = 'all'
           OR (@target_type::text = 'track' AND j.track = sqlc.narg(target_track)::text)
           OR (@target_type::text = 'job' AND j.id = sqlc.narg(target_job_id)::uuid))
) r;

-- name: MarkAnnouncementNotified :one
UPDATE announcements SET notified_at = now(), notified_count = @notified_count::int
WHERE id = @id AND notified_at IS NULL
RETURNING *;

-- name: GetAnnouncementForSend :one
SELECT a.id, a.org_id, a.title, a.body, a.status, a.visible_until, a.target_type, j.slug AS job_slug
FROM announcements a
LEFT JOIN job_openings j ON j.id = a.target_job_id
WHERE a.id = @id;
