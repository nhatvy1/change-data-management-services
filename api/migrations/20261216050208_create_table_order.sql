-- +goose Up
CREATE SCHEMA IF NOT EXISTS app;

CREATE TABLE app.orders (
  id uuid PRIMARY KEY DEFAULT uuidv7(), 
  user_id uuid NOT NULL, 
  total_amount decimal(10, 2) NOT NULL, 
  status varchar(50) NOT NULL DEFAULT 'pending', 
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(), 
  CONSTRAINT fk_order_user FOREIGN KEY (user_id) REFERENCES app.users (id) ON DELETE RESTRICT
);

-- +goose Down
DROP TABLE IF EXISTS app.orders;
