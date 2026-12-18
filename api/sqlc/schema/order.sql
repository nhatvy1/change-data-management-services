CREATE SCHEMA IF NOT EXISTS app;

CREATE TABLE app.orders (
  id uuid PRIMARY KEY DEFAULT uuidv7(), 
  user_id uuid NOT NULL, 
  total_amount decimal(10, 2) NOT NULL, 
  status varchar(50) NOT NULL DEFAULT 'pending', 
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(), 
  CONSTRAINT fk_order_user FOREIGN KEY (user_id) REFERENCES app.users (id) ON DELETE RESTRICT
);

CREATE TABLE app.idempotency_orders (
  id uuid PRIMARY KEY DEFAULT uuidv7(), 
  idempotency_key VARCHAR(255) NOT NULL, 
  user_id uuid NOT NULL, 
  request_hash VARCHAR(64) NOT NULL, 
  order_id uuid UNIQUE, 
  response JSONB, 
  status VARCHAR(20) NOT NULL DEFAULT 'processing', 
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(), 
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(), 
  CONSTRAINT fk_idempotency_user FOREIGN KEY (user_id) REFERENCES app.users (id) ON DELETE RESTRICT, 
  CONSTRAINT fk_idempotency_order FOREIGN KEY (order_id) REFERENCES app.orders (id), 
  CONSTRAINT uq_idempotency_user_key UNIQUE (user_id, idempotency_key)
);