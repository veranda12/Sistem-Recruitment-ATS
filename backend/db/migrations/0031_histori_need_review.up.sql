-- Pekerjaan 2-2 (BRD 4.1-4.5, Lampiran B.4 R-H1..R-H5, K-03, K-11, UAT-13/19/20): histori NIK lanjutan, antrean
-- Need Review Kuning/Merah yang menahan lamaran, catatan no-show beralasan, keberatan kandidat.
-- Kompatibel mundur: hanya tabel, indeks, izin baru, dan CHECK yang diperluas. Binary lama tidak membuat kasus review
-- dan tidak menahan lamaran.

-- Data eks-karyawan diisi HR (manual atau impor CSV). NIK TIDAK disimpan utuh: hanya blind index HMAC (kunci sama dengan
-- candidate_identities, sehingga dapat dicocokkan) dan 4 digit terakhir untuk tampilan tersamar.
CREATE TABLE former_employees (
    id                     uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id                 uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
    nik_blind_index        bytea NOT NULL CHECK (length(nik_blind_index) = 32),
    blind_key_version      integer NOT NULL,
    nik_last4              text NOT NULL CHECK (nik_last4 ~ '^[0-9]{4}$'),
    full_name              text NOT NULL CHECK (length(full_name) BETWEEN 1 AND 200),
    employee_no            text NOT NULL DEFAULT '' CHECK (length(employee_no) <= 50),
    last_position          text NOT NULL DEFAULT '' CHECK (length(last_position) <= 200),
    last_unit              text NOT NULL DEFAULT '' CHECK (length(last_unit) <= 200),
    ended_on               date NOT NULL,
    end_reason             text NOT NULL CHECK (end_reason IN ('kontrak_habis', 'resign', 'phk_disiplin', 'phk_lainnya', 'lainnya')),
    rehire_status          text NOT NULL CHECK (rehire_status IN ('eligible', 'perlu_verifikasi', 'tidak')),
    disciplinary_verified  boolean NOT NULL DEFAULT false,
    disciplinary_note      text NOT NULL DEFAULT '' CHECK (length(disciplinary_note) <= 1000),
    affected_track         text CHECK (affected_track IS NULL OR affected_track IN ('OPERATOR', 'STAFF', 'MT_S1_D4')),
    valid_until            date,
    evidence_ref           text NOT NULL DEFAULT '' CHECK (length(evidence_ref) <= 300),
    source                 text NOT NULL CHECK (source IN ('manual', 'import')),
    version                integer NOT NULL DEFAULT 1,
    created_by             uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    updated_by             uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at             timestamptz NOT NULL DEFAULT now(),
    updated_at             timestamptz NOT NULL DEFAULT now(),
    archived_at            timestamptz,
    archive_reason         text NOT NULL DEFAULT '' CHECK (length(archive_reason) <= 500),
    -- Disiplin terverifikasi wajib berdasar (BRD 4.2 pengaman utama: dasar, bukti, approver dicatat).
    CONSTRAINT former_employees_disciplinary_basis CHECK (NOT disciplinary_verified OR (length(disciplinary_note) >= 5 AND length(evidence_ref) >= 1))
);
CREATE UNIQUE INDEX former_employees_nik_active_idx ON former_employees (org_id, nik_blind_index) WHERE archived_at IS NULL;

-- Catatan tidak hadir per interview atau undangan ujian, beserta kategori alasan (BRD 4.3, UAT-20). Hanya
-- 'tanpa_konfirmasi' yang memicu Kuning (R-H3); no-show tidak pernah menolak lamaran otomatis.
CREATE TABLE no_show_records (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id             uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
    application_id     uuid NOT NULL REFERENCES job_applications(id) ON DELETE RESTRICT,
    candidate_user_id  uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    kind               text NOT NULL CHECK (kind IN ('interview', 'exam')),
    ref_id             uuid NOT NULL,
    reason             text NOT NULL CHECK (reason IN ('tanpa_konfirmasi', 'sakit', 'bounce_email', 'jadwal_berubah', 'gangguan_sistem', 'darurat', 'lainnya')),
    note               text NOT NULL DEFAULT '' CHECK (length(note) <= 500),
    recorded_by        uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (kind, ref_id)
);
CREATE INDEX no_show_records_candidate_idx ON no_show_records (candidate_user_id, created_at DESC);

