# Data Model & Exactly-Once Semantics

Schema: `app` (connection sets `search_path=app`). Migration:
`api/migrations/20261218120000_create_cdms_tables.sql`.

## 1. Tables

### `app.products` (current state only)

| Column | Type | Notes |
| --- | --- | --- |
| `product_id` | varchar(64) PK | Source product identifier. |
| `sku` | varchar(64) | |
| `name`, `description` | varchar(255), text | |
| `price` | numeric(14,2) | >= 0 |
| `stock_quantity` | integer | >= 0 |
| `status` | varchar(30) | `active`, `inactive`, `discontinued` |
| `version` | integer | >= 1, newest accepted source version |
| `updated_at` | timestamptz | source update timestamp (UTC, second precision) |
| `ingested_at` | timestamptz | when CDMS last updated this row |
| `last_channel` | varchar(20) | channel of the latest accepted change |
| `content_hash` | char(64) | canonical SHA-256 of current content |

Indexes: `(updated_at DESC)`, `(name)`.

### `app.product_changes` (accepted change metadata)

| Column | Type | Notes |
| --- | --- | --- |
| `id` | uuid PK | `uuidv7()` |
| `change_key` | varchar(100) UNIQUE | `product_id:version` |
| `product_id` | varchar(64) FK → products | `ON DELETE CASCADE` |
| `version` | integer | |
| `content_hash` | char(64) | canonical content hash |
| `channel` | varchar(20) | `polling`, `webhook`, `excel` |
| `event_id` | varchar(255) | optional source metadata |
| `source_updated_at` | timestamptz | |
| `received_at` | timestamptz | |

Constraints: `UNIQUE (product_id, version)` in addition to unique `change_key`. No product snapshot values are
stored here, so old product data is never kept.

### `app.ingestion_events` (operational audit)

Every ingestion attempt (accepted, duplicate, stale, conflict, rejected) writes one row: channel, result,
product_id, version, change_key, message, created_at. This table is observability data, not product data.

### `app.polling_state` (single row, id=1)

`watermark` (nullable timestamptz), `last_success_at`, `updated_at`.

### `app.polling_runs`

One row per scheduled/manual polling attempt: trigger, status (`success`, `partial`, `failed`), started/finished
times, pages, fetched, accepted, duplicate, stale, conflict, failed counts, error_message, watermark used.

## 2. Canonical change content

Before hashing/validation, a product is normalized:

- trim strings; lowercase status;
- price rounded to 2 decimals; stock/version validated as non-negative/positive integers;
- `updated_at` parsed from ISO 8601 formats and converted to UTC with seconds precision.

`content_hash = sha256(json({product_id, sku, name, description, price:"12.50", stock_quantity, status, version,
updated_at:"...Z"}))`.

This makes the same product version produce the same hash whether it arrives from polling, webhook, or Excel
(with identical field values).

## 3. Processing algorithm (single transaction)

```
BEGIN;
SELECT pg_advisory_xact_lock(hashtextextended(product_id, 0));
SELECT ... FROM app.products WHERE product_id = ?;

if no row:
    INSERT products
    INSERT product_changes
    result = accepted
elif incoming.version > stored.version:
    UPDATE products
    INSERT product_changes
    result = accepted
elif incoming.version < stored.version:
    result = stale          -- no product/change write
elif incoming.content_hash == stored.content_hash:
    result = duplicate      -- no product/change write
else:
    result = conflict       -- no product/change write
INSERT ingestion_events(result, ...);
COMMIT;
```

Why this is safe:

- **No SELECT-then-INSERT race**: the per-product advisory lock serializes same-product transactions, and the
  unique constraints on `product_changes` are a second line of defense.
- **Atomic effect**: current state update, change record, and audit row commit together. A failure before commit
  rolls back everything and the API does not report success.
- **Retry safety**: after a lost response, a retry sees the committed state and returns duplicate/stale/conflict
  deterministically without writing product data.
- **Old data protection**: lower versions never update `products`.
- **Cross-channel identity**: identity/hash are computed in the shared pipeline, not in adapters.

## 4. Result definitions

| Result | Condition | Product write? | HTTP (webhook) |
| --- | --- | --- | --- |
| `accepted` | new product or newer version | Yes | 201 |
| `duplicate` | same key + same content hash | No | 200 |
| `stale` | version lower than stored | No | 200 |
| `conflict` | same key + different content hash | No | 409 |
| `rejected` | validation/parse failure before pipeline | No | 400 (or row issue in Excel) |

## 5. Alternatives considered

- **Unique on `product_id` only**: would reject legitimate later updates of the same product; rejected.
- **Event ID as identity**: webhook/Excel/polling have different or missing event IDs; product+version is
  available across all channels in this prototype.
- **SELECT-then-INSERT without constraints**: race-prone; rejected.
- **Store full snapshot per change**: conflicts with the "no old data" assumption and increases storage; kept as
  an open question. Current schema can be extended with a separate history table if business confirms.
