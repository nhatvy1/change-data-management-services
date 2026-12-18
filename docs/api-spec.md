# API Specification (prototype)

Base URL (local): `http://localhost:4000` (UI dev proxy: `/api`).

Success envelope:

```json
{ "message": "success", "data": { }, "status": 200 }
```

Error envelope:

```json
{ "statusCode": 400, "message": "Validation error", "detail": { "field": "message" } }
```

Timestamps are RFC 3339 UTC. Prices are returned as strings (`"12.50"`) and accepted as JSON numbers or numeric
strings in webhook payloads.

## Health

| Method | Path | Description |
| --- | --- | --- |
| GET | `/health` | `{ status: "ok", env: "dev" }` |

## Catalog / observability

| Method | Path | Query | Description |
| --- | --- | --- | --- |
| GET | `/api/v1/dashboard/summary` | — | Totals, result/channel counts, recent changes/events. |
| GET | `/api/v1/products` | `page`, `page_size` (max 100), `search` | Current product state. |
| GET | `/api/v1/changes` | `page`, `page_size`, `channel` | Accepted change metadata, newest first. |
| GET | `/api/v1/ingestion-events` | `page`, `page_size`, `channel`, `result` | Ingestion audit log, newest first. |

List responses: `{ "items": [...], "pagination": { "page", "page_size", "total", "total_pages" } }`.

Product item fields: `product_id, sku, name, description, price, stock_quantity, status, version, updated_at,
ingested_at, last_channel`.

Change item fields: `id, change_key, product_id, product_name, sku, version, content_hash, channel, event_id,
source_updated_at, received_at`.

Event item fields: `id, channel, result, product_id, version, change_key, message, created_at`.

## Webhook ingestion

`POST /api/v1/webhooks/inventory`

```json
{
  "event_id": "evt-001",
  "product": {
    "product_id": "PRD-0001",
    "sku": "SKU-0001",
    "name": "Green Tea",
    "description": "Box of 20",
    "price": 12.5,
    "stock_quantity": 100,
    "status": "active",
    "version": 2,
    "updated_at": "2026-12-18T08:00:00Z"
  }
}
```

Rules:

- Required fields: `product.product_id`, `sku`, `name`, `price`, `stock_quantity`, `status`, `version`,
  `updated_at`.
- `product_id`: 1–64 chars, letters/digits/dot/underscore/hyphen.
- `status`: `active` | `inactive` | `discontinued`.
- `version` >= 1, `stock_quantity` >= 0, `price` >= 0 (max 2 decimals applied by rounding).
- `event_id` optional (max 255 chars), metadata only — **not** part of identity.

Responses:

| Status | Meaning | Body `data` |
| --- | --- | --- |
| 201 | accepted | `{ result, channel, product_id, version, change_key, message }` |
| 200 | duplicate or stale | same as above, `result` is `duplicate`/`stale` |
| 409 | same change key with different content | error envelope, `detail` is the result payload |
| 400 | invalid JSON/validation | error envelope with field details |
| 503 | database temporarily unavailable (not persisted) | safe to retry |

Header `X-CDMS-Result` repeats the result for every processed request.

## Excel upload

`POST /api/v1/ingest/excel` — `multipart/form-data`, field `file`, `.xlsx` only, max 10 MiB, max 10,000 data rows.

Worksheet columns are matched by header name (first row, case-insensitive, any order):

| Column | Required | Notes |
| --- | --- | --- |
| `product_id` | yes | |
| `sku` | yes | |
| `name` | yes | |
| `description` | no | default empty |
| `price` | yes | number as plain decimal text, e.g. `12.50` |
| `stock_quantity` | yes | integer |
| `status` | yes | active/inactive/discontinued |
| `version` | yes | integer >= 1 |
| `updated_at` | yes | ISO 8601 string, e.g. `2026-12-18T08:00:00Z` |
| `event_id` | no | metadata |

Response (`200`, or `207` when any row failed due to an internal error):

```json
{
  "message": "Excel import completed",
  "status": 200,
  "data": {
    "total_rows": 3,
    "accepted": 2,
    "duplicate": 1,
    "stale": 0,
    "conflict": 0,
    "rejected": 0,
    "failed": 0,
    "rows": [
      { "row": 2, "product_id": "DEMO-0001", "version": 1, "result": "accepted", "message": "new product change accepted" }
    ]
  }
}
```

`GET /api/v1/ingest/excel/template` downloads a sample workbook with 2 new products and 1 intentional duplicate
row. `GET /emulator/api/v1/products/export.xlsx` (emulator) exports all current emulator products in the same format.

## Polling

| Method | Path | Body | Description |
| --- | --- | --- | --- |
| GET | `/api/v1/polling/status` | — | Enabled, interval, running, state, last run, recent runs. |
| PATCH | `/api/v1/polling/config` | `{ "enabled"?: bool, "interval_seconds"?: int }` | Update runtime config (interval 5–3600s). |
| POST | `/api/v1/polling/run` | — | Trigger a manual poll now. Returns run record. |

A manual poll returns `200` with the run record even when the emulator request failed (`status: "failed"` and
`error_message` populated); a concurrent trigger returns `409`; a DB problem returns `503`.

Run fields: `id, trigger (manual|scheduled), status (success|partial|failed), started_at, finished_at, pages,
fetched, accepted, duplicate, stale, conflict, failed, error_message, watermark`.

## Inventory Emulator API (`:4100`)

Plain JSON (no CDMS envelope); `GET /health` returns status + `fault_mode`.

| Method | Path | Description |
| --- | --- | --- |
| GET | `/api/v1/products?page=&page_size=&updated_since=` | Paginated products sorted by `updated_at ASC, product_id ASC`; `updated_since` is inclusive. |
| POST | `/api/v1/products` | Create product; missing fields filled by Faker; version=1. |
| GET | `/api/v1/products/:id` | Get one product. |
| PATCH | `/api/v1/products/:id` | Partial update; increments version and `updated_at`. |
| POST | `/api/v1/products/:id/random-update` | Demo helper: randomizes price + stock, increments version. |
| GET | `/api/v1/products/export.xlsx` | Export all products in Excel import format. |
| GET | `/api/v1/admin/fault` | `{ "mode": "none"|"error"|"slow" }`. |
| POST | `/api/v1/admin/fault` | Set fault mode (`error` → 503; `slow` → 4s delay). |

Fault injection only affects `/api/v1/products*`.
