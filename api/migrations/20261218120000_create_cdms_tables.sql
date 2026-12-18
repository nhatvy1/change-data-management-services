-- +goose Up
-- Core CDMS tables. Everything lives in schema "app" (search_path=app).
CREATE SCHEMA IF NOT EXISTS app;

-- Current state of each product. Only the newest version is ever stored here.
CREATE TABLE app.products (
  product_id VARCHAR(64) PRIMARY KEY,
  sku VARCHAR(64) NOT NULL,
  name VARCHAR(255) NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  price NUMERIC(14, 2) NOT NULL CHECK (price >= 0),
  stock_quantity INTEGER NOT NULL CHECK (stock_quantity >= 0),
  status VARCHAR(30) NOT NULL,
  version INTEGER NOT NULL CHECK (version >= 1),
  updated_at TIMESTAMPTZ NOT NULL,
  ingested_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  last_channel VARCHAR(20) NOT NULL,
  content_hash CHAR(64) NOT NULL
);

CREATE INDEX products_updated_at_idx ON app.products (updated_at DESC);
CREATE INDEX products_name_idx ON app.products (name);

-- Accepted change log. A change is identified by (product_id, version).
-- Only change metadata is stored; old product snapshots are never persisted.
CREATE TABLE app.product_changes (
  id UUID PRIMARY KEY DEFAULT uuidv7(),
  change_key VARCHAR(100) NOT NULL UNIQUE,
  product_id VARCHAR(64) NOT NULL REFERENCES app.products (product_id) ON DELETE CASCADE,
  version INTEGER NOT NULL CHECK (version >= 1),
  content_hash CHAR(64) NOT NULL,
  channel VARCHAR(20) NOT NULL,
  event_id VARCHAR(255) NOT NULL DEFAULT '',
  source_updated_at TIMESTAMPTZ NOT NULL,
  received_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT uq_product_changes_product_version UNIQUE (product_id, version)
);

CREATE INDEX product_changes_received_at_idx ON app.product_changes (received_at DESC);
CREATE INDEX product_changes_product_idx ON app.product_changes (product_id, version DESC);

-- Operational audit log for every ingestion attempt (accepted, duplicate,
-- stale, conflict, rejected). This is not product data and never affects the
-- current product state.
CREATE TABLE app.ingestion_events (
  id BIGSERIAL PRIMARY KEY,
  channel VARCHAR(20) NOT NULL,
  result VARCHAR(20) NOT NULL,
  product_id VARCHAR(64) NOT NULL DEFAULT '',
  version INTEGER NOT NULL DEFAULT 0,
  change_key VARCHAR(100) NOT NULL DEFAULT '',
  message TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX ingestion_events_created_idx ON app.ingestion_events (created_at DESC);
CREATE INDEX ingestion_events_channel_result_idx ON app.ingestion_events (channel, result);

-- One row per polling attempt.
CREATE TABLE app.polling_runs (
  id UUID PRIMARY KEY DEFAULT uuidv7(),
  trigger VARCHAR(20) NOT NULL,
  status VARCHAR(20) NOT NULL,
  started_at TIMESTAMPTZ NOT NULL,
  finished_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  pages INTEGER NOT NULL DEFAULT 0,
  fetched INTEGER NOT NULL DEFAULT 0,
  accepted INTEGER NOT NULL DEFAULT 0,
  duplicate INTEGER NOT NULL DEFAULT 0,
  stale INTEGER NOT NULL DEFAULT 0,
  conflict INTEGER NOT NULL DEFAULT 0,
  failed INTEGER NOT NULL DEFAULT 0,
  error_message TEXT NOT NULL DEFAULT '',
  watermark TIMESTAMPTZ
);

CREATE INDEX polling_runs_started_idx ON app.polling_runs (started_at DESC);

-- Durable polling cursor. A single row (id = 1) is used by this single-node
-- prototype. The watermark is only advanced after a complete, error-free scan.
CREATE TABLE app.polling_state (
  id SMALLINT PRIMARY KEY CHECK (id = 1),
  watermark TIMESTAMPTZ,
  last_success_at TIMESTAMPTZ,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO app.polling_state (id) VALUES (1) ON CONFLICT DO NOTHING;

-- +goose Down
DROP TABLE IF EXISTS app.polling_state;
DROP TABLE IF EXISTS app.polling_runs;
DROP TABLE IF EXISTS app.ingestion_events;
DROP TABLE IF EXISTS app.product_changes;
DROP TABLE IF EXISTS app.products;
-- Schema "app" is intentionally kept: other tables may live there.
