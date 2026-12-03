-- Pekerjaan 2-10 bagian d (BRD 2.1, 2.5, 7.5, UAT-23): talent pool dapat dipakai staf (cari + undang melamar) dan
-- pengumuman dapat dikirim lewat email/WhatsApp ke pelamar aktif sasaran. Expand-only: tabel, kolom nullable/berdefault,
-- dan izin baru; binary lama tetap berjalan.

-- Undangan melamar dari talent pool. Satu undangan per kandidat per lowongan; append-only (bukti kontak).
CREATE TABLE talent_pool_invitations (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id      uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
    user_id     uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    job_id      uuid NOT NULL,
    invited_by  uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at  timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (org_id, job_id) REFERENCES job_openings (org_id, id) ON DELETE RESTRICT,
    UNIQUE (job_id, user_id)
);
CREATE INDEX talent_pool_invitations_user_idx ON talent_pool_invitations (user_id, created_at DESC);
CREATE TRIGGER talent_pool_invitations_immutable BEFORE UPDATE OR DELETE ON talent_pool_invitations
    FOR EACH ROW EXECUTE FUNCTION forbid_mutation();

-- Pengiriman pengumuman: diputuskan saat terbit, sekali per pengumuman. notified_count = jumlah penerima yang diantre.
ALTER TABLE announcements
    ADD COLUMN notified_at timestamptz,
    ADD COLUMN notified_count integer CHECK (notified_count IS NULL OR notified_count >= 0),
    ADD CONSTRAINT announcements_notified CHECK ((notified_at IS NULL) = (notified_count IS NULL));

INSERT INTO permissions (key, description) VALUES
    ('talentpool.use', 'Mencari kandidat talent pool dan mengundang melamar lowongan dalam scope')
ON CONFLICT DO NOTHING;
INSERT INTO role_permissions (role_id, permission_key)
SELECT r.id, 'talentpool.use' FROM roles r WHERE r.system AND r.key IN ('hr_admin', 'recruiter')
ON CONFLICT DO NOTHING;
