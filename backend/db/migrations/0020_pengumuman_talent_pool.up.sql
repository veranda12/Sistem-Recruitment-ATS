-- Paket 4 BRD (Bab 2.1, 7.5): pengumuman resmi bertarget dan persetujuan talent pool terpisah.
-- Kompatibel mundur: hanya tabel dan izin baru.

-- Pengumuman: teks polos (tidak dirender sebagai HTML). Tidak pernah dihapus; penarikan mengubah status.
CREATE TABLE announcements (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id           uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
    title            text NOT NULL CHECK (length(title) BETWEEN 3 AND 200),
    body             text NOT NULL CHECK (length(body) BETWEEN 1 AND 5000),
    target_type      text NOT NULL CHECK (target_type IN ('all', 'track', 'job')),
    target_track     text CHECK (target_track IS NULL OR target_track IN ('OPERATOR', 'STAFF', 'MT_S1_D4')),
    target_job_id    uuid,
    visible_from     timestamptz NOT NULL,
    visible_until    timestamptz,
    status           text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'withdrawn')),
    version          integer NOT NULL DEFAULT 1,
    created_by       uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    updated_by       uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    published_at     timestamptz,
    withdrawn_at     timestamptz,
    withdraw_reason  text NOT NULL DEFAULT '' CHECK (length(withdraw_reason) <= 500),
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (org_id, target_job_id) REFERENCES job_openings (org_id, id) ON DELETE RESTRICT,
    CONSTRAINT announcements_target_consistent CHECK (
        (target_type = 'all' AND target_track IS NULL AND target_job_id IS NULL) OR
        (target_type = 'track' AND target_track IS NOT NULL AND target_job_id IS NULL) OR
        (target_type = 'job' AND target_job_id IS NOT NULL AND target_track IS NULL)),
    CONSTRAINT announcements_period CHECK (visible_until IS NULL OR visible_until > visible_from),
    CONSTRAINT announcements_published_at CHECK (status <> 'published' OR published_at IS NOT NULL),
    CONSTRAINT announcements_withdrawn_at CHECK (status <> 'withdrawn' OR withdrawn_at IS NOT NULL)
);
CREATE INDEX announcements_public_idx ON announcements (org_id, visible_from DESC) WHERE status = 'published';
CREATE INDEX announcements_job_idx ON announcements (target_job_id) WHERE target_job_id IS NOT NULL;

-- Persetujuan talent pool (BRD 7.5: opt-in terpisah). Append-only: status = baris terbaru per kandidat.
-- source 'erasure' = dicabut otomatis saat data kandidat dianonimkan.
CREATE TABLE talent_pool_consents (
    id               bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id          uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    opted_in         boolean NOT NULL,
    consent_version  text NOT NULL CHECK (length(consent_version) BETWEEN 1 AND 40),
    source           text NOT NULL CHECK (source IN ('candidate', 'erasure')),
    created_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX talent_pool_consents_user_idx ON talent_pool_consents (user_id, id DESC);
CREATE TRIGGER talent_pool_consents_immutable BEFORE UPDATE OR DELETE ON talent_pool_consents
    FOR EACH ROW EXECUTE FUNCTION forbid_mutation();

-- Izin pengelola pengumuman. Super Admin mendapatkannya lewat trigger 0015.
INSERT INTO permissions (key, description) VALUES ('announcements.manage', 'Mengelola pengumuman resmi')
ON CONFLICT (key) DO NOTHING;
INSERT INTO role_permissions (role_id, permission_key)
SELECT id, 'announcements.manage' FROM roles WHERE system AND key = 'hr_admin'
ON CONFLICT DO NOTHING;
