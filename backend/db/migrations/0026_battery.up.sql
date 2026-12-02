-- Pekerjaan 1-4 (BRD K-08, UAT-39/40): Assessment Battery dan generator soal per peserta.

-- Generator: aturan ambil per kelompok soal ([{"group": "...", "count": n}]). NULL = semua soal paket (perilaku lama).
-- Kelompok soal disimpan di question_versions.config ("group"). Kolom baru di tabel immutable tidak menulis ulang baris.
ALTER TABLE exam_package_versions ADD COLUMN draw_rules jsonb;

-- Nilai tinjauan manusia untuk hasil yang wajib ditinjau (Kraepelin, hasil bertanda). Dipakai battery sebagai nilai subtes.
ALTER TABLE exam_results
    ADD COLUMN manual_score    numeric(5,2) CHECK (manual_score BETWEEN 0 AND 100),
    ADD COLUMN manual_category text CHECK (manual_category IN ('kurang', 'cukup', 'baik', 'baik_sekali')),
    ADD COLUMN manual_by       uuid REFERENCES users(id) ON DELETE RESTRICT,
    ADD COLUMN manual_at       timestamptz,
    ADD CONSTRAINT exam_results_manual_complete CHECK ((manual_score IS NULL) = (manual_category IS NULL));

CREATE TABLE assessment_batteries (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id      uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
    key         text NOT NULL CHECK (key ~ '^[a-z0-9-]{2,60}$'),
    name        text NOT NULL CHECK (length(name) BETWEEN 2 AND 200),
    track       text CHECK (track IN ('OPERATOR', 'STAFF', 'MT_S1_D4')),
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (org_id, key),
    UNIQUE (org_id, id)
);

-- components: [{"packageKey": "...", "weight": n, "cutoff": n}]; versi immutable seperti versi paket.
CREATE TABLE battery_versions (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id        uuid NOT NULL,
    battery_id    uuid NOT NULL,
    version_no    integer NOT NULL CHECK (version_no > 0),
    components    jsonb NOT NULL,
    pass_score    numeric(5,2) NOT NULL CHECK (pass_score BETWEEN 0 AND 100),
    published_by  uuid REFERENCES users(id) ON DELETE RESTRICT,
    published_at  timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (org_id, battery_id) REFERENCES assessment_batteries (org_id, id) ON DELETE RESTRICT,
    UNIQUE (battery_id, version_no)
);
CREATE TRIGGER battery_versions_immutable BEFORE UPDATE OR DELETE ON battery_versions
    FOR EACH ROW EXECUTE FUNCTION forbid_mutation();

-- Hasil battery per lamaran: dihitung sekali saat semua subtes lengkap, lalu tidak berubah (event workflow sekali).
CREATE TABLE battery_results (
    id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id              uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
    application_id      uuid NOT NULL REFERENCES job_applications(id) ON DELETE RESTRICT,
    battery_version_id  uuid NOT NULL REFERENCES battery_versions(id) ON DELETE RESTRICT,
    score               numeric(5,2) NOT NULL,
    passed              boolean NOT NULL,
    components          jsonb NOT NULL,
    computed_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (application_id, battery_version_id)
);
CREATE TRIGGER battery_results_immutable BEFORE UPDATE OR DELETE ON battery_results
    FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
