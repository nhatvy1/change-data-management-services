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

CREATE TABLE app.polling_state (
  id SMALLINT PRIMARY KEY CHECK (id = 1),
  watermark TIMESTAMPTZ,
  last_success_at TIMESTAMPTZ,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
