-- Track sebagai master data yang dapat ditambah admin (Pekerjaan 2-9, BRD "minimal OPERATOR, STAFF/PROFESSIONAL,
-- MT_S1_D4"). Sebelumnya CHECK tiga nilai di setiap tabel. Aturan khusus MT kini atribut data, bukan kode:
--   min_education            = syarat pendidikan minimal wajib bagi lowongan track ini (MT: S1_D4)
--   requires_track_workflow  = lowongan wajib memakai workflow ber-track yang sama (MT: true)
-- Kode tidak dapat diubah dan track tidak dapat dihapus (FK dari data rekrutmen); track nonaktif tidak dapat dipilih
-- untuk data baru, data lama tetap sah. Kompatibel mundur: tiga kode lama tetap ada, binary lama tetap berjalan.
-- assessment_batteries (modul ujian Developer 1) sengaja tidak diubah: tetap CHECK tiga nilai.

CREATE TABLE tracks (
    org_id                  uuid        NOT NULL REFERENCES organizations (id),
    code                    text        NOT NULL CHECK (code ~ '^[A-Z][A-Z0-9_]{1,31}$'),
    name                    text        NOT NULL CHECK (length(btrim(name)) BETWEEN 2 AND 80),
    program_label           text        NOT NULL CHECK (length(btrim(program_label)) BETWEEN 2 AND 120),
    description             text        NOT NULL DEFAULT '' CHECK (length(description) <= 500),
    min_education           text        CHECK (min_education IS NULL OR min_education IN ('SMA_SMK', 'D3', 'S1_D4', 'S2')),
    requires_track_workflow boolean     NOT NULL DEFAULT false,
    sort_order              integer     NOT NULL DEFAULT 100 CHECK (sort_order BETWEEN 0 AND 9999),
    active                  boolean     NOT NULL DEFAULT true,
    version                 integer     NOT NULL DEFAULT 1,
    created_by              uuid        REFERENCES users (id),
    updated_by              uuid        REFERENCES users (id),
    created_at              timestamptz NOT NULL DEFAULT now(),
    updated_at              timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, code)
);

-- Tiga track bawaan. Satu sumber untuk organisasi yang sudah ada (di bawah) dan yang dibuat kemudian (trigger).
CREATE FUNCTION insert_default_tracks(p_org uuid) RETURNS void
LANGUAGE sql AS $$
    INSERT INTO tracks (org_id, code, name, program_label, description, min_education, requires_track_workflow, sort_order)
    VALUES
        (p_org, 'OPERATOR', 'Operator', 'Operator / Umum', 'Rekrutmen massal operator produksi; tes lewat HP.', NULL, false, 10),
        (p_org, 'STAFF', 'Staff', 'Staff / Professional', 'Staf dan profesional; tes kompetensi.', NULL, false, 20),
        (p_org, 'MT_S1_D4', 'Management Trainee S1/D4', 'Management Trainee S1/D4',
         'Program MT lulusan S1/D4; tes lewat laptop/PC dan tiga tahap interview.', 'S1_D4', true, 30)
    ON CONFLICT (org_id, code) DO NOTHING
$$;

SELECT insert_default_tracks(id) FROM organizations;

CREATE FUNCTION organizations_default_tracks() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    PERFORM insert_default_tracks(NEW.id);
    RETURN NEW;
END
$$;

CREATE TRIGGER organizations_default_tracks AFTER INSERT ON organizations
    FOR EACH ROW EXECUTE FUNCTION organizations_default_tracks();

-- Ganti CHECK tiga nilai dengan FK ke master. NOT VALID lalu VALIDATE: tidak mengunci tabel lama untuk tulis selama validasi.
ALTER TABLE requisitions DROP CONSTRAINT requisitions_track_check,
    ADD CONSTRAINT requisitions_track_fk FOREIGN KEY (org_id, track) REFERENCES tracks (org_id, code) NOT VALID;
ALTER TABLE requisitions VALIDATE CONSTRAINT requisitions_track_fk;

ALTER TABLE job_openings DROP CONSTRAINT job_openings_track_check,
    ADD CONSTRAINT job_openings_track_fk FOREIGN KEY (org_id, track) REFERENCES tracks (org_id, code) NOT VALID;
ALTER TABLE job_openings VALIDATE CONSTRAINT job_openings_track_fk;

ALTER TABLE workflows DROP CONSTRAINT workflows_track_check,
    ADD CONSTRAINT workflows_track_fk FOREIGN KEY (org_id, track) REFERENCES tracks (org_id, code) NOT VALID;
ALTER TABLE workflows VALIDATE CONSTRAINT workflows_track_fk;

ALTER TABLE announcements DROP CONSTRAINT announcements_target_track_check,
    ADD CONSTRAINT announcements_target_track_fk FOREIGN KEY (org_id, target_track) REFERENCES tracks (org_id, code) NOT VALID;
ALTER TABLE announcements VALIDATE CONSTRAINT announcements_target_track_fk;

ALTER TABLE former_employees DROP CONSTRAINT former_employees_affected_track_check,
    ADD CONSTRAINT former_employees_affected_track_fk FOREIGN KEY (org_id, affected_track) REFERENCES tracks (org_id, code) NOT VALID;
ALTER TABLE former_employees VALIDATE CONSTRAINT former_employees_affected_track_fk;
