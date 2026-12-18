# Feature Status

| Area | Feature | Status | Notes |
| --- | --- | --- | --- |
| Emulator | Faker-seeded products (12) | Implemented | In-memory; seed resets on restart. |
| Emulator | List/get/create/update/random-update | Implemented | Limited Products API scope. |
| Emulator | Excel export | Implemented | Same format as CDMS import. |
| Emulator | Fault injection (`error` 503, `slow` 4s) | Implemented | Exposed in UI and admin API. |
| Ingestion | Scheduled polling with env config | Implemented | Default 30s, enabled. |
| Ingestion | Runtime polling enable/disable/interval | Implemented | In memory, resets on restart. |
| Ingestion | Manual poll trigger + overlap guard | Implemented | 409 when a run is already in progress. |
| Ingestion | Webhook single product change | Implemented | `POST /api/v1/webhooks/inventory`. |
| Ingestion | Excel upload with per-row results | Implemented | `.xlsx`, 10 MiB, 10k rows. |
| Ingestion | Excel template download | Implemented | Includes intentional duplicate row. |
| Core | Shared normalize/validate/hash pipeline | Implemented | Used by all three channels. |
| Core | Change identity `(product_id, version)` | Implemented | Assumption documented. |
| Core | Duplicate/stale/conflict detection | Implemented | Audit log records outcome. |
| Core | Transaction + advisory lock + unique constraint | Implemented | Integration-tested with 24 goroutines. |
| Core | Bounded HTTP retry/timeout for polling | Implemented | Configurable via env. |
| Data | Current product state table | Implemented | No historical snapshots. |
| Data | Accepted change metadata log | Implemented | Unique change key. |
| Data | Ingestion audit log | Implemented | Includes duplicates/rejected attempts. |
| Data | Polling watermark + run history | Implemented | DB-backed cursor. |
| API | Summary/products/changes/events endpoints | Implemented | Pagination + filters. |
| UI | React dashboard (KPI, channels, recent activity) | Implemented | `ui/` React + Vite + TypeScript. |
| UI | Products, changes, events pages | Implemented | Search/filter/pagination. |
| UI | Demo lab (emulator, polling, webhook, Excel, concurrency) | Implemented | Fault modes + health indicators. |
| Deploy | Multi-stage Dockerfiles + compose | Implemented | Compose config validated; image build not completed in sandbox due registry proxy timeout. |
| Tests | Unit + handler + integration tests | Implemented | Integration needs `TEST_DATABASE_URL`. |
| Tests | Spike-load benchmark + report | Not implemented | Planned next step. |
| Tests | Automated crash/DB-outage tests | Not implemented | Manual failure demo only. |
| Docs | Requirements/architecture/data-model/API/failure/testing | Implemented | Markdown in `docs/`. |
| Docs | Open questions / assumptions | Implemented | See `requirements.md`. |
| Optional | Webhook auth/signature | Not implemented | Open question in original spec. |
| Optional | Persistent runtime scheduler config | Not implemented | Env defaults are restored on restart. |
| Legacy | Order/idempotency demo endpoints | Kept | Existing scaffold remains functional. |
