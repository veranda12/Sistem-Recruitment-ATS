-- Pekerjaan 2-6: Offering/PKWT berversi + checklist onboarding (BRD 2.4, Bab 3 tahap 5-6, 3.5 HIRED, 7.8/K-07,
-- 8.5 Template Manager, UAT-07, model data Offer/Contract dan Onboarding).
-- * Template Offering Letter/PKWT/PKWTT: draf dapat diubah, setiap terbit = versi immutable; penerbit wajib orang lain
--   daripada penyunting draf terakhir (empat mata, dijaga CHECK).
-- * Offer per lamaran: dokumen dirender dan dibekukan saat dibuat (NIK TIDAK ikut tersimpan; placeholder {{nik}} diisi
--   saat dokumen dibuka), wajib disetujui orang lain sebelum terbit, kandidat mengonfirmasi secara elektronik (bukan
--   TTE), HR mencatat kontrak yang ditandatangani basah.
-- * Onboarding: data karyawan (nomor rekening/BPJS/NPWP dienkripsi, tampil 4 digit terakhir) + tugas checklist per track
--   yang disalin ke lamaran saat kandidat menerima offer.
-- * Tipe tahap workflow 'offering' = gerbang HIRED. Semua perubahan bersifat tambah; binary lama tetap jalan.

CREATE TABLE contract_template_drafts (
    org_id      uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
    kind        text NOT NULL CHECK (kind IN ('offering_letter', 'pkwt', 'pkwtt')),
    track       text NOT NULL DEFAULT '' CHECK (track = '' OR track ~ '^[A-Z0-9_]{2,32}$'),
    title       text NOT NULL CHECK (char_length(title) BETWEEN 3 AND 200),
    body        text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 20000),
    note        text NOT NULL DEFAULT '' CHECK (char_length(note) <= 500),
    updated_by  uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    updated_at  timestamptz NOT NULL DEFAULT now(),
    version     integer NOT NULL DEFAULT 1,
    PRIMARY KEY (org_id, kind, track)
);

CREATE TABLE contract_templates (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id        uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
    kind          text NOT NULL CHECK (kind IN ('offering_letter', 'pkwt', 'pkwtt')),
    track         text NOT NULL DEFAULT '' CHECK (track = '' OR track ~ '^[A-Z0-9_]{2,32}$'),
    version       integer NOT NULL CHECK (version > 0),
    title         text NOT NULL CHECK (char_length(title) BETWEEN 3 AND 200),
    body          text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 20000),
    note          text NOT NULL DEFAULT '' CHECK (char_length(note) <= 500),
    drafted_by    uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    published_by  uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    published_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (org_id, kind, track, version),
    CONSTRAINT contract_templates_four_eyes CHECK (drafted_by <> published_by)
);
CREATE TRIGGER contract_templates_append_only BEFORE UPDATE OR DELETE ON contract_templates
    FOR EACH ROW EXECUTE FUNCTION forbid_mutation();

-- Nomor offer: OL/<tahun>/<urut 4 digit> per organisasi per tahun (pola nomor PTK 0032).
CREATE TABLE offer_counters (
    org_id  uuid    NOT NULL,
    year    integer NOT NULL,
    last_no integer NOT NULL CHECK (last_no >= 1),
    PRIMARY KEY (org_id, year)
);

