-- Pekerjaan 2-4: PTK lanjutan (BRD 3.1, sisa Paket 1 B5/B6/B7).
-- Nomor PTK otomatis, PKWT/PKWTT (lama kontrak), JD + kualifikasi di PTK, approval bertingkat (HR lalu Manajemen),
-- amandemen penambahan headcount, dan riwayat versi konten/kuota lowongan yang sudah tayang.
-- Semua perubahan bersifat tambah: binary lama tetap jalan (nomor PTK diberikan trigger, kolom baru berdefault).

-- Nomor PTK: PTK/<tahun>/<urut 4 digit> per organisasi per tahun (zona waktu organisasi). Diberikan trigger agar
-- unik dan berurutan tanpa celah balapan (baris penghitung dikunci oleh INSERT ... ON CONFLICT DO UPDATE).
CREATE TABLE requisition_counters (
    org_id  uuid    NOT NULL,
    year    integer NOT NULL,
    last_no integer NOT NULL CHECK (last_no >= 1),
    PRIMARY KEY (org_id, year)
);

ALTER TABLE requisitions
    ADD COLUMN number           text,
    ADD COLUMN contract_months  integer CHECK (contract_months IS NULL OR contract_months BETWEEN 1 AND 60),
    ADD COLUMN job_description  text NOT NULL DEFAULT '' CHECK (char_length(job_description) <= 8000),
    ADD COLUMN qualifications   text NOT NULL DEFAULT '' CHECK (char_length(qualifications) <= 8000),
    ADD COLUMN approval_levels  smallint NOT NULL DEFAULT 1 CHECK (approval_levels BETWEEN 1 AND 2),
    ADD COLUMN approval_level   smallint NOT NULL DEFAULT 1 CHECK (approval_level BETWEEN 1 AND 2),
    ADD COLUMN level_entered_at timestamptz,
    ADD CONSTRAINT requisitions_approval_level_within CHECK (approval_level <= approval_levels);

WITH n AS (
    SELECT r.id, r.org_id, extract(year FROM r.created_at AT TIME ZONE o.timezone)::int AS y,
           row_number() OVER (PARTITION BY r.org_id, extract(year FROM r.created_at AT TIME ZONE o.timezone)
                              ORDER BY r.created_at, r.id) AS no
    FROM requisitions r JOIN organizations o ON o.id = r.org_id
), upd AS (
    UPDATE requisitions r
    SET number = 'PTK/' || n.y || '/' || CASE WHEN n.no < 10000 THEN lpad(n.no::text, 4, '0') ELSE n.no::text END
    FROM n WHERE n.id = r.id
    RETURNING r.id
)
INSERT INTO requisition_counters (org_id, year, last_no)
SELECT org_id, y, max(no) FROM n GROUP BY org_id, y;

UPDATE requisitions SET level_entered_at = submitted_at WHERE status = 'submitted' AND submitted_at IS NOT NULL;

ALTER TABLE requisitions ALTER COLUMN number SET NOT NULL;
ALTER TABLE requisitions ADD CONSTRAINT requisitions_org_id_number_key UNIQUE (org_id, number);

CREATE FUNCTION requisition_assign_number() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    y integer;
    n integer;
BEGIN
    IF NEW.number IS NOT NULL THEN
        RETURN NEW;
    END IF;
    SELECT extract(year FROM now() AT TIME ZONE o.timezone)::int INTO y FROM organizations o WHERE o.id = NEW.org_id;
    INSERT INTO requisition_counters (org_id, year, last_no) VALUES (NEW.org_id, y, 1)
    ON CONFLICT (org_id, year) DO UPDATE SET last_no = requisition_counters.last_no + 1
    RETURNING last_no INTO n;
    NEW.number := 'PTK/' || y || '/' || CASE WHEN n < 10000 THEN lpad(n::text, 4, '0') ELSE n::text END;
    RETURN NEW;
END $$;

CREATE TRIGGER requisitions_assign_number BEFORE INSERT ON requisitions
    FOR EACH ROW EXECUTE FUNCTION requisition_assign_number();

