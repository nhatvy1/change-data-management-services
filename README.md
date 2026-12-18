# CDMS — Change Data Management Service

Hệ thống thu thập, đồng bộ và quản lý dữ liệu sản phẩm (tập trung vào **tồn kho**) từ hệ thống **VietFul** về cơ sở dữ liệu nội bộ, đảm bảo dữ liệu **luôn mới, không trùng lặp và không bị ghi đè bởi dữ liệu cũ** (exactly-once).

---

## 1. Vấn đề

Người dùng cuối — nhân viên bán hàng, quản lý sản phẩm, marketing… — thường gặp những tình huống:

- Sản phẩm mới vừa lên VietFul nhưng hệ thống bên mình chưa có → không nắm bắt được thông tin, khách hỏi không biết.
- Thông tin sản phẩm thay đổi (giá, tồn kho, mô tả, trạng thái…) nhưng vẫn dùng dữ liệu cũ → dễ sai giá, sai tồn kho, khách hàng phàn nàn.
- Phải tự kiểm tra, đối chiếu thủ công giữa nhiều nguồn → mất thời gian, dễ sót.
- Dữ liệu bị trùng hoặc thiếu → báo cáo sai, kế hoạch nhập hàng sai, quyết định kinh doanh bị ảnh hưởng.

## 2. Mục tiêu

- Thu nhận dữ liệu sản phẩm mới (chủ yếu là tồn kho) từ VietFul.
- Lưu trữ vào cơ sở dữ liệu **không trùng lặp**, **không lưu dữ liệu cũ**.
- Đảm bảo tính nhất quán khi có nhiều nguồn/yêu cầu xử lý đồng thời.

## 3. Kỳ vọng của người dùng

| Mong đợi | Ý nghĩa với người dùng |
| --- | --- |
| Luôn có thông tin sản phẩm mới | Sản phẩm vừa được thêm hoặc chỉnh sửa bên VietFul thì bên mình cũng có ngay |
| Không bị thiếu sản phẩm mới | Không còn tình trạng "sản phẩm đã lên rồi mà hệ thống mình chưa có" |
| Luôn dùng dữ liệu mới | Giá, tồn kho, trạng thái đúng với thực tế |
| Dữ liệu sạch, không bị rối | Không bị trùng sản phẩm, không bị thông tin lẫn lộn |
| Tin tưởng được để làm việc | Dùng dữ liệu để bán hàng, kiểm kê, lập kế hoạch mà không phải lo sai |

## 4. Cơ chế tiếp nhận dữ liệu

CDMS hỗ trợ 3 cơ chế nhận dữ liệu:

1. **Scheduled Query** — CDMS định kỳ gọi sang VietFul để lấy thông tin.
2. **Webhook Callback** — VietFul thông báo realtime cho hệ thống khi có thay đổi.
3. **Excel Upload** — Upload dữ liệu qua REST API dưới dạng file Excel.

## 5. Yêu cầu kỹ thuật

| Thành phần | Công nghệ |
| --- | --- |
| Backend | Go (monolith), Gin |
| Frontend | ReactJS |
| Cơ sở dữ liệu | PostgreSQL |
| Mock / test dữ liệu | Faker |
| API test webhook | REST API |
| Trọng tâm dữ liệu | **Product Inventory Data** |

## 6. Cấu trúc dự án

