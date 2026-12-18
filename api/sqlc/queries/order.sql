-- name: CreateOrder :one
INSERT INTO app.orders (user_id, total_amount)
VALUES (sqlc.arg(user_id)::text::uuid, sqlc.arg(total_amount)::text::numeric)
RETURNING
  id::text AS id,
  user_id::text AS user_id,
  total_amount::text AS total_amount,
  status,
  created_at;

-- name: GetOrder :one
SELECT
  id::text AS id,
  user_id::text AS user_id,
  total_amount::text AS total_amount,
  status,
  created_at
FROM app.orders
WHERE id = sqlc.arg(id)::text::uuid;

-- name: InsertIdempotencyOrder :one
INSERT INTO app.idempotency_orders (idempotency_key, user_id, request_hash, status)
VALUES (
  sqlc.arg(idempotency_key)::text,
  sqlc.arg(user_id)::text::uuid,
  sqlc.arg(request_hash)::text,
  'processing'
)
ON CONFLICT (user_id, idempotency_key) DO NOTHING
RETURNING id::text AS id;

-- name: GetIdempotencyOrder :one
SELECT
  id::text AS id,
  idempotency_key,
  user_id::text AS user_id,
  request_hash,
  COALESCE(order_id::text, ''::text)::text AS order_id,
  COALESCE(response::text, ''::text)::text AS response,
  status
FROM app.idempotency_orders
WHERE user_id = sqlc.arg(user_id)::text::uuid
  AND idempotency_key = sqlc.arg(idempotency_key)::text;

-- name: CompleteIdempotencyOrder :execrows
UPDATE app.idempotency_orders
SET order_id = sqlc.arg(order_id)::text::uuid,
    response = sqlc.arg(response)::text::jsonb,
    status = 'completed',
    updated_at = now()
WHERE id = sqlc.arg(id)::text::uuid
  AND status = 'processing';
