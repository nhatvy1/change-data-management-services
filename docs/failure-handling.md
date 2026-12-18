# Failure Handling & Recovery

Guiding rule: **never acknowledge a change as accepted before its transaction commits**, and make every retry
idempotent through the shared pipeline.

| Scenario | Behaviour | Verified |
| --- | --- | --- |
| Duplicate webhook retry after timeout | First request commits `accepted`; retry sees same key + hash → `200 duplicate`, no write. | Unit/integration test + UI concurrency demo (10 requests → 1 accepted, 9 duplicate). |
| Same change via polling + webhook + Excel | Same `(product_id, version)` + canonical hash → first accepted, others duplicate. | Integration test and manual demo. |
| Concurrent processing of one product | `pg_advisory_xact_lock(hashtextextended(product_id,0))` serializes; unique `(product_id,version)` backs it up. | Integration test: 24 goroutines → 1 accepted, 23 duplicate, 1 product row, 1 change row. |
| Older version arrives after newer | `version < stored` → `stale`, no product/change write. | Integration test + curl/UI. |
| Same version, different content | `conflict`; webhook returns `409`; not written. | Integration test. |
| Emulator HTTP 503 | Polling client retries up to 3 attempts total (200ms, 400ms backoff), records failed run, keeps old watermark. After recovery, next poll fetches missed updates. | UI fault mode demo: 503 → failed → back to none → success. |
| Emulator timeout / slow | Client timeout 2s; slow emulator sleeps 4s; retries bounded; failed run recorded; watermark unchanged. | Configurable via `INVENTORY_TIMEOUT`, `INVENTORY_MAX_RETRIES`; slow fault mode available. |
| Polling run overlap | Manual trigger while another poll is running → `409`; scheduled tick skips. Only one runner (`TryLock`). | Code path; unit not separately automated. |
| Database unavailable before commit | Transaction rolls back; service returns `503`; no `accepted` response; retry is safe. | Error path implemented; verified by stopping PostgreSQL manually (optional demo). |
| CDMS restart mid-batch | Each record is its own transaction. Committed rows stay; the rest are re-fetched via watermark or retried by the client and deduplicated. | Design property; no crash-injection test yet. |
| Lost response after DB commit | Client retry returns duplicate/stale; no second write. | Same mechanism as duplicate test. |
| Lost response for Excel upload | Client re-uploads same file; already-processed rows become duplicate and are reported per row. | Duplicate mechanism; UI export re-upload demo. |
| Invalid webhook payload | Validation fails before transaction; `400`; row logged as `rejected` when identifiable. | Handler tests/manual curl. |
| Invalid Excel row | Row issue collected with row number; other rows continue. | Excel parser test + UI template. |
| Polling cursor safety | Watermark advances only after all pages fetched and no internal failures. Inclusive `updated_at >= watermark` refetches the boundary item next time; dedup absorbs it. | Manual polling runs show boundary duplicate. |

## Retry policy

- Inventory HTTP client: timeout env `INVENTORY_TIMEOUT` (default `2s`), retries env `INVENTORY_MAX_RETRIES`
  (default `2` retries → 3 attempts) only for network errors, timeouts, HTTP 429 and 5xx. No retry for 4xx.
  Backoff `INVENTORY_RETRY_DELAY * 2^(attempt-1)` (default 200ms, 400ms).
- Webhook/Excel clients: safe to retry on network errors, 5xx/503 and timeouts; identity rules make replay safe.
  Do not blindly retry 400/409.
- Scheduler: failed ticks do not crash the loop; next interval tries again.

## Known limitations

- Runtime polling interval/enabled config is in memory and resets on restart.
- Emulator data is in memory; restarting it resets products to the Faker seed, so CDMS may see version 1 as stale.
- No dead-letter queue: invalid rows are logged/returned but not replayed automatically.
- No automated process-kill or database-outage integration test yet; failure paths are simple and documented above.