CREATE TABLE offers (
    id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id                uuid NOT NULL,
    application_id        uuid NOT NULL REFERENCES job_applications(id) ON DELETE RESTRICT,
    number                text NOT NULL,
    contract_type         text NOT NULL CHECK (contract_type IN ('pkwt', 'pkwtt')),
    contract_months       integer CHECK (contract_months BETWEEN 1 AND 60),
    join_date             date NOT NULL,
    end_date              date,
    respond_by            date NOT NULL,
    terms                 text NOT NULL CHECK (char_length(terms) BETWEEN 5 AND 2000),
    letter_template_id    uuid NOT NULL REFERENCES contract_templates(id) ON DELETE RESTRICT,
    contract_template_id  uuid NOT NULL REFERENCES contract_templates(id) ON DELETE RESTRICT,
    letter_body           text NOT NULL CHECK (char_length(letter_body) BETWEEN 1 AND 40000),
    contract_body         text NOT NULL CHECK (char_length(contract_body) BETWEEN 1 AND 40000),
    status                text NOT NULL DEFAULT 'pending_approval'
                          CHECK (status IN ('pending_approval', 'rejected', 'issued', 'accepted', 'declined', 'signed', 'withdrawn')),
    created_by            uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    decided_by            uuid REFERENCES users(id) ON DELETE RESTRICT,
    decided_at            timestamptz,
    decision_note         text NOT NULL DEFAULT '' CHECK (char_length(decision_note) <= 500),
    issued_at             timestamptz,
    responded_at          timestamptz,
    decline_reason        text NOT NULL DEFAULT '' CHECK (char_length(decline_reason) <= 500),
    signed_on             date,
    signed_ref            text NOT NULL DEFAULT '' CHECK (char_length(signed_ref) <= 100),
    signed_recorded_by    uuid REFERENCES users(id) ON DELETE RESTRICT,
    signed_recorded_at    timestamptz,
    withdrawn_reason      text NOT NULL DEFAULT '' CHECK (char_length(withdrawn_reason) <= 500),
    withdrawn_by          uuid REFERENCES users(id) ON DELETE RESTRICT,
    withdrawn_at          timestamptz,
    version               integer NOT NULL DEFAULT 1,
    created_at            timestamptz NOT NULL DEFAULT now(),
    updated_at            timestamptz NOT NULL DEFAULT now(),
    UNIQUE (org_id, number),
    CONSTRAINT offers_pkwt_months CHECK ((contract_type = 'pkwt') = (contract_months IS NOT NULL AND end_date IS NOT NULL)),
    CONSTRAINT offers_dates CHECK (respond_by <= join_date AND (end_date IS NULL OR end_date >= join_date)),
    CONSTRAINT offers_four_eyes CHECK (decided_by IS NULL OR decided_by <> created_by),
    CONSTRAINT offers_signed CHECK ((status = 'signed') = (signed_on IS NOT NULL AND signed_recorded_at IS NOT NULL))
);
-- Satu offer berjalan per lamaran; mengubah offer = tarik lalu buat baru.
CREATE UNIQUE INDEX offers_one_open ON offers (application_id) WHERE status IN ('pending_approval', 'issued', 'accepted', 'signed');
CREATE INDEX offers_app_idx ON offers (application_id, created_at DESC);
CREATE INDEX offers_pending_idx ON offers (org_id, created_at) WHERE status = 'pending_approval';

CREATE FUNCTION offer_assign_number() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    y integer;
    n integer;
BEGIN
    IF NEW.number IS NOT NULL AND NEW.number <> '' THEN
        RETURN NEW;
    END IF;
    SELECT extract(year FROM now() AT TIME ZONE o.timezone)::int INTO y FROM organizations o WHERE o.id = NEW.org_id;
    INSERT INTO offer_counters (org_id, year, last_no) VALUES (NEW.org_id, y, 1)
    ON CONFLICT (org_id, year) DO UPDATE SET last_no = offer_counters.last_no + 1
    RETURNING last_no INTO n;
    NEW.number := 'OL/' || y || '/' || CASE WHEN n < 10000 THEN lpad(n::text, 4, '0') ELSE n::text END;
    RETURN NEW;
END $$;

CREATE TRIGGER offers_assign_number BEFORE INSERT ON offers
    FOR EACH ROW EXECUTE FUNCTION offer_assign_number();

