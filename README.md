# CDMS — Change Data Management Service

Prototype quản lý thay đổi dữ liệu sản phẩm/tồn kho từ hệ thống **Vietful Inventory Service** (giả lập) về
PostgreSQL, đảm bảo **mỗi thay đổi chỉ tạo đúng một hiệu ứng ghi DB** (exactly-once effect), không lưu bản trùng
và không để dữ liệu cũ ghi đè dữ liệu mới.

Repository gồm 3 phần chính:

- `api/` — backend Go (Gin) + **Inventory Emulator** + migrations PostgreSQL.
- `ui/` — ReactJS + Vite + TypeScript dashboard/demo lab.
- `docs/` — tài liệu requirements, architecture, data model, API, failure handling, testing, decisions.

---

## 1. Tính năng đã có

| Nhóm | Nội dung |
| --- | --- |
| Inventory Emulator | Dữ liệu Faker (12 sản phẩm), list/get/create/update/random-update, export Excel, fault injection (`error` 503 / `slow` 4 giây). |
| Ingestion | **Scheduled polling** (bật/tắt, đổi chu kỳ, chạy tay), **Webhook callback**, **Excel upload** qua REST API. |
| Shared pipeline | Chuẩn hoá dữ liệu, validate, tính `change_key`, content hash, phân loại `accepted / duplicate / stale / conflict / rejected`. |
| Exactly-once | Transaction + `pg_advisory_xact_lock` theo `product_id` + unique `(product_id, version)` trong PostgreSQL. |
| Reliability | HTTP timeout + bounded retry/backoff, watermark chỉ tăng sau lượt poll thành công, không ack trước khi commit. |
| Observability | Dashboard tổng quan, sản phẩm hiện tại, lịch sử thay đổi, nhật ký ingestion, lịch sử polling. |
| Demo UI | Tạo/cập nhật sản phẩm emulator, upload Excel, gửi webhook, **demo 10 request đồng thời**, bật fault mode và quan sát recovery. |
| Deployment | Dockerfile đa tầng (API + emulator + goose), Dockerfile UI + nginx, `compose.yaml`, migration job. |

> **Assumption quan trọng:** Đề bài không định nghĩa change identity. Prototype chọn
> `change_key = product_id:version`; bản cùng version + cùng content hash là *duplicate*, cùng version nhưng khác
> nội dung là *conflict*, version nhỏ hơn bản đang lưu là *stale* và bị bỏ qua. Xem `docs/requirements.md` và
> `docs/data-model.md`.

---

## 2. Kiến trúc ngắn gọn

```
Inventory Emulator :4100 ──(polling)──┐
Callback client ────────(webhook)─────┼──▶ CDMS API :4000 ──▶ PostgreSQL (schema app)
REST client ────────────(excel)───────┘        │
                                                │ REST /api/v1
                                        React UI (Vite :5173 / nginx :8080)
```

Cả 3 kênh đều đi qua một pipeline duy nhất trong `api/internal/services/cdms_service.go` và
`cdms_repository.go`. Chi tiết sơ đồ, luồng dữ liệu và trade-off: `docs/architecture.md`.

---

## 3. Chạy nhanh bằng Docker Compose

Yêu cầu: Docker + Docker Compose.

```bash
docker compose up -d --build
docker compose ps
```

Sau khi các service healthy:

| Service | URL |
| --- | --- |
| React UI | http://localhost:8080 |
| CDMS API | http://localhost:4000 (health: http://localhost:4000/health) |
| Inventory Emulator | http://localhost:4100 (health: http://localhost:4100/health) |
| PostgreSQL | `localhost:5432` · db/user/password: `cdms` / `cdms` / `cdms` |

Compose sẽ chạy `postgres` → `migrate` (goose up) → `inventory-emulator` + `cdms` → `ui`. Backend tự bật
scheduled polling (mặc định 30 giây) nên dashboard sẽ có dữ liệu ban đầu sau vài giây.

Dừng / xoá dữ liệu demo:

