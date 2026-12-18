# CDMS Backend (`api/`)

Go + Gin monolith chứa CDMS API và Inventory Emulator.

- Hướng dẫn tổng quan, kiến trúc, API, demo: xem [`../README.md`](../README.md) và [`../docs/`](../docs/).
- Chạy nhanh local: `make migrate-up`, `make run-emulator`, `make run-dev`.
- Test: `make test`, `make test-integration TEST_DATABASE_URL=...`.
- Build: `make build` (API), `make build-emulator`, hoặc dùng `../compose.yaml`.