-- Master tugas onboarding per track ('' = semua track). Tidak dihapus, hanya dinonaktifkan.
CREATE TABLE onboarding_task_templates (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id      uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
    track       text NOT NULL DEFAULT '' CHECK (track = '' OR track ~ '^[A-Z0-9_]{2,32}$'),
    label       text NOT NULL CHECK (char_length(label) BETWEEN 3 AND 200),
    description text NOT NULL DEFAULT '' CHECK (char_length(description) <= 500),
    required    boolean NOT NULL DEFAULT true,
    active      boolean NOT NULL DEFAULT true,
    sort_order  integer NOT NULL DEFAULT 0,
    version     integer NOT NULL DEFAULT 1,
    created_by  uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    updated_by  uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX onboarding_task_templates_org_idx ON onboarding_task_templates (org_id, track, sort_order);

-- Tugas onboarding per lamaran: salinan master saat kandidat menerima offer, agar perubahan master tidak mengubah
-- onboarding yang sedang berjalan.
CREATE TABLE onboarding_tasks (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id         uuid NOT NULL,
    application_id uuid NOT NULL REFERENCES job_applications(id) ON DELETE RESTRICT,
    template_id    uuid NOT NULL REFERENCES onboarding_task_templates(id) ON DELETE RESTRICT,
    label          text NOT NULL,
    description    text NOT NULL DEFAULT '',
    required       boolean NOT NULL,
    sort_order     integer NOT NULL DEFAULT 0,
    done_at        timestamptz,
    done_by        uuid REFERENCES users(id) ON DELETE RESTRICT,
    note           text NOT NULL DEFAULT '' CHECK (char_length(note) <= 500),
    version        integer NOT NULL DEFAULT 1,
    created_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (application_id, template_id),
    CHECK ((done_at IS NULL) = (done_by IS NULL))
);

-- Data karyawan dari kandidat. Nomor rekening, BPJS TK/Kes, dan NPWP disimpan terenkripsi (AES-256-GCM, kunci NIK,
-- AAD berbeda) sebagai satu blob JSON; kolom *_last4 untuk tampilan tersamar.
CREATE TABLE onboarding_profiles (
    application_id         uuid PRIMARY KEY REFERENCES job_applications(id) ON DELETE RESTRICT,
    org_id                 uuid NOT NULL,
    bank_name              text NOT NULL DEFAULT '' CHECK (char_length(bank_name) <= 100),
    bank_account_holder    text NOT NULL DEFAULT '' CHECK (char_length(bank_account_holder) <= 150),
    bank_account_last4     text NOT NULL DEFAULT '' CHECK (bank_account_last4 = '' OR bank_account_last4 ~ '^[0-9]{4}$'),
    bpjs_tk_last4          text NOT NULL DEFAULT '' CHECK (bpjs_tk_last4 = '' OR bpjs_tk_last4 ~ '^[0-9]{4}$'),
    bpjs_kes_last4         text NOT NULL DEFAULT '' CHECK (bpjs_kes_last4 = '' OR bpjs_kes_last4 ~ '^[0-9]{4}$'),
    npwp_last4             text NOT NULL DEFAULT '' CHECK (npwp_last4 = '' OR npwp_last4 ~ '^[0-9]{4}$'),
    sensitive_ciphertext   bytea,
    sensitive_nonce        bytea CHECK (sensitive_nonce IS NULL OR length(sensitive_nonce) = 12),
    key_version            integer,
    uniform_size           text NOT NULL DEFAULT '' CHECK (uniform_size IN ('', 'XS', 'S', 'M', 'L', 'XL', 'XXL', 'XXXL')),
    shoe_size              smallint CHECK (shoe_size BETWEEN 34 AND 50),
    emergency_name         text NOT NULL DEFAULT '' CHECK (char_length(emergency_name) <= 100),
    emergency_relation     text NOT NULL DEFAULT '' CHECK (char_length(emergency_relation) <= 50),
    emergency_phone        text NOT NULL DEFAULT '' CHECK (emergency_phone = '' OR emergency_phone ~ '^\+?[0-9]{8,15}$'),
    version                integer NOT NULL DEFAULT 1,
    created_at             timestamptz NOT NULL DEFAULT now(),
    updated_at             timestamptz NOT NULL DEFAULT now(),
    CHECK ((sensitive_ciphertext IS NULL) = (sensitive_nonce IS NULL) AND (sensitive_ciphertext IS NULL) = (key_version IS NULL))
);

-- Tipe tahap 'offering' untuk materialisasi workflow_stages.
ALTER TABLE workflow_stages DROP CONSTRAINT workflow_stages_type_check;
ALTER TABLE workflow_stages ADD CONSTRAINT workflow_stages_type_check
    CHECK (type IN ('screening', 'interview', 'assessment', 'approval', 'decision', 'terminal', 'mcu', 'offering'));

INSERT INTO permissions (key, description) VALUES
    ('offers.manage', 'Membuat, menarik, dan mencatat tanda tangan offering/kontrak'),
    ('offers.approve', 'Menyetujui offering/kontrak sebelum terbit ke kandidat (empat mata)'),
    ('offers.templates', 'Menyunting draf template Offering/PKWT/PKWTT dan checklist onboarding'),
    ('offers.templates_publish', 'Menerbitkan versi template Offering/PKWT/PKWTT (HR Manager/Legal, empat mata)'),
    ('onboarding.manage', 'Melihat data karyawan tersamar dan menyelesaikan tugas onboarding'),
    ('onboarding.reveal', 'Membuka nomor rekening/BPJS/NPWP lengkap dengan alasan (diaudit)')
ON CONFLICT (key) DO NOTHING;
INSERT INTO role_permissions (role_id, permission_key)
SELECT r.id, p.key FROM roles r CROSS JOIN (VALUES ('offers.manage'), ('offers.templates'), ('onboarding.manage')) AS p(key)
WHERE r.system AND r.key = 'hr_admin'
ON CONFLICT DO NOTHING;
