-- Pekerjaan 2-10 bagian a: hak subjek data dan consent log (BRD 7.5, K-05, K-06, UAT-21).
-- * Permintaan hak subjek data (akses/salinan, koreksi, penghapusan, pembatasan pemrosesan) dicatat dari permintaan,
--   verifikasi pemohon, penanganan, sampai hasil dan tanggapan. Satu permintaan terbuka per jenis per kandidat.
-- * Consent log append-only untuk pemberitahuan privasi dan WhatsApp. Talent pool tetap di talent_pool_consents (0020);
--   API menggabungkan keduanya saat ditampilkan.
-- * Akun kandidat dapat dibekukan (status disabled) dengan alasan; anonimisasi tetap jalur terpisah.
-- Semua perubahan bersifat tambah; binary lama tetap jalan.

CREATE TABLE data_subject_requests (
    id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id               uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
    user_id              uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    kind                 text NOT NULL CHECK (kind IN ('access', 'correction', 'erasure', 'restriction')),
    detail               text NOT NULL CHECK (char_length(detail) BETWEEN 1 AND 2000),
    channel              text NOT NULL CHECK (channel IN ('portal', 'manual')),
    -- account_session: diajukan dari akun yang emailnya terverifikasi; manual_document: petugas memeriksa dokumen/kanal resmi.
    verification_method  text NOT NULL CHECK (verification_method IN ('account_session', 'manual_document')),
    verification_note    text NOT NULL DEFAULT '' CHECK (char_length(verification_note) <= 500),
    created_by           uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    status               text NOT NULL DEFAULT 'submitted' CHECK (status IN ('submitted', 'in_progress', 'completed', 'rejected', 'cancelled')),
    outcome              text CHECK (outcome IS NULL OR outcome IN ('fulfilled', 'partially_fulfilled', 'refused')),
    response             text NOT NULL DEFAULT '' CHECK (char_length(response) <= 4000),
    handled_by           uuid REFERENCES users(id) ON DELETE RESTRICT,
    due_at               timestamptz NOT NULL,
    closed_at            timestamptz,
    -- Permintaan akses yang dipenuhi: kandidat dapat mengunduh salinan datanya sendiri sampai waktu ini.
    export_until         timestamptz,
    version              integer NOT NULL DEFAULT 1,
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_at           timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (org_id, user_id) REFERENCES users (org_id, id) ON DELETE RESTRICT,
    CONSTRAINT dsr_closed CHECK (
        (status IN ('submitted', 'in_progress') AND outcome IS NULL AND closed_at IS NULL) OR
        (status = 'completed' AND outcome IN ('fulfilled', 'partially_fulfilled') AND closed_at IS NOT NULL) OR
        (status = 'rejected' AND outcome = 'refused' AND closed_at IS NOT NULL) OR
        (status = 'cancelled' AND outcome IS NULL AND closed_at IS NOT NULL)),
    CONSTRAINT dsr_export_access CHECK (export_until IS NULL OR (kind = 'access' AND status = 'completed'))
);
CREATE UNIQUE INDEX dsr_one_open_idx ON data_subject_requests (user_id, kind) WHERE status IN ('submitted', 'in_progress');
CREATE INDEX dsr_queue_idx ON data_subject_requests (org_id, due_at) WHERE status IN ('submitted', 'in_progress');
CREATE INDEX dsr_user_idx ON data_subject_requests (user_id, created_at DESC);

-- Consent log (BRD 7.5 "consent log bila consent digunakan"; Lampiran data: consent_version, purpose).
-- Status = baris terbaru per (user, purpose). Tidak memuat data pribadi selain ID akun.
CREATE TABLE consent_events (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    purpose     text NOT NULL CHECK (purpose IN ('privacy_notice', 'whatsapp')),
    granted     boolean NOT NULL,
    version     text NOT NULL CHECK (char_length(version) BETWEEN 1 AND 40),
    source      text NOT NULL CHECK (source IN ('candidate', 'erasure', 'backfill')),
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX consent_events_user_idx ON consent_events (user_id, purpose, id DESC);
CREATE TRIGGER consent_events_immutable BEFORE UPDATE OR DELETE ON consent_events
    FOR EACH ROW EXECUTE FUNCTION forbid_mutation();

-- Backfill: persetujuan pemberitahuan privasi dari audit pendaftaran, persetujuan WhatsApp dari profil.
INSERT INTO consent_events (user_id, purpose, granted, version, source, created_at)
SELECT u.id, 'privacy_notice', true, left(coalesce(nullif(a.detail->>'privacy_notice_version', ''), 'tidak-tercatat'), 40), 'backfill', a.created_at
FROM audit_logs a JOIN users u ON u.id::text = a.target_id
WHERE a.action = 'candidate.register' AND a.target_type = 'user';
INSERT INTO consent_events (user_id, purpose, granted, version, source, created_at)
SELECT user_id, 'whatsapp', true, '2026-11-v1', 'backfill', whatsapp_opt_in_at
FROM candidate_profiles WHERE whatsapp_opt_in_at IS NOT NULL;

-- Pembekuan akun kandidat yang disalahgunakan (K-06). Status login tetap users.status; kolom ini mencatat alasannya.
ALTER TABLE users ADD COLUMN frozen_at timestamptz;
ALTER TABLE users ADD COLUMN frozen_reason text NOT NULL DEFAULT '' CHECK (char_length(frozen_reason) <= 500);
