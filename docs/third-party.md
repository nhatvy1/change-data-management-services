# Third-Party Libraries & Open-Source Disclosure

All code in this repository was written for this prototype; no external source files were copied/reused.
Libraries are used through their public APIs.

## Backend (Go module `CDMS`)

| Library | Version | Purpose | License |
| --- | --- | --- | --- |
| `github.com/gin-gonic/gin` | v1.12.0 | HTTP router/framework | MIT |
| `github.com/gin-contrib/cors` | v1.7.7 | CORS middleware for API/emulator | MIT |
| `github.com/go-playground/validator/v10` | v10.30.1 | Existing request validation support | MIT |
| `github.com/google/uuid` | v1.6.0 | Request IDs (existing middleware) | BSD-3-Clause |
| `github.com/jackc/pgx/v5` | v5.13.0 | PostgreSQL driver/pool | MIT |
| `github.com/joho/godotenv` | v1.5.1 | Loading `.env.*` defaults | MIT |
| `go.uber.org/zap` | v1.28.0 | Structured logging | MIT |
| `github.com/xuri/excelize/v2` | v2.11.1 | Read/write `.xlsx` workbooks | BSD-3-Clause |
| `github.com/brianvoe/gofakeit/v7` | v7.19.0 | Faker data for inventory emulator | MIT |
| `github.com/pressly/goose/v3` (CLI) | v3.30.2 | Database migrations (Docker migrate job / Makefile) | MIT |

Indirect dependencies are listed in `api/go.mod` / `api/go.sum`; they are transitive requirements of the
libraries above (crypto, encoding, sys, etc.).

## Frontend (`ui/`)

| Package | Version | Purpose | License |
| --- | --- | --- | --- |
| `react`, `react-dom` | 19.3.1 | UI runtime | MIT |
| `lucide-react` | 0.468.0 | Icon set | ISC |
| `vite` | 8.4.4 | Dev server/build tool | MIT |
| `@vitejs/plugin-react` | 5.2.0 | React plugin for Vite | MIT |
| `typescript` | 5.9.3 | Type checking | Apache-2.0 |

## Infrastructure images (`compose.yaml`)

| Image | Purpose | License/notes |
| --- | --- | --- |
| `postgres:18-alpine` | Change database | PostgreSQL License |
| `golang:1.26-alpine` (build stage) | Build Go binaries/goose | BSD-3-Clause (Go) |
| `alpine:3.21` | Runtime base | MIT |
| `node:22-alpine` (build stage) | Build React UI | MIT |
| `nginx:1.27-alpine` | Serve UI + reverse proxy | BSD-2-Clause |