```bash
docker compose down          # giữ volume DB
docker compose down -v       # xoá luôn dữ liệu PostgreSQL
```

> Lưu ý: `migrate` áp dụng toàn bộ migration trong `api/migrations/`, bao gồm cả bảng của demo order cũ.

---

## 4. Chạy local (không dùng Compose)

Yêu cầu: Go 1.26+, Node.js 22+, PostgreSQL, `goose` CLI (và `sqlc` nếu muốn sinh lại query).

### 4.1. PostgreSQL + migration

Tạo database khớp `api/.env.dev` (mặc định `root` / `123456` / `cdms_dev`, port 5432), hoặc sửa `.env.dev`.
Ví dụ nhanh bằng Docker:

```bash
docker run -d --name cdms-pg-dev \
  -e POSTGRES_USER=root -e POSTGRES_PASSWORD=123456 -e POSTGRES_DB=cdms_dev \
  -p 5432:5432 postgres:18-alpine
```

Chạy migration:

```bash
cd api
make migrate-up         # đọc .env.dev, tạo schema app + toàn bộ bảng
make migrate-status
```

### 4.2. Chạy Inventory Emulator

```bash
cd api
make run-emulator       # http://localhost:4100, EMULATOR_SEED_COUNT mặc định 12
```

### 4.3. Chạy CDMS API

```bash
cd api
make run-dev            # http://localhost:4000, đọc .env.dev
```

Các biến môi trường chính (xem đầy đủ trong `api/.env.dev`):

| Biến | Mặc định | Mô tả |
| --- | --- | --- |
| `APP_PORT` | `4000` | Cổng CDMS API |
| `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD` | theo `.env.dev` | Kết nối PostgreSQL |
| `CORS_ALLOWED_ORIGINS` | localhost/127.0.0.1 các cổng UI | Origin được phép gọi API trực tiếp |
| `INVENTORY_BASE_URL` | `http://localhost:4100` | URL Inventory Emulator |
| `INVENTORY_TIMEOUT` | `2s` | Timeout mỗi request tới inventory |
| `INVENTORY_MAX_RETRIES` | `2` | Số lần retry (tổng cộng 3 attempts) |
| `INVENTORY_RETRY_DELAY` | `200ms` | Backoff cơ sở (200ms, 400ms…) |
| `POLL_ENABLED` | `true` | Bật scheduled polling khi khởi động |
| `POLL_INTERVAL` | `30s` | Chu kỳ polling ban đầu (5s–1h) |
| `POLL_PAGE_SIZE` | `100` | Số sản phẩm mỗi trang khi poll |

Có thể đổi chu kỳ / bật tắt polling lúc runtime qua UI hoặc `PATCH /api/v1/polling/config` (không lưu qua restart).

### 4.4. Chạy UI React

```bash
cd ui
npm install
npm run dev             # http://localhost:5173
```

Vite proxy `/api`, `/health` → `localhost:4000` và `/emulator` → `localhost:4100` (bỏ prefix `/emulator`).

Build production:

```bash
cd ui
npm run build           # tsc --noEmit + vite build -> ui/dist
```

---

## 5. API & dữ liệu

Chi tiết đầy đủ: `docs/api-spec.md`.

| Method | Path | Mô tả |
| --- | --- | --- |
| `GET` | `/health` | Health check |
| `GET` | `/api/v1/dashboard/summary` | Số liệu tổng quan + hoạt động gần đây |
| `GET` | `/api/v1/products` | Danh sách sản phẩm hiện tại (`search`, `page`, `page_size`) |
| `GET` | `/api/v1/changes` | Lịch sử thay đổi đã chấp nhận (`channel`, phân trang) |
| `GET` | `/api/v1/ingestion-events` | Nhật ký ingestion (`channel`, `result`, phân trang) |
| `POST` | `/api/v1/webhooks/inventory` | Nhận một product change qua webhook |
| `POST` | `/api/v1/ingest/excel` | Upload file `.xlsx` (multipart field `file`) |
| `GET` | `/api/v1/ingest/excel/template` | Tải file Excel mẫu (2 sản phẩm + 1 dòng trùng) |
| `GET` | `/api/v1/polling/status` | Trạng thái polling, watermark, các lượt chạy |
| `PATCH` | `/api/v1/polling/config` | Đổi `enabled` / `interval_seconds` |
| `POST` | `/api/v1/polling/run` | Chạy polling ngay |