```
CDMS/
├── api/                     # Backend Go (monolith)
│   ├── cmd/api/             # Entry point (main.go)
│   ├── internal/
│   │   ├── app/             # Composition root / DI wiring
│   │   ├── config/          # Cấu hình ứng dụng (.env.*)
│   │   ├── database/        # Kết nối PostgreSQL (pgxpool)
│   │   ├── handlers/        # HTTP handlers (thin layer)
│   │   ├── logger/          # Structured logger (zap)
│   │   ├── middlewares/     # Logging, CORS, request ID
│   │   ├── router/          # Định nghĩa route theo feature
│   │   ├── services/        # Business logic + repository
│   │   ├── utils/           # Response envelope, app error, helpers
│   │   ├── validations/     # Validator + custom rules
│   │   └── vo/              # Request/response DTOs
│   ├── migrations/          # Goose migrations
│   ├── sqlc/
│   │   ├── schema/          # Schema dùng cho sqlc
│   │   ├── queries/         # SQL queries
│   │   └── db/              # Code sinh tự động bởi sqlc
│   ├── deployments/         # Dockerfile, cấu hình triển khai
│   ├── scripts/             # Script tiện ích
│   ├── Makefile
│   └── .env.dev             # Biến môi trường mẫu
├── ui/                      # Frontend ReactJS
├── docs/                    # Tài liệu phân tích, kế hoạch
└── phase/                   # Tài liệu từng giai đoạn
```

## 7. Bắt đầu

### Yêu cầu

- Go 1.26+
- Node.js (cho frontend)
- PostgreSQL
- Goose CLI (cho database migration, xem mục dưới)
- sqlc CLI (cho sinh code query, xem mục dưới)

### Chạy backend

```bash
cd api
make run-dev      # APP_ENV=development -> đọc .env.dev
make run-stage    # APP_ENV=stage       -> đọc .env.stage
make run-prod     # APP_ENV=prod        -> đọc .env.prod
```

Chạy từ binary đã build (env nạp lúc runtime, không build lại theo môi trường):

```bash
cd api            # phải đứng trong api/ để binary thấy .env.*
make build        # build 1 lần -> bin/api, dùng chung mọi môi trường
./bin/api                     # dev (mặc định)
APP_ENV=stage ./bin/api       # stage -> .env.stage
APP_ENV=prod ./bin/api        # prod  -> .env.prod
# hoặc: make run-built-stage / make run-built-prod
```

Hoặc chỉ định trực tiếp file env:

```bash
ENV_FILE=/path/to/custom.env make run-dev
```

Quy tắc chọn file env trong `config.ResolveEnvFile`:
- `ENV_FILE` được ưu tiên cao nhất (tiện mount secret trong CI/CD/container).
- Nếu không có `ENV_FILE`: `APP_ENV=prod|production|product` → `.env.prod`, `stage|staging` → `.env.stage`, còn lại → `.env.dev`.

Biến môi trường có sẵn từ CI/CD, Docker, K8s… luôn **ghi đè** giá trị trong file env (do `godotenv.Load` không ghi đè biến đã tồn tại). Vì vậy `.env.stage` / `.env.prod` chỉ nên chứa giá trị mặc định không phải secret; các biến như `DB_PASSWORD` nên được inject lúc deploy. Nếu không có file env nào (ví dụ production chỉ dùng env runtime), app vẫn chạy với biến môi trường hiện có.

### Database migration (Goose)

Migration chạy bằng Goose CLI qua Makefile (app không tự chạy migration trong code). Cài CLI một lần:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
# đảm bảo $(go env GOPATH)/bin có trong PATH
```

File migration nằm trong `api/migrations/` (mẫu: `20261216120000_create_users.sql`). Makefile tự nạp `.env.*` theo `APP_ENV`/`ENV_FILE` như backend, ghép DSN từ `DB_HOST/DB_PORT/DB_NAME/DB_USER/DB_PASSWORD/DB_SSLMODE` nếu chưa có `DATABASE_URL`:

```bash
cd api
make migrate-create NAME=create_users          # TYPE=sql (mặc định) hoặc TYPE=go
make migrate-status                            # xem migration nào đã áp dụng
make migrate-up                                # áp dụng tất cả migration còn thiếu
make migrate-up-one                            # áp dụng đúng 1 migration tiếp theo
make migrate-down                              # rollback 1 migration

