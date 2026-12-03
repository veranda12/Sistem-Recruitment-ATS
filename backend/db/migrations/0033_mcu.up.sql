-- Pekerjaan 2-5: tahap MCU nyata (BRD Bab 3 tahap 4, 7 data kesehatan, 8.5 Surat MCU, M-4 klinik, UAT-22).
-- Klinik MCU sebagai master data, rujukan MCU per lamaran (jadwal + surat rujukan untuk kandidat), dan hasil berupa
-- status kelayakan kerja + ringkasan pembatasan. Diagnosis dan berkas hasil lab sengaja TIDAK disimpan.
-- Tipe tahap workflow baru 'mcu' menjadi gerbang: lamaran hanya dapat dilanjutkan dari tahap itu dengan hasil
-- fit/fit_restricted yang masih berlaku. Semua perubahan bersifat tambah; binary lama tetap jalan.

CREATE TABLE mcu_clinics (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id       uuid NOT NULL,
    name         text NOT NULL CHECK (char_length(name) BETWEEN 3 AND 150),
    address      text NOT NULL CHECK (char_length(address) BETWEEN 5 AND 500),
    city         text NOT NULL CHECK (char_length(city) BETWEEN 2 AND 100),
    phone        text NOT NULL DEFAULT '' CHECK (char_length(phone) <= 30),
    instructions text NOT NULL DEFAULT '' CHECK (char_length(instructions) <= 2000),
    active       boolean NOT NULL DEFAULT true,
    version      integer NOT NULL DEFAULT 1,
    created_by   uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    updated_by   uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (org_id, id)
);
CREATE UNIQUE INDEX mcu_clinics_org_name ON mcu_clinics (org_id, lower(name));

-- Satu baris = satu rujukan MCU (jadwal) beserta hasilnya. Jadwal ulang = batalkan lalu buat rujukan baru.
-- Isian klinik (nama, alamat, instruksi) disalin saat rujukan dibuat agar surat rujukan tetap sama walau master berubah.
CREATE TABLE mcu_referrals (
    id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id              uuid NOT NULL,
    application_id      uuid NOT NULL REFERENCES job_applications(id) ON DELETE RESTRICT,
    clinic_id           uuid NOT NULL,
    clinic_name         text NOT NULL,
    clinic_address      text NOT NULL,
    clinic_city         text NOT NULL,
    clinic_phone        text NOT NULL DEFAULT '',
    kind                text NOT NULL CHECK (kind IN ('awal', 'ulang')),
    scheduled_at        timestamptz NOT NULL,
    timezone            text NOT NULL,
    referral_valid_until date NOT NULL,
    instructions        text NOT NULL DEFAULT '' CHECK (char_length(instructions) <= 2000),
    status              text NOT NULL DEFAULT 'scheduled' CHECK (status IN ('scheduled', 'completed', 'cancelled')),
    cancel_reason       text NOT NULL DEFAULT '' CHECK (char_length(cancel_reason) <= 500),
    fit_status          text CHECK (fit_status IN ('fit', 'fit_restricted', 'unfit')),
    restriction_summary text NOT NULL DEFAULT '' CHECK (char_length(restriction_summary) <= 500),
    examined_on         date,
    result_valid_until  date,
    authorized_ref      text NOT NULL DEFAULT '' CHECK (char_length(authorized_ref) <= 100),
    recorded_by         uuid REFERENCES users(id) ON DELETE RESTRICT,
    recorded_at         timestamptz,
    created_by          uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    version             integer NOT NULL DEFAULT 1,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (org_id, clinic_id) REFERENCES mcu_clinics (org_id, id) ON DELETE RESTRICT,
    CHECK ((status = 'completed') = (fit_status IS NOT NULL AND examined_on IS NOT NULL AND recorded_at IS NOT NULL)),
    CHECK (fit_status IS DISTINCT FROM 'fit_restricted' OR char_length(restriction_summary) >= 5),
    CHECK (result_valid_until IS NULL OR examined_on IS NULL OR result_valid_until >= examined_on)
);
CREATE UNIQUE INDEX mcu_referrals_one_scheduled ON mcu_referrals (application_id) WHERE status = 'scheduled';
CREATE INDEX mcu_referrals_app_idx ON mcu_referrals (application_id, created_at DESC);

-- Tipe tahap 'mcu' untuk materialisasi workflow_stages.
ALTER TABLE workflow_stages DROP CONSTRAINT workflow_stages_type_check;
ALTER TABLE workflow_stages ADD CONSTRAINT workflow_stages_type_check
    CHECK (type IN ('screening', 'interview', 'assessment', 'approval', 'decision', 'terminal', 'mcu'));

INSERT INTO permissions (key, description) VALUES
    ('mcu.manage', 'Mengelola klinik MCU, membuat rujukan, dan mencatat hasil MCU'),
    ('mcu.read', 'Melihat rincian hasil MCU (data kesehatan, setiap akses diaudit)')
ON CONFLICT (key) DO NOTHING;
INSERT INTO role_permissions (role_id, permission_key)
SELECT r.id, p.key FROM roles r CROSS JOIN (VALUES ('mcu.manage'), ('mcu.read')) AS p(key)
WHERE r.system AND r.key = 'hr_admin'
ON CONFLICT DO NOTHING;
