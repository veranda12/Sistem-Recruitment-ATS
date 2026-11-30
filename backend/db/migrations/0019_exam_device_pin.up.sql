-- Paket 3 BRD (Bab 5.1, 5.6, 5.8): kebijakan perangkat per jadwal, PIN sesi berbatas waktu, event layar penuh.
-- Kompatibel mundur: binary lama mengabaikan kolom baru; jadwal yang dibuatnya bernilai 'any' tanpa PIN.
-- Deteksi perangkat berasal dari browser dan dapat dipalsukan; kolom ini kebijakan, bukan jaminan anti-curang.
ALTER TABLE exam_schedules
    ADD COLUMN device_policy  text NOT NULL DEFAULT 'any' CHECK (device_policy IN ('any', 'desktop_only')),
    ADD COLUMN pin_required   boolean NOT NULL DEFAULT false,
    -- HMAC-SHA256 berkunci server atas jadwal + PIN; PIN mentah tidak pernah disimpan.
    ADD COLUMN pin_digest     bytea CHECK (pin_digest IS NULL OR length(pin_digest) = 32),
    ADD COLUMN pin_expires_at timestamptz,
    ADD COLUMN pin_issued_at  timestamptz,
    ADD COLUMN pin_issued_by  uuid REFERENCES users(id) ON DELETE RESTRICT,
    ADD CONSTRAINT exam_schedules_pin_complete CHECK ((pin_digest IS NULL) = (pin_expires_at IS NULL));

-- Memperluas daftar event; baris lama pasti memenuhi CHECK baru. Pemeriksaan ulang memindai tabel di bawah kunci,
-- jadi jalankan migrasi di luar jam ujian.
ALTER TABLE exam_attempt_events DROP CONSTRAINT exam_attempt_events_kind_check;
ALTER TABLE exam_attempt_events ADD CONSTRAINT exam_attempt_events_kind_check CHECK (kind IN
    ('tab_hidden', 'tab_visible', 'window_blur', 'copy', 'paste', 'offline', 'online', 'fullscreen_enter', 'fullscreen_exit'));

-- Izin pengawas sesi: menerbitkan dan memperpanjang PIN. Super Admin mendapatkannya lewat trigger 0015.
INSERT INTO permissions (key, description) VALUES ('exams.proctor', 'Mengelola PIN sesi ujian')
ON CONFLICT (key) DO NOTHING;
INSERT INTO role_permissions (role_id, permission_key)
SELECT id, 'exams.proctor' FROM roles WHERE system AND key = 'hr_admin'
ON CONFLICT DO NOTHING;
