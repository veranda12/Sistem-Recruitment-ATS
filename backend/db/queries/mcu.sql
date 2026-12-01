-- Pekerjaan 2-5: klinik dan rujukan/hasil MCU (migrasi 0033).

-- name: ListMcuClinics :many
SELECT * FROM mcu_clinics WHERE org_id = $1 AND (@include_inactive::bool OR active) ORDER BY active DESC, name;

-- name: GetMcuClinic :one
SELECT * FROM mcu_clinics WHERE id = $1 AND org_id = $2;

-- name: InsertMcuClinic :one
INSERT INTO mcu_clinics (org_id, name, address, city, phone, instructions, created_by, updated_by)
VALUES (@org_id, @name, @address, @city, @phone, @instructions, @actor, @actor)
RETURNING *;

-- name: UpdateMcuClinic :one
UPDATE mcu_clinics SET name = @name, address = @address, city = @city, phone = @phone, instructions = @instructions,
       active = @active, updated_by = @actor, version = version + 1, updated_at = now()
WHERE id = @id AND org_id = @org_id AND version = @expected_version
RETURNING *;

-- name: InsertMcuReferral :one
INSERT INTO mcu_referrals (org_id, application_id, clinic_id, clinic_name, clinic_address, clinic_city, clinic_phone, kind,
                           scheduled_at, timezone, referral_valid_until, instructions, created_by)
VALUES (@org_id, @application_id, @clinic_id, @clinic_name, @clinic_address, @clinic_city, @clinic_phone, @kind,
        @scheduled_at, @timezone, @referral_valid_until, @instructions, @created_by)
RETURNING *;

-- name: LockMcuReferral :one
SELECT * FROM mcu_referrals WHERE id = $1 FOR UPDATE;

-- name: RecordMcuResult :one
UPDATE mcu_referrals SET status = 'completed', fit_status = @fit_status, restriction_summary = @restriction_summary,
       examined_on = @examined_on, result_valid_until = sqlc.narg(result_valid_until), authorized_ref = @authorized_ref,
       recorded_by = @recorded_by, recorded_at = now(), version = version + 1, updated_at = now()
WHERE id = @id AND version = @expected_version AND status = 'scheduled'
RETURNING *;

-- name: CancelMcuReferral :one
UPDATE mcu_referrals SET status = 'cancelled', cancel_reason = @reason, version = version + 1, updated_at = now()
WHERE id = @id AND version = @expected_version AND status = 'scheduled'
RETURNING *;

-- name: ListMcuReferrals :many
-- Rincian lengkap (termasuk hasil) untuk pemegang mcu.read/mcu.manage.
SELECT m.*, cb.display_name AS created_by_name, rb.display_name AS recorded_by_name
FROM mcu_referrals m
JOIN users cb ON cb.id = m.created_by
LEFT JOIN users rb ON rb.id = m.recorded_by
WHERE m.application_id = $1
ORDER BY m.created_at DESC;

-- name: McuSummary :one
-- Ringkasan tanpa data kesehatan untuk detail lamaran: jumlah per status dan apakah gerbang terpenuhi.
-- Gerbang memakai jam dan tanggal database agar sama dengan engine.
SELECT count(*) FILTER (WHERE status = 'scheduled')::int AS scheduled,
       count(*) FILTER (WHERE status = 'completed')::int AS completed,
       max(scheduled_at) FILTER (WHERE status = 'scheduled') AS next_at,
       EXISTS (SELECT 1 FROM mcu_referrals g WHERE g.application_id = $1 AND g.status = 'completed'
               AND g.fit_status IN ('fit', 'fit_restricted')
               AND (g.result_valid_until IS NULL OR g.result_valid_until >= current_date))::bool AS gate_ok
FROM mcu_referrals WHERE application_id = $1;

-- name: CandidateMcuReferrals :many
-- Untuk kandidat: surat rujukan saja (klinik, jadwal, instruksi, masa berlaku), tanpa hasil.
SELECT id, status, kind, clinic_name, clinic_address, clinic_city, clinic_phone, scheduled_at, timezone,
       referral_valid_until, instructions, created_at
FROM mcu_referrals
WHERE application_id = $1 AND status IN ('scheduled', 'completed')
ORDER BY created_at DESC;
