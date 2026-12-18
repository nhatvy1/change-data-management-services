# Testing & Demo Checklist

## Automated tests

```bash
cd api
go test ./...                         # unit + handler tests, integration skipped without env
make test-integration TEST_DATABASE_URL='postgres://root:123456@localhost:5432/cdms_dev?sslmode=disable'
cd ../ui && npm run build             # TypeScript check + production build
```

> `test-integration` **truncates** `app.ingestion_events`, `app.product_changes`, `app.products`,
> `app.polling_runs` and resets `app.polling_state` in the target database. Use a disposable test database.

Covered by tests:

- `internal/change`: normalization, validation, price rounding, change key/hash determinism, timestamp parsing,
  flexible numeric price.
- `internal/ingestion/excel`: template round-trip, intentional duplicate row, row-level errors while keeping
  valid rows, missing/invalid workbook handling.
- `internal/inventory`: query building/decoding, retry on transient 503, no retry on 400, timeout.
- `internal/services` (integration): cross-channel duplicate, version update, stale rejection, conflict, 24
  concurrent goroutines with one accepted write, DB row counts.
- Existing order/idempotency, router, config, database, validation tests remain green.

## Manual UI demo (5–10 minutes)

Start all services (see README) and open the UI.

1. **Overview** — show current products/changes, accepted vs blocked counts, polling status, channel bars.
2. **Create new product** — `Nhập liệu & Demo` → `Tạo sản phẩm mới` (e.g. `PRD-0013` v1).
   Click `Chạy polling ngay` → accepted 1; product appears in `Sản phẩm`, change in `Lịch sử thay đổi`.
3. **Cross-channel duplicate** — download `Xuất dữ liệu Emulator`, upload it in Excel panel → all rows
   `duplicate`; `Nhật ký ingestion` shows duplicates. Change key identity is shared across channels.
4. **Concurrent webhook demo** — click `Demo 10 request đồng thời`: emulator bumps selected product to a new
   version, then 10 parallel webhooks send the same change with different `event_id`s. Expected panel:
   `1 accepted · 9 duplicate · 0 failed`; only one new change row appears.
5. **Stale/validation** — edit `Phiên bản` in webhook form to a lower version and send → `Bản cũ` (stale).
   Set `Giá` negative or empty and send → 400 validation toast + `Bị từ chối` event.
6. **Excel partial success** — `Tải file mẫu` and upload: first time 2 accepted + 1 duplicate (within file);
   upload again: all duplicates. Invalid rows in a workbook are reported by row number.
7. **Failure handling** — set emulator fault mode `Lỗi 503`, click `Chạy polling ngay`: after retries the run
   shows `Thất bại` with HTTP 503 error, watermark unchanged. Switch back to `Bình thường`, poll again → success.
   `Chậm 4 giây` triggers the 2s client timeout.
8. **Inspect logs/tables** — `Nhật ký ingestion` filters by channel/result; PostgreSQL:
   ```sql
   SELECT product_id, version, name, stock_quantity, last_channel, ingested_at
   FROM app.products ORDER BY updated_at DESC;
   SELECT change_key, product_id, version, channel, received_at
   FROM app.product_changes ORDER BY received_at DESC;
   SELECT result, channel, COUNT(*) FROM app.ingestion_events GROUP BY 1,2 ORDER BY 1,2;
   ```

## Not yet automated / pending

- Spike/load benchmark with throughput, p50/p95/p99, CPU/RAM, and a benchmark report.
- Automated CDMS crash/restart mid-batch and DB-down tests.
- Browser E2E tests checked into the repo (a Playwright smoke run was executed manually during development,
  but is not a committed test suite).