-- Amandemen PTK yang sudah disetujui: hanya menambah headcount (BRD 3.1 "kuota tidak boleh melebihi kebutuhan
-- yang disetujui tanpa approval tambahan"). Melewati approval bertingkat yang sama dengan PTK.
CREATE TABLE requisition_amendments (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id           uuid NOT NULL,
    requisition_id   uuid NOT NULL REFERENCES requisitions(id) ON DELETE RESTRICT,
    headcount_from   integer NOT NULL,
    headcount_to     integer NOT NULL CHECK (headcount_to BETWEEN 1 AND 1000),
    reason           text NOT NULL CHECK (char_length(reason) BETWEEN 10 AND 2000),
    status           text NOT NULL DEFAULT 'submitted' CHECK (status IN ('submitted', 'approved', 'rejected', 'cancelled')),
    requested_by     uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    approval_levels  smallint NOT NULL CHECK (approval_levels BETWEEN 1 AND 2),
    approval_level   smallint NOT NULL DEFAULT 1 CHECK (approval_level BETWEEN 1 AND 2),
    level_entered_at timestamptz NOT NULL DEFAULT now(),
    decided_at       timestamptz,
    version          integer NOT NULL DEFAULT 1,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    CHECK (headcount_to > headcount_from),
    CHECK (approval_level <= approval_levels),
    CHECK ((status IN ('approved', 'rejected', 'cancelled')) = (decided_at IS NOT NULL)),
    FOREIGN KEY (org_id, requisition_id) REFERENCES requisitions (org_id, id) ON DELETE RESTRICT
);
CREATE UNIQUE INDEX requisition_amendments_one_open ON requisition_amendments (requisition_id) WHERE status = 'submitted';
CREATE INDEX requisition_amendments_org_idx ON requisition_amendments (org_id, status, level_entered_at);

-- Jejak keputusan per level (PTK dan amandemennya). Bukti: tidak dapat diubah/dihapus.
CREATE TABLE requisition_approvals (
    id                   bigserial PRIMARY KEY,
    org_id               uuid NOT NULL,
    requisition_id       uuid NOT NULL REFERENCES requisitions(id) ON DELETE RESTRICT,
    amendment_id         uuid REFERENCES requisition_amendments(id) ON DELETE RESTRICT,
    level                smallint NOT NULL CHECK (level BETWEEN 1 AND 2),
    decision             text NOT NULL CHECK (decision IN ('approved', 'rejected')),
    decided_by           uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    decided_on_behalf_of uuid REFERENCES users(id) ON DELETE RESTRICT,
    note                 text NOT NULL DEFAULT '' CHECK (char_length(note) <= 2000),
    created_at           timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX requisition_approvals_req_idx ON requisition_approvals (requisition_id, id);
CREATE TRIGGER requisition_approvals_immutable BEFORE UPDATE OR DELETE ON requisition_approvals
    FOR EACH ROW EXECUTE FUNCTION forbid_mutation();

-- Keputusan lama (satu level) dipindahkan ke jejak agar riwayat PTK lama tetap terbaca.
INSERT INTO requisition_approvals (org_id, requisition_id, level, decision, decided_by, decided_on_behalf_of, note, created_at)
SELECT org_id, id, 1, status, decided_by, decided_on_behalf_of, left(decision_note, 2000), coalesce(decided_at, updated_at)
FROM requisitions
WHERE status IN ('approved', 'rejected') AND decided_by IS NOT NULL;

-- Riwayat perubahan konten (JD/kualifikasi) dan kuota lowongan yang sudah tayang (BRD 3.1 "harus berversi").
-- changes = {field: {from, to}}; notified = jumlah pelamar aktif yang diberi tahu.
CREATE TABLE job_content_versions (
    id          bigserial PRIMARY KEY,
    org_id      uuid NOT NULL,
    job_id      uuid NOT NULL REFERENCES job_openings(id) ON DELETE RESTRICT,
    job_version integer NOT NULL,
    kind        text NOT NULL CHECK (kind IN ('content', 'quota')),
    changes     jsonb NOT NULL,
    reason      text NOT NULL DEFAULT '' CHECK (char_length(reason) <= 2000),
    notified    integer NOT NULL DEFAULT 0 CHECK (notified >= 0),
    changed_by  uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX job_content_versions_job_idx ON job_content_versions (job_id, id DESC);
CREATE TRIGGER job_content_versions_immutable BEFORE UPDATE OR DELETE ON job_content_versions
    FOR EACH ROW EXECUTE FUNCTION forbid_mutation();

ALTER TABLE approval_sla_breaches DROP CONSTRAINT approval_sla_breaches_subject_type_check;
ALTER TABLE approval_sla_breaches ADD CONSTRAINT approval_sla_breaches_subject_type_check
    CHECK (subject_type IN ('application', 'requisition', 'requisition_amendment', 'history_review', 'objection'));

-- Level Manajemen. Bawaan hanya Super Admin (trigger permissions_grant_super_admin); pelanggan menetapkan pejabatnya
-- lewat peran kustom.
INSERT INTO permissions (key, description) VALUES
    ('requisitions.approve_mgmt', 'Menyetujui PTK dan amandemen di level Manajemen')
ON CONFLICT (key) DO NOTHING;
