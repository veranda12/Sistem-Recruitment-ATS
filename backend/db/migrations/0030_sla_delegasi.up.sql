-- Pekerjaan 2-3 (BRD 4.4, K-03, UAT-05/06): SLA approval, pengingat + eskalasi, delegasi kewenangan.
-- Kompatibel mundur: hanya kolom nullable, tabel, indeks, dan izin baru. Binary lama tetap menulis approval tanpa
-- "atas nama" dan mengajukan PTK tanpa submitted_at (PTK seperti itu tidak punya SLA).

-- Keputusan atas nama orang lain lewat delegasi. Kuorum dihitung per orang yang diwakili: delegator dan delegate
-- tidak boleh sama-sama tercatat pada entri tahap yang sama. Baris lama (on_behalf NULL) memenuhi indeks ini karena
-- sudah unik per approver.
ALTER TABLE approvals ADD COLUMN on_behalf_of_user_id uuid REFERENCES users(id) ON DELETE RESTRICT;
CREATE UNIQUE INDEX approvals_principal_unique_idx ON approvals
    (application_id, stage_key, stage_entry_seq, coalesce(on_behalf_of_user_id, approver_user_id));

-- Awal SLA PTK. PTK yang sudah diajukan sebelum migrasi ini sengaja tidak diisi ulang (tidak ada SLA untuknya) agar
-- upgrade tidak memicu email eskalasi massal.
ALTER TABLE requisitions
    ADD COLUMN submitted_at          timestamptz,
    ADD COLUMN decided_on_behalf_of  uuid REFERENCES users(id) ON DELETE RESTRICT;

-- Delegasi kewenangan approval untuk periode tertentu. Berlaku bila starts_at <= now() < ends_at dan belum dicabut.
-- Hanya grant milik sendiri pemberi yang ikut (tanpa delegasi berantai); lihat auth.ListDelegatedGrants.
CREATE TABLE approval_delegations (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id             uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
    delegator_user_id  uuid NOT NULL,
    delegate_user_id   uuid NOT NULL,
    scope_kind         text NOT NULL CHECK (scope_kind IN ('all', 'application', 'requisition')),
    unit_id            uuid,
    starts_at          timestamptz NOT NULL,
    ends_at            timestamptz NOT NULL,
    reason             text NOT NULL CHECK (length(reason) BETWEEN 5 AND 500),
    created_by         uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at         timestamptz NOT NULL DEFAULT now(),
    revoked_at         timestamptz,
    revoked_by         uuid REFERENCES users(id) ON DELETE RESTRICT,
    revoke_reason      text NOT NULL DEFAULT '' CHECK (length(revoke_reason) <= 500),
    FOREIGN KEY (org_id, delegator_user_id) REFERENCES users (org_id, id) ON DELETE RESTRICT,
    FOREIGN KEY (org_id, delegate_user_id) REFERENCES users (org_id, id) ON DELETE RESTRICT,
    FOREIGN KEY (org_id, unit_id) REFERENCES units (org_id, id) ON DELETE RESTRICT,
    CONSTRAINT approval_delegations_distinct CHECK (delegator_user_id <> delegate_user_id),
    CONSTRAINT approval_delegations_period CHECK (ends_at > starts_at AND ends_at <= starts_at + interval '90 days'),
    CONSTRAINT approval_delegations_revoked CHECK ((revoked_at IS NULL) = (revoked_by IS NULL))
);
CREATE INDEX approval_delegations_delegate_idx ON approval_delegations (delegate_user_id, ends_at) WHERE revoked_at IS NULL;
CREATE INDEX approval_delegations_delegator_idx ON approval_delegations (delegator_user_id, ends_at) WHERE revoked_at IS NULL;
CREATE INDEX approval_delegations_org_idx ON approval_delegations (org_id, created_at DESC);

-- Catatan lewat SLA: satu baris per subjek per entri tahap (entry_ref = id transition_history untuk lamaran, 0 untuk
-- PTK). Unik sehingga sweep worker aman diulang; append-only karena menjadi bukti eskalasi.
CREATE TABLE approval_sla_breaches (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    org_id        uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
    subject_type  text NOT NULL CHECK (subject_type IN ('application', 'requisition')),
    subject_id    uuid NOT NULL,
    entry_ref     bigint NOT NULL,
    unit_id       uuid NOT NULL,
    due_at        timestamptz NOT NULL,
    sla_hours     integer NOT NULL CHECK (sla_hours BETWEEN 1 AND 720),
    created_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (subject_type, subject_id, entry_ref)
);
CREATE INDEX approval_sla_breaches_org_idx ON approval_sla_breaches (org_id, created_at DESC);
CREATE TRIGGER approval_sla_breaches_append_only BEFORE UPDATE OR DELETE ON approval_sla_breaches
    FOR EACH ROW EXECUTE FUNCTION forbid_mutation();

-- Izin baru. Super Admin mendapatkannya lewat trigger 0015.
INSERT INTO permissions (key, description) VALUES
    ('approvals.escalation', 'Menerima eskalasi persetujuan yang lewat SLA'),
    ('approvals.delegate_manage', 'Mengelola delegasi persetujuan atas nama pengguna lain')
ON CONFLICT (key) DO NOTHING;
INSERT INTO role_permissions (role_id, permission_key)
SELECT r.id, p.key FROM roles r CROSS JOIN (VALUES ('approvals.escalation'), ('approvals.delegate_manage')) AS p(key)
WHERE r.system AND r.key = 'hr_admin'
ON CONFLICT DO NOTHING;