Emulator (`:4100`): `GET/POST /api/v1/products`, `GET/PATCH /api/v1/products/:id`,
`POST /api/v1/products/:id/random-update`, `GET /api/v1/products/export.xlsx`,
`GET/POST /api/v1/admin/fault`.

Ví dụ webhook:

```bash
curl -X POST http://localhost:4000/api/v1/webhooks/inventory \
  -H 'Content-Type: application/json' \
  -d '{
    "event_id": "evt-001",
    "product": {
      "product_id": "PRD-0001", "sku": "SKU-0001", "name": "Green Tea",
      "description": "Box of 20", "price": 12.5, "stock_quantity": 100,
      "status": "active", "version": 2, "updated_at": "2026-12-18T08:00:00Z"
    }
  }'
```

Kết quả: `201 accepted` (lần đầu), `200 duplicate` (gửi lại cùng nội dung), `200 stale` (version cũ hơn),
`409 conflict` (cùng version khác nội dung), `400` (dữ liệu sai), `503` (DB lỗi — retry an toàn).

### Excel format

Cột (hàng đầu tiên, không phân biệt hoa thường, thứ tự tuỳ ý):
`product_id`, `sku`, `name`, `description`, `price`, `stock_quantity`, `status`, `version`, `updated_at`
(`event_id` tuỳ chọn). Giới hạn 10 MiB và 10.000 dòng dữ liệu. Dòng lỗi được báo theo số dòng, các dòng hợp lệ
vẫn được xử lý.

### Bảng PostgreSQL chính (schema `app`)

- `products` — trạng thái mới nhất của từng sản phẩm.
- `product_changes` — metadata các change đã chấp nhận; unique `change_key` và `(product_id, version)`.
- `ingestion_events` — audit mọi lượt ingestion (kể cả duplicate/stale/conflict/rejected).
- `polling_state`, `polling_runs` — watermark bền vững và lịch sử các lượt polling.

---

## 6. Kịch bản demo trên UI

Mở http://localhost:5173 (hoặc http://localhost:8080 với Compose) → **Nhập liệu & Demo**:

1. **Tạo sản phẩm mới** ở Inventory Emulator → **Chạy polling ngay** → sản phẩm/thay đổi xuất hiện ở tab
   *Sản phẩm* / *Lịch sử thay đổi*.
2. **Cross-channel duplicate:** tải **Xuất dữ liệu Emulator** rồi upload ở khung Excel → tất cả dòng báo
   `duplicate`; hoặc gửi webhook cùng payload vừa poll.
3. **Concurrent webhook:** bấm **Demo 10 request đồng thời** → emulator tự tăng version cho sản phẩm đang chọn,
   UI bắn 10 webhook song song với cùng `change_key` (khác `event_id`). Kỳ vọng: **1 accepted · 9 duplicate**.
4. **Stale / validation:** sửa `version` thấp hơn bản đang lưu → `Bản cũ`; nhập giá âm → lỗi validate +
   event `Bị từ chối`.
5. **Excel:** tải **File mẫu** và upload → lần đầu `2 accepted + 1 duplicate` (dòng trùng cố ý trong file);
   upload lại → toàn bộ duplicate.
6. **Failure & recovery:** chọn fault **Lỗi 503** → **Chạy polling ngay** → lượt poll `Thất bại` sau 3 attempts,
   watermark không đổi; chuyển về **Bình thường** → chạy lại → `Thành công`. Chế độ **Chậm 4 giây** mô phỏng
   timeout 2 giây của CDMS.
7. **Quan sát:** tab *Nhật ký ingestion* lọc theo kênh/kết quả; dashboard tự cập nhật mỗi 8 giây.

