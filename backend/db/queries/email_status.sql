-- Pekerjaan 2-10 bagian c: status penyedia email, kirim ulang, ringkasan per template.

-- name: DeliveryByProviderID :one
SELECT * FROM email_deliveries WHERE org_id = @org_id AND provider_id = @provider_id AND channel = 'email'
ORDER BY created_at DESC LIMIT 1;

-- name: GetDelivery :one
SELECT * FROM email_deliveries WHERE id = $1;

-- name: LockDelivery :one
SELECT * FROM email_deliveries WHERE id = @id AND org_id = @org_id FOR UPDATE;

-- name: InsertDeliveryEvent :execrows
-- Event yang sama dari penyedia (external_id) hanya dicatat sekali: kiriman ulang webhook aman.
INSERT INTO email_delivery_events (org_id, delivery_id, kind, code, source, external_id, client_id, recorded_by, occurred_at)
VALUES (@org_id, @delivery_id, @kind, sqlc.narg(code), @source, sqlc.narg(external_id), sqlc.narg(client_id), sqlc.narg(recorded_by), @occurred_at)
ON CONFLICT (delivery_id, external_id) WHERE external_id IS NOT NULL DO NOTHING;

-- name: RaiseProviderStatus :exec
-- Status penyedia hanya naik peringkat (deferred < delivered < bounced < complaint): event yang datang terlambat atau
-- tidak berurutan tidak menurunkan status.
UPDATE email_deliveries d SET provider_status = @kind::text, provider_status_at = @occurred_at::timestamptz,
       bounce_code = CASE WHEN @kind::text IN ('bounced', 'complaint', 'deferred') THEN sqlc.narg(code)::text ELSE d.bounce_code END
WHERE d.id = @id AND (d.provider_status IS NULL OR
      array_position(ARRAY['deferred', 'delivered', 'bounced', 'complaint'], @kind::text)
      >= array_position(ARRAY['deferred', 'delivered', 'bounced', 'complaint'], d.provider_status));

-- name: ListDeliveryEvents :many
SELECT e.id, e.kind, e.code, e.source, e.occurred_at, e.received_at, u.display_name AS recorded_by_name, ic.name AS client_name
FROM email_delivery_events e LEFT JOIN users u ON u.id = e.recorded_by LEFT JOIN integration_clients ic ON ic.id = e.client_id
WHERE e.delivery_id = @delivery_id
ORDER BY e.id;

-- name: ListDeliveriesByUser :many
SELECT d.id, d.channel, d.template_key, d.status, d.provider_status, d.provider_status_at, d.bounce_code, d.attempts,
       d.last_error, d.created_at, d.sent_at, d.resend_of, ru.display_name AS resent_by_name
FROM email_deliveries d LEFT JOIN users ru ON ru.id = d.resent_by
WHERE d.org_id = @org_id AND d.to_user_id = @user_id
ORDER BY d.created_at DESC LIMIT 100;

-- name: OutboxEventByID :one
SELECT * FROM outbox WHERE id = $1;

-- name: PendingResendExists :one
SELECT EXISTS (SELECT 1 FROM outbox WHERE topic = 'notify.resend' AND status = 'pending' AND payload->>'deliveryId' = (@delivery_id::uuid)::text);

-- name: BeginResendDelivery :one
INSERT INTO email_deliveries (org_id, event_id, template_key, to_user_id, to_address, attempts, resend_of, resent_by)
VALUES (@org_id, @event_id, @template_key, @to_user_id, @to_address, 1, @resend_of, @resent_by)
ON CONFLICT (event_id, template_key, to_address)
DO UPDATE SET attempts = email_deliveries.attempts + 1
RETURNING id, status, attempts;

-- name: DeliverySummary :many
SELECT d.template_key, d.channel,
       count(*)::int AS total,
       count(*) FILTER (WHERE d.status = 'sent')::int AS sent,
       count(*) FILTER (WHERE d.status = 'failed')::int AS failed,
       count(*) FILTER (WHERE d.status = 'ambiguous')::int AS ambiguous,
       count(*) FILTER (WHERE d.status = 'pending')::int AS pending,
       count(*) FILTER (WHERE d.provider_status = 'delivered')::int AS delivered,
       count(*) FILTER (WHERE d.provider_status = 'deferred')::int AS deferred,
       count(*) FILTER (WHERE d.provider_status = 'bounced')::int AS bounced,
       count(*) FILTER (WHERE d.provider_status = 'complaint')::int AS complaint,
       count(*) FILTER (WHERE d.resend_of IS NOT NULL)::int AS resent
FROM email_deliveries d
WHERE d.org_id = @org_id AND d.created_at >= @since
GROUP BY d.template_key, d.channel
ORDER BY total DESC, d.template_key;

-- name: InsertEmailEventsClient :one
INSERT INTO integration_clients (org_id, name, token_hash, token_hint, created_by, purpose)
VALUES (@org_id, @name, @token_hash, @token_hint, @created_by, 'email_events')
RETURNING *;
