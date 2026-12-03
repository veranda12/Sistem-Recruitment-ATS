-- Pekerjaan 2-10 bagian c: status pengiriman dari penyedia email, kirim ulang per kandidat, ringkasan per template
-- (BRD 2.5, K-02, K-09, UAT-11).
-- * email_deliveries.status tetap hasil kirim ATS (pending/sent/failed/ambiguous). Status dari penyedia disimpan di kolom
--   baru provider_status (delivered/deferred/bounced/complaint) dan hanya naik peringkat; rinciannya di
--   email_delivery_events (append-only, tanpa data pribadi: kode dibatasi pola tanpa spasi dan tanpa @).
-- * Kirim ulang membuat baris pengiriman baru (event outbox baru) yang menunjuk baris asal (resend_of).
-- * integration_clients.purpose memisahkan token HRIS (atsh_) dari token penerima event email (atse_).
-- Kompatibel mundur: kolom baru nullable/berdefault, tabel baru, izin baru; binary lama tidak membacanya dan hanya
-- menerima token berawalan atsh_ untuk API HRIS.

ALTER TABLE email_deliveries
    ADD COLUMN provider_status text CHECK (provider_status IN ('delivered', 'deferred', 'bounced', 'complaint')),
    ADD COLUMN provider_status_at timestamptz,
    ADD COLUMN bounce_code text CHECK (bounce_code ~ '^[A-Za-z0-9._:-]{1,40}$'),
    ADD COLUMN resend_of uuid REFERENCES email_deliveries(id) ON DELETE RESTRICT,
    ADD COLUMN resent_by uuid REFERENCES users(id) ON DELETE RESTRICT,
    ADD CONSTRAINT email_deliveries_resend CHECK ((resend_of IS NULL) = (resent_by IS NULL));
CREATE INDEX email_deliveries_provider_idx ON email_deliveries (provider_id) WHERE provider_id IS NOT NULL;
CREATE INDEX email_deliveries_user_idx ON email_deliveries (to_user_id, created_at DESC);
CREATE INDEX email_deliveries_created_idx ON email_deliveries (org_id, created_at);

CREATE TABLE email_delivery_events (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    org_id       uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
    delivery_id  uuid NOT NULL REFERENCES email_deliveries(id) ON DELETE RESTRICT,
    kind         text NOT NULL CHECK (kind IN ('delivered', 'deferred', 'bounced', 'complaint')),
    code         text CHECK (code ~ '^[A-Za-z0-9._:-]{1,40}$'),
    source       text NOT NULL CHECK (source IN ('webhook', 'manual')),
    external_id  text CHECK (char_length(external_id) BETWEEN 1 AND 200),
    client_id    uuid REFERENCES integration_clients(id) ON DELETE RESTRICT,
    recorded_by  uuid REFERENCES users(id) ON DELETE RESTRICT,
    occurred_at  timestamptz NOT NULL,
    received_at  timestamptz NOT NULL DEFAULT now(),
    CHECK ((source = 'webhook') = (client_id IS NOT NULL AND recorded_by IS NULL)),
    CHECK ((source = 'manual') = (recorded_by IS NOT NULL))
);
CREATE UNIQUE INDEX email_delivery_events_dedup ON email_delivery_events (delivery_id, external_id) WHERE external_id IS NOT NULL;
CREATE INDEX email_delivery_events_delivery_idx ON email_delivery_events (delivery_id, id);
CREATE TRIGGER email_delivery_events_immutable BEFORE UPDATE OR DELETE ON email_delivery_events
    FOR EACH ROW EXECUTE FUNCTION forbid_mutation();

ALTER TABLE integration_clients
    ADD COLUMN purpose text NOT NULL DEFAULT 'hris' CHECK (purpose IN ('hris', 'email_events'));

INSERT INTO permissions (key, description) VALUES
    ('deliveries.resend', 'Mengirim ulang email ke kandidat dalam scope')
ON CONFLICT DO NOTHING;
INSERT INTO role_permissions (role_id, permission_key)
SELECT r.id, 'deliveries.resend' FROM roles r WHERE r.key = 'hr_admin'
ON CONFLICT DO NOTHING;
