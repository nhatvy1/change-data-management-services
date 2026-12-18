# Architecture

## 1. Context

```
                 ┌──────────────────────────┐
                 │  Inventory Emulator      │
                 │  :4100 (in-memory,       │
                 │  Faker seed data)        │
                 └───────┬─────────┬────────┘
          GET products   │         │  POST/PATCH product (operator)
          (polling)      │         │  GET export.xlsx
                         ▼         ▼
┌───────────────┐   ┌───────────────────────────────┐   ┌────────────────────┐
│ Callback /    │──▶│ CDMS API :4000                │──▶│ PostgreSQL          │
│ REST client   │   │                               │   │ schema: app         │
│ webhook/excel │   │  polling │ webhook │ excel     │   │ products            │
└───────────────┘   │      \       │       /        │   │ product_changes     │
                    │       ▼      ▼      ▼         │   │ ingestion_events    │
                    │   ┌──────────────────────┐     │   │ polling_runs/state  │
                    │   │ Shared change        │     │   └────────────────────┘
                    │   │ pipeline             │     │
                    │   └──────────────────────┘     │
                    └───────────────▲───────────────┘
                                    │ /api, /emulator proxy
                            ┌───────┴────────┐
                            │ React UI :5173 │
                            │ nginx :8080    │
                            └────────────────┘
```

Runtime services:

- `api/cmd/api` — CDMS backend (Go, Gin).
- `api/cmd/inventory-emulator` — fake Vietful Inventory Service.
- `ui/` — React + Vite dashboard.
- PostgreSQL — change database.

## 2. Backend modules

| Path | Responsibility |
| --- | --- |
| `api/internal/change` | Shared `Product` model, validation/normalization, `ChangeKey()`, `ContentHash()`, timestamp parsing, flexible price decoding. |
| `api/internal/ingestion/excel` | `.xlsx` parse/build, header validation, per-row error collection, template generation. |
| `api/internal/inventory` | HTTP client for the emulator: pagination, timeout, bounded retry with backoff. |
| `api/internal/emulator` | In-memory product store, Faker seeding, create/random-update, fault injection, export workbook. |
| `api/internal/services/cdms_repository.go` | PostgreSQL repository; transactional `ProcessChange` with advisory lock, version rules, audit insert. |
| `api/internal/services/cdms_service.go` | Shared change pipeline, validation logging, list/summary queries. |
| `api/internal/services/polling_service.go` | Scheduler loop, runtime config, manual/scheduled polls, watermark management, run history. |
| `api/internal/handlers` | Thin HTTP layer (catalog, webhook, Excel, polling, template download). |
| `api/internal/router` | Route registration under `/api/v1`. |
| `api/internal/app` | Composition root; starts scheduler; existing order demo endpoints remain intact. |

## 3. Data flow

### All channels

1. Adapter produces raw product fields (JSON, Excel row, emulator DTO).
2. `change.Normalize` trims/canonicalizes fields and validates types/ranges/enums.
3. `ChangeService.Process` computes `change_key = product_id:version` and SHA-256 `content_hash`.
4. Repository opens a transaction, takes `pg_advisory_xact_lock(hashtextextended(product_id, 0))`.
5. Repository reads current `products` row and decides accepted / duplicate / stale / conflict.
6. Accepted: insert/update `products`, insert `product_changes`; all outcomes insert `ingestion_events`; commit.
7. HTTP response is only returned after commit. A DB error returns 503 (or 500) and writes nothing.

### Polling

- Scheduler loop wakes on timer or config change; manual `POST /polling/run` uses the same guarded runner.
- Only one poll runs at a time (`TryLock`); concurrent trigger returns 409, scheduled ticks are skipped.
- Cursor = `polling_state.watermark`. Emulator filters `updated_at >= watermark` (inclusive) sorted ascending.
  The last timestamp is fetched again next run and deduplicated, so same-timestamp updates are not missed.
- A complete scan with no fetch/internal errors advances the watermark and `last_success_at`; otherwise the old
  watermark stays and the failed run is recorded.
- Invalid individual source items are logged as rejected, counted in `failed`, and do not block pagination.

### Webhook

- `POST /api/v1/webhooks/inventory` accepts `{ "event_id"?: "...", "product": { ... } }`.
- Response: `201 accepted`, `200 duplicate/stale`, `409 conflict`, `400 validation`, `503 DB unavailable`.
- Header `X-CDMS-Result` mirrors the result.

### Excel

- Multipart field `file` (`.xlsx`, max 10 MiB, max 10,000 data rows).
- Header-driven parser; row-level validation issues are collected and valid rows continue.
- Each valid row goes through the same `ChangeService.Process` with channel `excel`.
- Response summary has counts + per-row result list. HTTP 207 is used if any row failed due to internal errors.

## 4. Key decisions and trade-offs

- **One pipeline, three adapters**: deduplication cannot diverge per channel.
- **PostgreSQL only**: no Redis/Kafka because the workload is a single-node demo; DB constraints provide the
  strong invariant. Trade-off: synchronous per-row DB work limits throughput (benchmark pending).
- **Advisory lock by product ID**: serializes concurrent updates for one product and makes version comparison
  deterministic. Collisions only cause extra serialization, never incorrectness. Unique constraints remain the
  final guard.
- **Current state + change metadata**: `products` is the only place storing current product values;
  `product_changes` stores identity/hash/channel/timestamps. This is the prototype's interpretation of
  "no old data".
- **In-memory emulator**: simple and resettable by restart; not durable across emulator restart (documented
  limitation). CDMS remains durable in PostgreSQL.
- **Inclusive watermark**: trades one repeated duplicate request per poll for safety against same-second updates.
- **Runtime polling config in memory**: avoids extra config table; restart restores env defaults.
- **Fault injection in emulator**: modes `none`, `error` (HTTP 503), `slow` (4-second delay, exceeding CDMS'
  2-second timeout) for repeatable failure demos.

## 5. Deployment

`compose.yaml` defines:

1. `postgres` (PostgreSQL 18, healthcheck, named volume).
2. `migrate` (runs `goose ... up` once and exits).
3. `inventory-emulator` (port 4100).
4. `cdms` (port 4000, waits for DB/migration/emulator).
5. `ui` (nginx, port 8080, proxies `/api`, `/health`, `/emulator/`).

The same application image contains `cdms`, `inventory-emulator` and `goose`; compose selects the binary via
`command`/`entrypoint`. UI nginx serves the built React app and proxies same-origin requests to avoid CORS setup.
