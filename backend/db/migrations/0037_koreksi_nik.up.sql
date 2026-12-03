-- Pekerjaan 2-10 bagian b: koreksi NIK berapproval empat mata (BRD 4.1, K-06, UAT-16).
-- * Diajukan pemegang identity.correct dari lamaran dalam scope-nya, atau tanpa lamaran oleh pemegang scope seluruh
--   organisasi (akun yang NIK-nya bentrok saat daftar tidak bisa melamar); diputus pemegang identity.correct_approve, orang lain.
-- * NIK baru disimpan terenkripsi (kunci yang sama dengan candidate_identities) hanya selama menunggu keputusan; setelah
--   diputus atau dibatalkan, ciphertext dan blind index dihapus dari baris ini. Nilai lama/baru tercatat sebagai 4 digit
--   terakhir (minimisasi). Snapshot lamaran tidak diubah: histori tetap utuh.
-- * Rekonsiliasi saat disetujui (data eks-karyawan yang cocok NIK baru, kasus Need Review yang dibuka) disimpan di
--   kolom reconciliation.
-- Kompatibel mundur: tabel baru + izin baru; binary lama tidak membacanya.

CREATE TABLE nik_corrections (
    id                     uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id                 uuid NOT NULL,
    user_id                uuid NOT NULL,
    application_id         uuid REFERENCES job_applications(id) ON DELETE RESTRICT,
    unit_id                uuid,
    old_last4              text NOT NULL DEFAULT '' CHECK (old_last4 ~ '^([0-9]{4})?$'),
    new_last4              text NOT NULL CHECK (new_last4 ~ '^([0-9]{4})?$'),
    new_nik_ciphertext     bytea,
    new_nik_nonce          bytea CHECK (new_nik_nonce IS NULL OR length(new_nik_nonce) = 12),
    new_key_version        integer,
    new_blind_index        bytea CHECK (new_blind_index IS NULL OR length(new_blind_index) = 32),
    new_blind_key_version  integer,
    reason                 text NOT NULL CHECK (char_length(reason) BETWEEN 10 AND 1000 OR reason = '[dihapus]'),
    evidence_note          text NOT NULL CHECK (char_length(evidence_note) BETWEEN 10 AND 500 OR evidence_note = '[dihapus]'),
    requested_by           uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    status                 text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected', 'cancelled')),
    decided_by             uuid REFERENCES users(id) ON DELETE RESTRICT,
    decision_note          text NOT NULL DEFAULT '' CHECK (char_length(decision_note) <= 1000),
    decided_at             timestamptz,
    reconciliation         jsonb NOT NULL DEFAULT '{}'::jsonb,
    version                integer NOT NULL DEFAULT 1,
    created_at             timestamptz NOT NULL DEFAULT now(),
    updated_at             timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (org_id, user_id) REFERENCES users (org_id, id) ON DELETE RESTRICT,
    CONSTRAINT nik_corrections_scope CHECK ((application_id IS NULL) = (unit_id IS NULL)),
    CONSTRAINT nik_corrections_four_eyes CHECK (decided_by IS NULL OR decided_by <> requested_by),
    CONSTRAINT nik_corrections_decided CHECK ((status IN ('approved', 'rejected')) = (decided_by IS NOT NULL AND decided_at IS NOT NULL)),
    CONSTRAINT nik_corrections_sealed_pending CHECK ((status = 'pending') = (new_nik_ciphertext IS NOT NULL AND new_nik_nonce IS NOT NULL
        AND new_key_version IS NOT NULL AND new_blind_index IS NOT NULL AND new_blind_key_version IS NOT NULL))
);
CREATE UNIQUE INDEX nik_corrections_one_pending ON nik_corrections (user_id) WHERE status = 'pending';
CREATE INDEX nik_corrections_user_idx ON nik_corrections (user_id, created_at DESC);
CREATE INDEX nik_corrections_pending_idx ON nik_corrections (org_id, created_at) WHERE status = 'pending';

INSERT INTO permissions (key, description) VALUES
    ('identity.correct', 'Mengajukan koreksi NIK kandidat dengan bukti dokumen (diputus orang lain)'),
    ('identity.correct_approve', 'Menyetujui atau menolak koreksi NIK kandidat (HR Manager, empat mata)')
ON CONFLICT (key) DO NOTHING;
INSERT INTO role_permissions (role_id, permission_key)
SELECT r.id, 'identity.correct' FROM roles r WHERE r.system AND r.key = 'hr_admin'
ON CONFLICT DO NOTHING;
