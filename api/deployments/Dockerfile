FROM golang:1.26-alpine AS build

WORKDIR /src

COPY api/go.mod api/go.sum ./
RUN go mod download

COPY api/cmd ./cmd
COPY api/internal ./internal
COPY api/sqlc ./sqlc

RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/cdms ./cmd/api \
    && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/inventory-emulator ./cmd/inventory-emulator \
    && GOBIN=/out go install github.com/pressly/goose/v3/cmd/goose@v3.30.2

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata wget \
    && adduser -D -H -u 10001 appuser

COPY --from=build /out/cdms /out/inventory-emulator /out/goose /usr/local/bin/
COPY api/migrations /migrations

USER appuser

EXPOSE 4000 4100

CMD ["cdms"]