-- Kasus Need Review dibuka saat melamar bila kategori Kuning/Merah. Selama 'open' lamaran ditahan (transisi manual dan
-- penolakan diblokir di engine); hanya keputusan peninjau yang melepas atau menolak. 'withdrawn' = kandidat menarik lamaran.
CREATE TABLE history_reviews (
    id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id                uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
    application_id        uuid NOT NULL UNIQUE REFERENCES job_applications(id) ON DELETE RESTRICT,
    unit_id               uuid NOT NULL,
    category              text NOT NULL CHECK (category IN ('KUNING', 'MERAH')),
    reasons               jsonb NOT NULL,
    opened_at             timestamptz NOT NULL DEFAULT now(),
    status                text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'cleared', 'rejected', 'withdrawn')),
    decided_by            uuid REFERENCES users(id) ON DELETE RESTRICT,
    decided_on_behalf_of  uuid REFERENCES users(id) ON DELETE RESTRICT,
    decided_at            timestamptz,
    decision_note         text NOT NULL DEFAULT '' CHECK (length(decision_note) <= 2000),
    version               integer NOT NULL DEFAULT 1,
    CONSTRAINT history_reviews_decided CHECK ((status IN ('cleared', 'rejected')) = (decided_by IS NOT NULL AND decided_at IS NOT NULL))
);
CREATE INDEX history_reviews_open_idx ON history_reviews (org_id, opened_at) WHERE status = 'open';

-- Keberatan/koreksi kandidat atas keputusan (BRD 4.5, 7.5, UAT-19). Satu keberatan berjalan per lamaran.
CREATE TABLE candidate_objections (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id             uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
    application_id     uuid NOT NULL REFERENCES job_applications(id) ON DELETE RESTRICT,
    candidate_user_id  uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    unit_id            uuid NOT NULL,
    subject            text NOT NULL CHECK (subject IN ('rejection', 'history_review')),
    body               text NOT NULL CHECK (length(body) BETWEEN 20 AND 4000),
    document_id        uuid REFERENCES documents(id) ON DELETE SET NULL,
    status             text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'in_review', 'resolved')),
    outcome            text CHECK (outcome IS NULL OR outcome IN ('upheld', 'dismissed')),
    response           text NOT NULL DEFAULT '' CHECK (length(response) <= 4000),
    reopened           boolean NOT NULL DEFAULT false,
    handled_by         uuid REFERENCES users(id) ON DELETE RESTRICT,
    resolved_at        timestamptz,
    version            integer NOT NULL DEFAULT 1,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT candidate_objections_resolved CHECK ((status = 'resolved') = (outcome IS NOT NULL AND resolved_at IS NOT NULL))
);
CREATE UNIQUE INDEX candidate_objections_one_open_idx ON candidate_objections (application_id) WHERE status <> 'resolved';
CREATE INDEX candidate_objections_queue_idx ON candidate_objections (org_id, created_at) WHERE status <> 'resolved';

-- Mesin SLA 2-3 dipakai ulang untuk kasus review histori dan keberatan; delegasi mencakup review histori.
ALTER TABLE approval_sla_breaches DROP CONSTRAINT approval_sla_breaches_subject_type_check;
ALTER TABLE approval_sla_breaches ADD CONSTRAINT approval_sla_breaches_subject_type_check
    CHECK (subject_type IN ('application', 'requisition', 'history_review', 'objection'));
ALTER TABLE approval_delegations DROP CONSTRAINT approval_delegations_scope_kind_check;
ALTER TABLE approval_delegations ADD CONSTRAINT approval_delegations_scope_kind_check
    CHECK (scope_kind IN ('all', 'application', 'requisition', 'history_review'));

-- Izin. history.review_restricted (memutus Merah) sengaja tidak diberikan ke HR Admin: bawaan hanya Super Admin (trigger
-- 0015); pelanggan menetapkan pejabatnya lewat peran kustom.
INSERT INTO permissions (key, description) VALUES
    ('history.review', 'Memutus kasus Need Review Kuning'),
    ('history.review_restricted', 'Memutus kasus Restricted Review Merah'),
    ('history.manage', 'Mengelola data eks-karyawan untuk histori'),
    ('objections.handle', 'Menangani keberatan kandidat')
ON CONFLICT (key) DO NOTHING;
INSERT INTO role_permissions (role_id, permission_key)
SELECT r.id, p.key FROM roles r CROSS JOIN (VALUES ('history.review'), ('history.manage'), ('objections.handle')) AS p(key)
WHERE r.system AND r.key = 'hr_admin'
ON CONFLICT DO NOTHING;
