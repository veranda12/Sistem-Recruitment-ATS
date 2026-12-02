-- Pekerjaan 1-6 (BRD 5.1, UAT-09/10/26): kartu peserta berkode QR dan absensi sesi ujian.
-- Kode kartu tidak disimpan: diturunkan dari HMAC berkunci server atas id peserta, sehingga tidak ada rahasia di database.
-- exam_attendance append-only: satu check-in per peserta; koreksi dicatat di audit, bukan dengan mengubah baris.
ALTER TABLE exam_schedules ADD COLUMN attendance_required boolean NOT NULL DEFAULT false;

CREATE TABLE exam_attendance (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    org_id          uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
    schedule_id     uuid NOT NULL REFERENCES exam_schedules(id) ON DELETE RESTRICT,
    participant_id  uuid NOT NULL UNIQUE REFERENCES exam_participants(id) ON DELETE RESTRICT,
    method          text NOT NULL CHECK (method IN ('qr', 'manual')),
    note            text NOT NULL DEFAULT '' CHECK (length(note) <= 500),
    checked_in_by   uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    checked_in_at   timestamptz NOT NULL DEFAULT now(),
    CHECK (method = 'qr' OR length(note) >= 5)
);
CREATE INDEX exam_attendance_schedule_idx ON exam_attendance (schedule_id, checked_in_at);
CREATE TRIGGER exam_attendance_append_only BEFORE UPDATE OR DELETE ON exam_attendance
    FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