APP_ENV=stage make migrate-up                  # đọc .env.stage
APP_ENV=prod  make migrate-up                  # đọc .env.prod
DATABASE_URL=postgres://user:pass@host:5432/dbname?sslmode=require make migrate-up
```

Lưu ý: app kết nối với `search_path=app` nên migration tạo bảng trong schema `app` (xem file mẫu), không phải `public`.

### Sinh code query (sqlc)

Schema và query nằm trong `api/sqlc/schema/` và `api/sqlc/queries/`; code sinh ra ở `api/sqlc/db/` (đã commit để build không cần CLI).

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
# đảm bảo $(go env GOPATH)/bin có trong PATH

cd api
make sqlc          # sqlc generate -> sqlc/db
```

Sau khi sửa migration/schema, cập nhật lại `sqlc/schema/` tương ứng rồi chạy `make sqlc`.

### API endpoints

| Method | Path | Mô tả |
| --- | --- | --- |
| `GET` | `/health` | Health check (kèm môi trường) |
| `POST` | `/api/v1/orders` | Tạo order |
| `GET` | `/api/v1/orders/:id` | Lấy order theo ID |

Response thành công dùng envelope thống nhất:

```json
{
  "message": "success",
  "data": {},
  "status": 200
}
```

Lỗi trả về `statusCode`, `message`, `detail` (nếu có). Request ID được trả trong header `X-Request-ID`.

API mặc định chạy tại `http://localhost:4000`.

#### Tạo order chống lặp (idempotency)

`POST /api/v1/orders` nhận header tùy chọn `Idempotency-Key` (tối đa 255 ký tự):

```bash
curl -X POST http://localhost:4000/api/v1/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: order-req-001" \
  -d '{"user_id":"<uuid>","total_amount":"123.45"}'
```

- Không gửi header: mỗi request tạo một order mới như bình thường.
- Gửi cùng key + cùng payload: trả lại đúng order đã tạo (cùng `id`, status `201`), thêm header `Idempotent-Replayed: true`; không tạo order mới kể cả khi các request đến đồng thời.
- Cùng key nhưng payload khác (`user_id`/`total_amount`): trả `409 Conflict`.
- Key đã được dùng bởi user khác: được phép, vì phạm vi key là `(user_id, idempotency_key)`.
- Header rỗng hoặc gửi nhiều `Idempotency-Key`: trả `400 Bad Request`.

Cơ chế: bảng `app.idempotency_orders` có unique `(user_id, idempotency_key)`. Repository dùng một transaction gồm `INSERT ... ON CONFLICT DO NOTHING` (giành quyền xử lý), tạo order, lưu snapshot response (`completed`); request trùng sẽ chờ transaction đầu commit rồi trả lại snapshot đã lưu. Nhờ vậy không cần `SELECT` kiểm tra trước khi ghi và an toàn khi retry/đồng thời.

### Biến môi trường

Các biến chính trong `api/.env.dev` (và `.env.stage`, `.env.prod`):

| Biến | Mô tả |
| --- | --- |
| `APP_PORT` | Cổng chạy API (mặc định `4000`) |
| `APP_ENV` | Môi trường chạy (`development`, `production`…) |
| `DB_DRIVER` | Driver cơ sở dữ liệu (`postgres`) |
| `DB_HOST`, `DB_PORT` | Địa chỉ kết nối CSDL |
| `DB_NAME`, `DB_USER`, `DB_PASSWORD` | Thông tin CSDL |
| `LOG_LEVEL`, `LOG_FORMAT` | Cấu hình logging (`json` hoặc `console`) |
| `CORS_ALLOWED_ORIGINS` | Danh sách origin frontend, phân tách bằng dấu phẩy |

### Chạy frontend

```bash
cd ui
npm install
npm run dev
```

## 8. Lộ trình

| Giai đoạn | Nội dung |
| --- | --- |
| Phase 0 | Phân tích hệ thống, xác định mục tiêu và cơ chế nhận dữ liệu |
| Phase 1 | Phân tích yêu cầu và nghiệp vụ chi tiết |
| … | Xem thêm trong thư mục `phase/` và `docs/` |

---

> Tài liệu tham khảo: `phase/phase-0.md`, `phase/phase-1.md`, `docs/`.
# change-data-management-services
