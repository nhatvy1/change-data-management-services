package database

import (
	"testing"
	"time"

	"CDMS/internal/config"
)

func TestNewPostgresPoolConfig(t *testing.T) {
	cfg := &config.Config{
		DBDriver:          "postgres",
		DBHost:            "localhost",
		DBPort:            5432,
		DBName:            "task manager",
		DBUser:            "database user",
		DBPassword:        "p@ss:word",
		DBSSLMode:         "disable",
		DBMaxOpenConns:    12,
		DBConnMaxLifetime: 3 * time.Minute,
	}

	poolConfig, err := newPostgresPoolConfig(cfg)
	if err != nil {
		t.Fatalf("newPostgresPoolConfig() error = %v", err)
	}

	if got, want := poolConfig.ConnConfig.Database, cfg.DBName; got != want {
		t.Errorf("database = %q, want %q", got, want)
	}
	if got, want := poolConfig.ConnConfig.User, cfg.DBUser; got != want {
		t.Errorf("user = %q, want %q", got, want)
	}
	if got, want := poolConfig.ConnConfig.Password, cfg.DBPassword; got != want {
		t.Errorf("password = %q, want %q", got, want)
	}
	if got, want := poolConfig.ConnConfig.RuntimeParams["search_path"], postgresSchema; got != want {
		t.Errorf("search_path = %q, want %q", got, want)
	}
	if got, want := poolConfig.MaxConns, int32(cfg.DBMaxOpenConns); got != want {
		t.Errorf("max connections = %d, want %d", got, want)
	}
	if got, want := poolConfig.MaxConnLifetime, cfg.DBConnMaxLifetime; got != want {
		t.Errorf("max connection lifetime = %s, want %s", got, want)
	}
}

func TestNewPostgresPoolConfigRejectsUnsupportedDriver(t *testing.T) {
	cfg := &config.Config{DBDriver: "mysql"}

	if _, err := newPostgresPoolConfig(cfg); err == nil {
		t.Fatal("newPostgresPoolConfig() error = nil, want unsupported driver error")
	}
}
