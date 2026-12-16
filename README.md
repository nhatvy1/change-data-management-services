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
│   │   ├── config/          # Cấu hình ứng dụng
│   │   ├── handlers/        # HTTP handlers
│   │   ├── middlewares/     # Middleware
│   │   ├── router/          # Định nghĩa route
│   │   └── services/        # Business logic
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

### Chạy backend

```bash
cd api
cp .env.dev .env
make run
```

API mặc định chạy tại `http://localhost:4000`.

### Biến môi trường

Các biến chính trong `api/.env.dev`:

| Biến | Mô tả |
| --- | --- |
| `APP_PORT` | Cổng chạy API (mặc định `4000`) |
| `APP_ENV` | Môi trường chạy (`development`, `production`…) |
| `DB_DRIVER` | Driver cơ sở dữ liệu (`postgres`) |
| `DB_HOST`, `DB_PORT` | Địa chỉ kết nối CSDL |
| `DB_NAME`, `DB_USER`, `DB_PASSWORD` | Thông tin CSDL |
| `LOG_LEVEL`, `LOG_FORMAT` | Cấu hình logging |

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
