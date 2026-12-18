# CDMS — Requirements & Assumptions

## 1. Problem

Products and stock levels change in the Vietful Inventory Service. Internal users need the latest product
state, but receiving the same update from multiple channels (scheduled polling, webhook callback, Excel
upload) or retrying after a timeout can create duplicates, stale overwrites, or missing data.

CDMS is a prototype that:

1. Emulates a limited Vietful Inventory Service (`inventory-emulator`).
2. Accepts product changes from three channels: scheduled polling, webhook, and Excel upload.
3. Normalizes all channels into one change model and one processing pipeline.
4. Persists only new changes to PostgreSQL with an exactly-once database effect.
5. Survives transient failures without confirming writes that did not commit.

## 2. Scope

In scope:

- Product inventory data: new products and updates to existing products.
- Scheduled polling with configurable interval, enable/disable and manual trigger.
- Webhook API for a single product change.
- Excel (`.xlsx`) upload with per-row validation and per-row results.
- PostgreSQL storage for current product state, accepted change metadata, ingestion audit, polling cursor/runs.
- React UI in `ui/` for demo and observation.
- Single-machine, containerized deployment (`compose.yaml`).

Out of scope for this prototype:

- Real Vietful integration/authentication and the full Vietful API surface.
- Distributed workers, message brokers (Kafka/RabbitMQ), Redis, or multi-node scheduling.
- Historical snapshots of old product data.
- Spike/load benchmark automation and percentile report.
- User management, RBAC, and production secret management.

## 3. Actors

| Actor | Responsibility |
| --- | --- |
| Inventory Emulator | Stand-in for Vietful Products API; stores fake products in memory and supports create/update/fault modes. |
| Callback Client | Sends product change JSON to `POST /api/v1/webhooks/inventory`. |
| REST Client | Uploads `.xlsx` files and reads product/change/event endpoints. |
| CDMS | Schedules polling, validates and deduplicates changes, persists results, exposes API/UI data. |
| PostgreSQL | Stores current state, change log, audit events, polling state and runs. |
| Demo Operator | Uses React UI to create/update emulator data, trigger ingestion, and inject faults. |

## 4. Functional requirements

| ID | Requirement | Status |
| --- | --- | --- |
| FR-01 | Inventory emulator with product endpoints and Faker data | Implemented |
| FR-02 | Support new products and changes to existing products | Implemented |
| FR-03 | Scheduled polling with configurable interval | Implemented (runtime config, not persisted across restart) |
| FR-04 | Webhook ingestion endpoint | Implemented |
| FR-05 | Excel ingestion via REST API | Implemented |
| FR-06 | Detect duplicate, stale, conflict and new changes | Implemented (see `data-model.md`) |
| FR-07 | Store changes in PostgreSQL without old/duplicate data | Implemented |
| FR-08 | Exactly-once write effect under retry/channels/concurrency | Implemented and tested |
| FR-09 | Failure handling for emulator/DB failures | Implemented for emulator 503/timeout + DB error path; see `failure-handling.md` |
| FR-10 | Configuration of connection and schedules | Implemented via env + runtime polling config API |

## 5. Non-functional requirements

| ID | Quality attribute | How the prototype addresses it |
| --- | --- | --- |
| NFR-01 | Correctness | Per-product advisory lock + transaction + unique `(product_id, version)`; version comparison. |
| NFR-02 | Reliability | HTTP client timeout + bounded retry; failed polls keep the old watermark; ingestion acks only after commit. |
| NFR-03 | Concurrency | Database serializes same-product processing; UI demo fires 10 parallel identical webhooks; integration test uses 24 goroutines. |
| NFR-04 | Performance | Not benchmarked yet. Design avoids a broker and uses small transactions; polling supports pagination. |
| NFR-05 | Deployability | Multi-stage Dockerfile for API/emulator, Dockerfile + nginx for UI, `compose.yaml` with migration job. |
| NFR-06 | Single machine | All services run on one host; no distributed dependency. |
| NFR-07 | Maintainability | Domain package (`change`), adapter packages (`inventory`, `ingestion/excel`), services/repository, migrations, docs. |
| NFR-08 | Testability/observability | Structured logs, UI dashboards, unit/integration tests, ingestion audit log, polling runs. |

## 6. Key assumptions (not confirmed by the original job spec)

The job description does not define change identity, "old data", Excel columns, webhook payloads, or polling
interval. The prototype makes these explicit assumptions:

1. **Change identity = `(product_id, version)`**, serialized as `product_id:version`.
2. **New data** means version greater than the stored version (or first time seeing the product).
3. **Duplicate** means same `(product_id, version)` and same canonical content hash.
4. **Conflict** means same `(product_id, version)` but different content — rejected and logged.
5. **Old/stale data** means version lower than the stored version — ignored, never overwrites.
6. **No old data**: `products` holds only the current state; `product_changes` stores only change metadata
   (no historical product snapshots). Ingestion attempts are in a separate audit table.
7. **Cross-channel identity**: the same product + version from polling, webhook, and Excel is the same change.
8. **Excel** is partial-success: invalid rows are reported and skipped while valid rows are processed.
9. **Timestamps** are normalized to UTC and truncated to seconds for deterministic hashing across channels.
10. **Default polling** is enabled every 30 seconds, configurable from UI/API at runtime (reset on restart).

## 7. Open questions

- Should CDMS keep full history/audit snapshots, or only the latest product state + change metadata?
- Does "CDC" mean the callback client, a separate source system, or a host running change capture?
- What are the real webhook authentication and retry contracts?
- Should Excel rows support partial success, or must an entire file be atomic?
- What spike load profile (RPS, concurrency, duration, batch size) is expected?
