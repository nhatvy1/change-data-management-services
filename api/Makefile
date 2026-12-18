.PHONY: run-dev run-stage run-prod run-emulator build build-emulator run-built-dev run-built-stage run-built-prod test test-integration \
        goose-bin migrate-create migrate-up migrate-up-one migrate-down migrate-status \
        sqlc sqlc-bin

# ---------- App ----------
run-dev:
	go run cmd/api/main.go

run-stage:
	APP_ENV=stage ./bin/api

run-prod:
	APP_ENV=prod ./bin/api

run-emulator:
	go run ./cmd/inventory-emulator

build:
	go build -o bin/api ./cmd/api

build-emulator:
	go build -o bin/inventory-emulator ./cmd/inventory-emulator

run-built-dev: build
	./bin/api

run-built-stage: build
	APP_ENV=stage ./bin/api

run-built-prod: build
	APP_ENV=prod ./bin/api

test:
	go test ./...

# Integration test truncates CDMS tables in the target database.
# Usage: make test-integration TEST_DATABASE_URL=postgres://user:pass@localhost:5432/cdms_dev?sslmode=disable
test-integration:
	@test -n "$(TEST_DATABASE_URL)" || { echo "Usage: make test-integration TEST_DATABASE_URL=postgres://..."; exit 1; }
	TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test ./internal/services -run Integration -v -count=1

# ---------- SQLC (PostgreSQL) ----------
# Cài sqlc: go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
SQLC ?= sqlc

sqlc-bin:
	@command -v $(SQLC) >/dev/null || { echo "Chưa có sqlc trong PATH (xem hướng dẫn cài trong Makefile)"; exit 1; }

# Sinh code từ sqlc/queries + sqlc/schema vào sqlc/db
sqlc: sqlc-bin
	@$(SQLC) generate

# ---------- Migrations (goose + PostgreSQL) ----------
# Cài goose: go install github.com/pressly/goose/v3/cmd/goose@latest
GOOSE         ?= goose
GOOSE_DRIVER  ?= postgres
MIGRATION_DIR ?= migrations
TYPE          ?= sql

# Môi trường CHỈ nhận từ command line: make migrate-up APP_ENV=prod
# APP_ENV / ENV_FILE / DB_* / DATABASE_URL còn sót trong shell bị bỏ qua.
cli = $(if $(filter command line,$(origin $(1))),$($(1)))
ENV_ARG := $(call cli,APP_ENV)
ENV_NAME := $(if $(ENV_ARG),$(ENV_ARG),dev)
ifneq ($(filter staging,$(ENV_NAME)),)
override ENV_NAME := stage
endif
ifneq ($(filter production product,$(ENV_NAME)),)
override ENV_NAME := prod
endif
MIGRATE_FILE := $(or $(call cli,ENV_FILE),.env.$(ENV_NAME))

# Nạp cấu hình, in database đích (ẩn mật khẩu)
define LOAD_DSN
case "$(ENV_NAME)" in dev|stage|prod) ;; *) echo "APP_ENV phải là dev, stage hoặc prod"; exit 1;; esac; \
if [ "$(origin DATABASE_URL)" = "command line" ]; then dsn="$$DATABASE_URL"; src="command line"; \
else \
  [ -f "$(MIGRATE_FILE)" ] || { echo "Không tìm thấy $(MIGRATE_FILE)"; exit 1; }; \
  unset DATABASE_URL DB_HOST DB_PORT DB_NAME DB_USER DB_PASSWORD DB_SSLMODE; \
  . "$(abspath $(MIGRATE_FILE))"; src="$(MIGRATE_FILE)"; \
  dsn="$${DATABASE_URL:-host=$${DB_HOST:-localhost} port=$${DB_PORT:-5432} user=$${DB_USER:-postgres} password=$${DB_PASSWORD} dbname=$${DB_NAME:-change_data_management} sslmode=$${DB_SSLMODE:-disable}}"; \
fi; \
echo "==> [$(ENV_NAME)] nguồn: $$src"; \
printf '%s\n' "$$dsn" | sed -E 's/password=[^ ]*/password=***/; s#(://[^:/@]*):[^ ]*@#\1:***@#';
endef

# Lệnh làm thay đổi DB prod phải gõ "prod" để xác nhận (CI: CONFIRM=prod)
CONFIRM_PROD = if [ "$(ENV_NAME)" = prod ] && [ "$(CONFIRM)" != prod ]; then \
	printf 'Gõ "prod" để tiếp tục: '; read ans; [ "$$ans" = prod ] || { echo "Đã hủy"; exit 1; }; fi;

GOOSE_RUN = GOOSE_DRIVER="$(GOOSE_DRIVER)" GOOSE_DBSTRING="$$dsn" $(GOOSE) -dir "$(MIGRATION_DIR)"

goose-bin:
	@command -v $(GOOSE) >/dev/null || { echo "Chưa có goose trong PATH (xem hướng dẫn cài trong Makefile)"; exit 1; }

# make migrate-create NAME=create_users [TYPE=sql|go]
migrate-create: goose-bin
	@test -n "$(NAME)" || { echo "Usage: make migrate-create NAME=create_users [TYPE=sql|go]"; exit 1; }
	@$(GOOSE) -dir "$(MIGRATION_DIR)" create "$(NAME)" "$(TYPE)"

migrate-status: goose-bin
	@$(LOAD_DSN) $(GOOSE_RUN) status

migrate-up migrate-down: goose-bin
	@$(LOAD_DSN) $(CONFIRM_PROD) $(GOOSE_RUN) $(@:migrate-%=%)

migrate-up-one: goose-bin
	@$(LOAD_DSN) $(CONFIRM_PROD) $(GOOSE_RUN) up-by-one
