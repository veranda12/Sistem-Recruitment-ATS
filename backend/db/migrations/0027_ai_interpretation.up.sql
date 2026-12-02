-- Pekerjaan 1-5 (BRD K-16, UAT-40/41/42): interpretasi AI hasil psikotes oleh LLM lokal (Ollama). Bawaan mati: harus
-- dikonfigurasi di server (AI_OLLAMA_URL) dan dinyalakan per track lewat pengaturan ai.enabled.psikotes.<TRACK>.
-- Narasi hanya bahan peninjau: tidak pernah mengubah skor, status lulus, atau tahap lamaran.

INSERT INTO permissions (key, description) VALUES ('ai.interpretation', 'Meminta dan meninjau interpretasi AI hasil psikotes')
ON CONFLICT (key) DO NOTHING;
INSERT INTO role_permissions (role_id, permission_key)
SELECT id, 'ai.interpretation' FROM roles WHERE system AND key = 'hr_admin'
ON CONFLICT DO NOTHING;

-- input = ringkasan skor/metrik tanpa identitas kandidat (yang dikirim ke model lokal). pending -> done|failed sekali,
-- setelah itu baris tidak berubah. Interpretasi ulang membuat baris baru (riwayat tetap).
CREATE TABLE ai_interpretations (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id          uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
    attempt_id      uuid NOT NULL REFERENCES exam_attempts(id) ON DELETE RESTRICT,
    status          text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'done', 'failed')),
    input           jsonb NOT NULL,
    narrative       text CHECK (narrative IS NULL OR length(narrative) <= 20000),
    model           text,
    prompt_version  integer NOT NULL,
    error           text CHECK (error IS NULL OR length(error) <= 500),
    created_by      uuid REFERENCES users(id) ON DELETE RESTRICT,
    created_at      timestamptz NOT NULL DEFAULT now(),
    completed_at    timestamptz,
    CHECK ((status = 'pending') = (completed_at IS NULL)),
    CHECK ((status = 'done') = (narrative IS NOT NULL))
);
CREATE INDEX ai_interpretations_attempt_idx ON ai_interpretations (attempt_id, created_at DESC);

CREATE FUNCTION ai_interpretations_guard() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        RAISE EXCEPTION 'ai_interpretations tidak dapat dihapus';
    END IF;
    IF OLD.status <> 'pending' OR NEW.status NOT IN ('done', 'failed')
       OR NEW.id <> OLD.id OR NEW.org_id <> OLD.org_id OR NEW.attempt_id <> OLD.attempt_id
       OR NEW.input IS DISTINCT FROM OLD.input OR NEW.prompt_version <> OLD.prompt_version
       OR NEW.created_by IS DISTINCT FROM OLD.created_by OR NEW.created_at <> OLD.created_at THEN
        RAISE EXCEPTION 'ai_interpretations hanya boleh berubah dari pending ke done atau failed';
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER ai_interpretations_guard BEFORE UPDATE OR DELETE ON ai_interpretations
    FOR EACH ROW EXECUTE FUNCTION ai_interpretations_guard();

-- Catatan peninjau (setuju/tidak setuju) atas narasi; append-only.
CREATE TABLE ai_interpretation_reviews (
    id                 bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    org_id             uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
    interpretation_id  uuid NOT NULL REFERENCES ai_interpretations(id) ON DELETE RESTRICT,
    verdict            text NOT NULL CHECK (verdict IN ('setuju', 'tidak_setuju')),
    note               text NOT NULL DEFAULT '' CHECK (length(note) <= 2000),
    reviewer_id        uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at         timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ai_interpretation_reviews_idx ON ai_interpretation_reviews (interpretation_id, id);
CREATE TRIGGER ai_interpretation_reviews_append_only BEFORE UPDATE OR DELETE ON ai_interpretation_reviews
    FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
