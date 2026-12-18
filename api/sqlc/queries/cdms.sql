-- name: AcquireProductLock :exec
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg(product_id)::text, 0));

-- name: GetProductByID :one
SELECT
  product_id,
  sku,
  name,
  description,
  price::text AS price,
  stock_quantity,
  status,
  version,
  updated_at,
  ingested_at,
  last_channel,
  content_hash
FROM app.products
WHERE product_id = sqlc.arg(product_id)::text;

-- name: InsertProduct :exec
INSERT INTO app.products (
  product_id,
  sku,
  name,
  description,
  price,
  stock_quantity,
  status,
  version,
  updated_at,
  last_channel,
  content_hash
) VALUES (
  sqlc.arg(product_id)::text,
  sqlc.arg(sku)::text,
  sqlc.arg(name)::text,
  sqlc.arg(description)::text,
  sqlc.arg(price)::text::numeric,
  sqlc.arg(stock_quantity)::integer,
  sqlc.arg(status)::text,
  sqlc.arg(version)::integer,
  sqlc.arg(updated_at)::timestamptz,
  sqlc.arg(last_channel)::text,
  sqlc.arg(content_hash)::text
);

-- name: UpdateProduct :exec
UPDATE app.products
SET
  sku = sqlc.arg(sku)::text,
  name = sqlc.arg(name)::text,
  description = sqlc.arg(description)::text,
  price = sqlc.arg(price)::text::numeric,
  stock_quantity = sqlc.arg(stock_quantity)::integer,
  status = sqlc.arg(status)::text,
  version = sqlc.arg(version)::integer,
  updated_at = sqlc.arg(updated_at)::timestamptz,
  ingested_at = now(),
  last_channel = sqlc.arg(last_channel)::text,
  content_hash = sqlc.arg(content_hash)::text
WHERE product_id = sqlc.arg(product_id)::text;

-- name: InsertProductChange :one
INSERT INTO app.product_changes (
  change_key,
  product_id,
  version,
  content_hash,
  channel,
  event_id,
  source_updated_at
) VALUES (
  sqlc.arg(change_key)::text,
  sqlc.arg(product_id)::text,
  sqlc.arg(version)::integer,
  sqlc.arg(content_hash)::text,
  sqlc.arg(channel)::text,
  sqlc.arg(event_id)::text,
  sqlc.arg(source_updated_at)::timestamptz
)
RETURNING id::text AS id;

-- name: InsertIngestionEvent :exec
INSERT INTO app.ingestion_events (
  channel,
  result,
  product_id,
  version,
  change_key,
  message
) VALUES (
  sqlc.arg(channel)::text,
  sqlc.arg(result)::text,
  sqlc.arg(product_id)::text,
  sqlc.arg(version)::integer,
  sqlc.arg(change_key)::text,
  sqlc.arg(message)::text
);

-- name: CountProducts :one
SELECT COUNT(*)::bigint AS total
FROM app.products
WHERE
  sqlc.arg(search)::text = ''
  OR (name || ' ' || sku || ' ' || product_id) ILIKE '%' || sqlc.arg(search)::text || '%';

-- name: ListProducts :many
SELECT
  product_id,
  sku,
  name,
  description,
  price::text AS price,
  stock_quantity,
  status,
  version,
  updated_at,
  ingested_at,
  last_channel
FROM app.products
WHERE
  sqlc.arg(search)::text = ''
  OR (name || ' ' || sku || ' ' || product_id) ILIKE '%' || sqlc.arg(search)::text || '%'
ORDER BY updated_at DESC, product_id ASC
LIMIT sqlc.arg(limit_count)::integer
OFFSET sqlc.arg(offset_count)::integer;

-- name: CountChanges :one
SELECT COUNT(*)::bigint AS total
FROM app.product_changes
WHERE sqlc.arg(channel)::text = '' OR channel = sqlc.arg(channel)::text;

-- name: ListChanges :many
SELECT
  c.id::text AS id,
  c.change_key,
  c.product_id,
  p.name AS product_name,
  p.sku,
  c.version,
  c.content_hash,
  c.channel,
  c.event_id,
  c.source_updated_at,
  c.received_at
FROM app.product_changes c
JOIN app.products p ON p.product_id = c.product_id
WHERE sqlc.arg(channel)::text = '' OR c.channel = sqlc.arg(channel)::text
ORDER BY c.received_at DESC, c.id DESC
LIMIT sqlc.arg(limit_count)::integer
OFFSET sqlc.arg(offset_count)::integer;

-- name: CountChangesByChannel :many
SELECT channel, COUNT(*)::bigint AS total
FROM app.product_changes
GROUP BY channel;

-- name: CountIngestionEvents :one
SELECT COUNT(*)::bigint AS total
FROM app.ingestion_events
WHERE
  (sqlc.arg(channel)::text = '' OR channel = sqlc.arg(channel)::text)
  AND (sqlc.arg(result)::text = '' OR result = sqlc.arg(result)::text);

-- name: ListIngestionEvents :many
SELECT
  id,
  channel,
  result,
  product_id,
  version,
  change_key,
  message,
  created_at
FROM app.ingestion_events
WHERE
  (sqlc.arg(channel)::text = '' OR channel = sqlc.arg(channel)::text)
  AND (sqlc.arg(result)::text = '' OR result = sqlc.arg(result)::text)
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(limit_count)::integer
OFFSET sqlc.arg(offset_count)::integer;

-- name: CountIngestionEventsByResult :many
SELECT result, COUNT(*)::bigint AS total
FROM app.ingestion_events
GROUP BY result;

-- name: GetPollingState :one
SELECT watermark, last_success_at, updated_at
FROM app.polling_state
WHERE id = 1;

-- name: UpdatePollingState :exec
UPDATE app.polling_state
SET
  watermark = sqlc.arg(watermark)::timestamptz,
  last_success_at = now(),
  updated_at = now()
WHERE id = 1;

-- name: InsertPollingRun :one
INSERT INTO app.polling_runs (
  trigger,
  status,
  started_at,
  finished_at,
  pages,
  fetched,
  accepted,
  duplicate,
  stale,
  conflict,
  failed,
  error_message,
  watermark
) VALUES (
  sqlc.arg(trigger)::text,
  sqlc.arg(status)::text,
  sqlc.arg(started_at)::timestamptz,
  sqlc.arg(finished_at)::timestamptz,
  sqlc.arg(pages)::integer,
  sqlc.arg(fetched)::integer,
  sqlc.arg(accepted)::integer,
  sqlc.arg(duplicate)::integer,
  sqlc.arg(stale)::integer,
  sqlc.arg(conflict)::integer,
  sqlc.arg(failed)::integer,
  sqlc.arg(error_message)::text,
  sqlc.arg(watermark)::timestamptz
)
RETURNING id::text AS id;

-- name: ListPollingRuns :many
SELECT
  id::text AS id,
  trigger,
  status,
  started_at,
  finished_at,
  pages,
  fetched,
  accepted,
  duplicate,
  stale,
  conflict,
  failed,
  error_message,
  watermark
FROM app.polling_runs
ORDER BY started_at DESC, id DESC
LIMIT sqlc.arg(limit_count)::integer;
