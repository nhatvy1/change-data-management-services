# Engineering Decisions (ADR-style summary)

## D1. Go + Gin monolith, PostgreSQL only

Kept the existing Go/Gin/pgx scaffold to avoid adding platforms. One CDMS process, one emulator process, one DB.
No Kafka/Redis/queue: single-machine demo does not need them, and database constraints give the core invariant.
Trade-off: synchronous DB work caps throughput and long batches hold HTTP requests; acceptable for prototype.

## D2. Change identity = `(product_id, version)`

The source contract gives a monotonically increasing version per product and no cross-channel event ID.
`change_key = product_id + ":" + version`; canonical SHA-256 content hash distinguishes duplicate vs conflict.
Trade-off: a source that reuses a version for different content produces a conflict; source must bump version
for every real change (emulator does).

## D3. "No old data" = current-state table + metadata-only change log

`app.products` stores only latest accepted version. `app.product_changes` stores identity/hash/channel/timestamps
but no product snapshot. Ingestion attempts live in a separate audit table. If stakeholders want full history,
add a dedicated history table rather than overloading current state.

## D4. DB-level concurrency safety

Pipeline uses a transaction with `pg_advisory_xact_lock(hashtextextended(product_id, 0))`, then version comparison,
plus UNIQUE `(product_id, version)` and UNIQUE `change_key`. Application-level SELECT checks alone are not trusted.
Advisory lock hash collisions only reduce parallelism for unrelated products.

## D5. Inclusive polling watermark

Emulator query uses `updated_at >= watermark`; watermark only moves after a fully successful scan. This may
re-fetch the last timestamp's products, which CDMS reports as duplicates. Chosen over strict `>` to avoid missing
updates sharing the boundary second.

## D6. Excel partial success with per-row results

A bad row must not discard valid business data in the same file. File-level errors (wrong format, missing
required headers, >10k rows) fail the upload with 400; row-level errors are returned with row numbers and
`rejected` count. Each valid row is a separate transaction.

## D7. Runtime polling config in memory

Enable/disable + interval can be changed via API/UI; env defines startup defaults. This avoids a settings table
and restart-persistence complexity. Documented limitation.

## D8. React + Vite + TypeScript, custom CSS (no UI framework)

Keeps bundle and dependencies small; UI includes a demo lab rather than only read-only tables. Vite proxies
`/api`, `/health`, `/emulator` in dev; nginx does the same in compose (stripping `Origin` on same-origin proxy).

## D9. Keep existing order/idempotency demo code

The repository already had an order API with idempotency demonstration. It is unrelated to product CDMS but left
untouched and covered by existing tests to avoid destroying prior work.
