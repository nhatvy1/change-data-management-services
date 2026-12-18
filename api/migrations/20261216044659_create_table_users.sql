-- +goose Up
-- so tables must live in schema "app", not "public".
CREATE SCHEMA IF NOT EXISTS app;

CREATE TABLE IF NOT EXISTS app.users (
  id UUID PRIMARY KEY DEFAULT uuidv7(), 
  username VARCHAR(255) NOT NULL UNIQUE
);

-- +goose Down
DROP TABLE IF EXISTS app.users;
-- Schema "app" is intentionally kept: other tables may live there.