Chi tiết checklist và câu lệnh SQL: `docs/testing.md`.

---

## 7. Kiểm thử

```bash
cd api
go test ./...                              # unit + handler tests
make test-integration \
  TEST_DATABASE_URL='postgres://root:123456@localhost:5432/cdms_dev?sslmode=disable'

cd ../ui
npm run build                              # kiểm tra TypeScript + build production
```

`test-integration` **xoá dữ liệu** các bảng CDMS trong database đích — chỉ dùng database test/disposable.
Test này chứng minh: duplicate cross-channel, update version mới, stale không ghi đè, conflict bị từ chối, và
24 goroutine đồng thời chỉ tạo đúng 1 bản ghi.

---

## 8. Cấu trúc thư mục

```
CDMS/
├── README.md
├── compose.yaml                  # postgres + migrate + emulator + cdms + ui
├── api/
│   ├── cmd/api/                  # CDMS backend entrypoint
│   ├── cmd/inventory-emulator/   # Inventory Emulator entrypoint
│   ├── internal/
│   │   ├── app/                  # composition root, scheduler start
│   │   ├── change/               # shared product model, validation, hash, identity
│   │   ├── ingestion/excel/      # Excel parser/template
│   │   ├── inventory/            # polling HTTP client (timeout/retry)
│   │   ├── emulator/             # in-memory inventory + handlers + Faker + fault injection
│   │   ├── handlers/             # catalog, webhook, Excel, polling
│   │   ├── router/               # routes
│   │   ├── services/             # change pipeline, repository, polling scheduler
│   │   └── ...                   # config, database, logger, middlewares, utils, vo, validations
│   ├── migrations/               # goose migrations (CDMS tables + legacy order tables)
│   ├── sqlc/                     # schema/queries/sqlc generated code
│   ├── deployments/Dockerfile
│   └── Makefile
├── ui/                           # React + Vite + TypeScript dashboard/demo
│   ├── src/pages/                # Dashboard, Products, Changes, Ingestion, Events
│   ├── src/components/           # badges, pagination, spinner…
│   ├── src/api.ts, types.ts, format.ts, styles.css
│   ├── Dockerfile, nginx.conf
└── docs/                         # tài liệu dự án
```

---

## 9. Tài liệu

| File | Nội dung |
| --- | --- |
| `docs/requirements.md` | FR/NFR, scope, actors, assumptions, open questions |
| `docs/architecture.md` | Sơ đồ, module, luồng 3 kênh, quyết định & trade-off |
| `docs/data-model.md` | Schema, change identity, thuật toán transaction, exactly-once |
| `docs/api-spec.md` | Endpoint, webhook contract, Excel format, polling |
| `docs/failure-handling.md` | Bảng failure/recovery, retry, giới hạn |
| `docs/testing.md` | Test tự động, checklist demo, SQL kiểm tra |
| `docs/decisions.md` | ADR tóm tắt các quyết định kỹ thuật |
| `docs/feature-status.md` | Đã làm / một phần / chưa làm |
| `docs/third-party.md` | Thư viện, phiên bản, mục đích, license |
| `docs/lessons-learned.md` | Bài học và known limitations |

---

## 10. Giới hạn đã biết

- Chưa có benchmark spike load (throughput, p50/p95/p99) — xem `docs/feature-status.md`.
- Emulator là in-memory; restart emulator sẽ reset dữ liệu seed. Configuration polling runtime cũng reset theo.
- Chưa có automated test cho crash/restart CDMS hoặc DB outage (đã có fault mode cho emulator và integration
  test concurrency).
- Webhook chưa có auth/signature; Excel giới hạn 10 MiB / 10.000 dòng; xử lý tuần tự từng record.
- Dockerfiles và `compose.yaml` đã được cung cấp, kiểm tra cấu hình bằng `docker compose config`; trong môi
  trường sandbox dùng để phát triển, image build đầy đủ chưa chạy được do registry proxy của BuildKit timeout
  (local `go build`/`go test` và `npm run build` đều pass).
