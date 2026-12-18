package database

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strconv"

	"CDMS/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

const postgresSchema = "app"

func ConnectPostgres(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	poolConfig, err := newPostgresPoolConfig(cfg)
	if err != nil {
		return nil, err
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("create PostgreSQL connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping PostgreSQL: %w", err)
	}

	var currentSchema string
	if err := pool.QueryRow(ctx, "SELECT current_schema()").Scan(&currentSchema); err != nil {
		pool.Close()
		return nil, fmt.Errorf("verify PostgreSQL schema %q: %w", postgresSchema, err)
	}
	if currentSchema != postgresSchema {
		pool.Close()
		return nil, fmt.Errorf("verify PostgreSQL schema: expected %q, got %q", postgresSchema, currentSchema)
	}

	return pool, nil
}

func newPostgresPoolConfig(cfg *config.Config) (*pgxpool.Config, error) {
	if cfg == nil {
		return nil, fmt.Errorf("configure PostgreSQL connection: config is nil")
	}
	if cfg.DBDriver != "postgres" {
		return nil, fmt.Errorf("configure PostgreSQL connection: DB_DRIVER must be postgres")
	}
	if cfg.DBMaxOpenConns < 1 || int64(cfg.DBMaxOpenConns) > 1<<31-1 {
		return nil, fmt.Errorf("configure PostgreSQL connection: DB_MAX_OPEN_CONNS must be between 1 and %d", 1<<31-1)
	}

	connURL := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.DBUser, cfg.DBPassword),
		Host:   net.JoinHostPort(cfg.DBHost, strconv.Itoa(cfg.DBPort)),
		Path:   "/" + cfg.DBName,
	}
	query := url.Values{}
	query.Set("sslmode", cfg.DBSSLMode)
	connURL.RawQuery = query.Encode()

	poolConfig, err := pgxpool.ParseConfig(connURL.String())
	if err != nil {
		return nil, fmt.Errorf("parse PostgreSQL connection config: %w", err)
	}

	poolConfig.MaxConns = int32(cfg.DBMaxOpenConns)
	poolConfig.MaxConnLifetime = cfg.DBConnMaxLifetime
	poolConfig.ConnConfig.RuntimeParams["search_path"] = postgresSchema

	return poolConfig, nil
}
