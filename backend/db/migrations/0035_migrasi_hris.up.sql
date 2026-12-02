-- Pekerjaan 2-7: migrasi kandidat diterima ke HRIS/Payroll (BRD 7.7, K-10, UAT-14, Lampiran D Onboarding/HRIS).
-- * Batch migrasi bernomor HRIS/<tahun>/<urut>: dibuat HR dari lamaran berstatus hired setelah validasi semua field wajib
--   mapping (semua atau tidak sama sekali), lalu wajib disetujui orang lain (empat mata, dijaga CHECK).
-- * Item = satu lamaran dalam satu batch. id item = referensi transaksi sekaligus kunci idempotensi bagi HRIS.
--   Hasil per item dicatat atomik (berhasil + employee ID, atau gagal + pesan); tidak ada status setengah pindah.
-- * Mapping kolom disimpan di system_settings (key hris.mapping, berversi + riwayat); batch menyimpan salinannya.
-- * Token integrasi HRIS (API tarik) hanya disimpan hash SHA-256-nya.
-- Semua perubahan bersifat tambah; binary lama tetap jalan.

CREATE TABLE hris_batch_counters (
    org_id  uuid    NOT NULL,
    year    integer NOT NULL,
    last_no integer NOT NULL CHECK (last_no >= 1),
    PRIMARY KEY (org_id, year)
);

CREATE TABLE hris_batches (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id           uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
    number           text NOT NULL,
    mapping          jsonb NOT NULL,
    mapping_version  integer NOT NULL CHECK (mapping_version >= 0),
    note             text NOT NULL DEFAULT '' CHECK (char_length(note) <= 500),
    status           text NOT NULL DEFAULT 'pending_approval' CHECK (status IN ('pending_approval', 'rejected', 'approved', 'closed')),
    created_by       uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    decided_by       uuid REFERENCES users(id) ON DELETE RESTRICT,
    decided_at       timestamptz,
    decision_note    text NOT NULL DEFAULT '' CHECK (char_length(decision_note) <= 500),
    closed_at        timestamptz,
    version          integer NOT NULL DEFAULT 1,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    UNIQUE (org_id, number),
    CONSTRAINT hris_batches_four_eyes CHECK (decided_by IS NULL OR decided_by <> created_by),
    CONSTRAINT hris_batches_decided CHECK ((status = 'pending_approval') = (decided_by IS NULL))
);
CREATE INDEX hris_batches_org_idx ON hris_batches (org_id, created_at DESC);

-- Token integrasi (API tarik HRIS). Nilai token hanya ditampilkan sekali saat dibuat.
CREATE TABLE integration_clients (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id        uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
    name          text NOT NULL CHECK (char_length(name) BETWEEN 3 AND 100),
    token_hash    bytea NOT NULL UNIQUE CHECK (length(token_hash) = 32),
    token_hint    text NOT NULL CHECK (token_hint ~ '^[A-Za-z0-9_-]{4}$'),
    created_by    uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at    timestamptz NOT NULL DEFAULT now(),
    last_used_at  timestamptz,
    revoked_by    uuid REFERENCES users(id) ON DELETE RESTRICT,
    revoked_at    timestamptz,
    CHECK ((revoked_at IS NULL) = (revoked_by IS NULL))
);

CREATE TABLE hris_items (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id           uuid NOT NULL,
    batch_id         uuid NOT NULL REFERENCES hris_batches(id) ON DELETE RESTRICT,
    application_id   uuid NOT NULL REFERENCES job_applications(id) ON DELETE RESTRICT,
    status           text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'migrated', 'failed', 'cancelled')),
    employee_id      text NOT NULL DEFAULT '' CHECK (char_length(employee_id) <= 50),
    message          text NOT NULL DEFAULT '' CHECK (char_length(message) <= 500),
    result_source    text NOT NULL DEFAULT '' CHECK (result_source IN ('', 'csv', 'api', 'manual')),
    result_by        uuid REFERENCES users(id) ON DELETE RESTRICT,
    result_client    uuid REFERENCES integration_clients(id) ON DELETE RESTRICT,
    result_at        timestamptz,
    cancel_reason    text NOT NULL DEFAULT '' CHECK (char_length(cancel_reason) <= 500),
    cancelled_by     uuid REFERENCES users(id) ON DELETE RESTRICT,
    cancelled_at     timestamptz,
    version          integer NOT NULL DEFAULT 1,
    created_at       timestamptz NOT NULL DEFAULT now(),
    UNIQUE (batch_id, application_id),
    CONSTRAINT hris_items_migrated_has_id CHECK (status <> 'migrated' OR employee_id <> ''),
    CONSTRAINT hris_items_failed_has_message CHECK (status <> 'failed' OR char_length(message) >= 3)
);
-- Satu item aktif (antre atau sudah pindah) per lamaran; employee ID unik (tanpa membedakan huruf besar/kecil) di antara item yang sudah pindah.
CREATE UNIQUE INDEX hris_items_one_active ON hris_items (application_id) WHERE status IN ('queued', 'migrated');
CREATE UNIQUE INDEX hris_items_employee_unique ON hris_items (org_id, lower(employee_id)) WHERE status = 'migrated';
CREATE INDEX hris_items_batch_idx ON hris_items (batch_id, created_at);
CREATE INDEX hris_items_queued_idx ON hris_items (org_id, created_at) WHERE status = 'queued';

INSERT INTO permissions (key, description) VALUES
    ('hris.manage', 'Membuat batch migrasi HRIS, mengunduh berkas, dan mencatat hasil migrasi'),
    ('hris.approve', 'Menyetujui batch migrasi HRIS dan membatalkan migrasi yang sudah tercatat (HR Manager, empat mata)')
ON CONFLICT (key) DO NOTHING;
INSERT INTO role_permissions (role_id, permission_key)
SELECT r.id, 'hris.manage' FROM roles r WHERE r.system AND r.key = 'hr_admin'
ON CONFLICT DO NOTHING;
