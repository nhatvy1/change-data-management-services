package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv  string
	AppPort int
	AppName string

	DBDriver          string
	DBHost            string
	DBPort            int
	DBName            string
	DBUser            string
	DBPassword        string
	DBSSLMode         string
	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLifetime time.Duration

	LogLevel  string
	LogFormat string

	CORSAllowedOrigins []string

	// Inventory emulator + scheduled polling configuration.
	InventoryBaseURL    string
	InventoryTimeout    time.Duration
	InventoryMaxRetries int
	InventoryRetryDelay time.Duration
	PollEnabled         bool
	PollInterval        time.Duration
	PollPageSize        int
}

func LoadConfig() (*Config, error) {
	// Biến môi trường đã tồn tại (từ CI/CD, Docker, K8s...) luôn được ưu tiên;
	// godotenv.Load chỉ bổ sung các biến còn thiếu từ file env được chọn.
	envFile := ResolveEnvFile()
	if err := godotenv.Load(envFile); err != nil &&
		!errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("load %s: %w", envFile, err)
	}

	cfg := &Config{
		AppEnv:     getEnv("APP_ENV", "development"),
		AppName:    getEnv("APP_NAME", "change-data-management-service"),
		DBDriver:   getEnv("DB_DRIVER", "postgres"),
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBName:     getEnv("DB_NAME", "change_data_management"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),
		LogLevel:   getEnv("LOG_LEVEL", "debug"),
		LogFormat:  getEnv("LOG_FORMAT", "json"),

		CORSAllowedOrigins: splitCSV(getEnv(
			"CORS_ALLOWED_ORIGINS",
			"http://localhost:3000,http://localhost:5173,http://localhost:8080,http://127.0.0.1:3000,http://127.0.0.1:5173,http://127.0.0.1:8080",
		)),

		InventoryBaseURL: getEnv("INVENTORY_BASE_URL", "http://localhost:4100"),
	}

	var err error

	if cfg.PollEnabled, err = getBool("POLL_ENABLED", true); err != nil {
		return nil, err
	}
	if cfg.InventoryTimeout, err = getDuration("INVENTORY_TIMEOUT", 2*time.Second); err != nil {
		return nil, err
	}
	if cfg.InventoryMaxRetries, err = getInt("INVENTORY_MAX_RETRIES", 2); err != nil {
		return nil, err
	}
	if cfg.InventoryRetryDelay, err = getDuration("INVENTORY_RETRY_DELAY", 200*time.Millisecond); err != nil {
		return nil, err
	}
	if cfg.PollInterval, err = getDuration("POLL_INTERVAL", 30*time.Second); err != nil {
		return nil, err
	}
	if cfg.PollPageSize, err = getInt("POLL_PAGE_SIZE", 100); err != nil {
		return nil, err
	}

	if cfg.AppPort, err = getInt("APP_PORT", 4000); err != nil {
		return nil, err
	}

	if cfg.DBPort, err = getInt("DB_PORT", 5432); err != nil {
		return nil, err
	}

	if cfg.DBMaxOpenConns, err = getInt("DB_MAX_OPEN_CONNS", 25); err != nil {
		return nil, err
	}

	if cfg.DBMaxIdleConns, err = getInt("DB_MAX_IDLE_CONNS", 10); err != nil {
		return nil, err
	}

	if cfg.DBConnMaxLifetime, err = getDuration(
		"DB_CONN_MAX_LIFETIME", 5*time.Minute,
	); err != nil {
		return nil, err
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// ResolveEnvFile chọn file env theo thứ tự ưu tiên:
//  1. ENV_FILE (đường dẫn tùy ý, tiện mount secret trong CI/CD/container)
//  2. APP_ENV: prod|production|product -> .env.prod,
//     stage|staging -> .env.stage, còn lại -> .env.dev
func ResolveEnvFile() string {
	if f := os.Getenv("ENV_FILE"); f != "" {
		return f
	}

	switch os.Getenv("APP_ENV") {
	case "prod", "production", "product":
		return ".env.prod"
	case "stage", "staging":
		return ".env.stage"
	default:
		return ".env.dev"
	}
}

func getEnv(key, fallback string) string {
	value, exists := os.LookupEnv(key)
	if !exists {
		return fallback
	}

	return value
}

func getBool(key string, fallback bool) (bool, error) {
	value := getEnv(key, strconv.FormatBool(fallback))
	result, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("invalid %s: %w", key, err)
	}
	return result, nil
}

func getInt(key string, fallback int) (int, error) {
	value := getEnv(key, strconv.Itoa(fallback))

	result, err := strconv.Atoi(value)

	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}

	return result, nil
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}

func getDuration(key string, fallback time.Duration) (time.Duration, error) {
	value := getEnv(key, fallback.String())

	result, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}

	return result, nil
}

func (c *Config) Validate() error {
	if c.AppPort < 1 || c.AppPort > 65535 {
		return fmt.Errorf("APP_PORT must be between 1 and 65535")
	}

	if c.DBPort < 1 || c.DBPort > 65535 {
		return fmt.Errorf("DB_PORT must be between 1 and 65535")
	}

	if c.DBMaxOpenConns < 1 || int64(c.DBMaxOpenConns) > 1<<31-1 {
		return fmt.Errorf("DB_MAX_OPEN_CONNS must be between 1 and %d", 1<<31-1)
	}

	if c.DBMaxIdleConns < 0 {
		return fmt.Errorf("DB_MAX_IDLE_CONNS must be non-negative")
	}

	if c.DBConnMaxLifetime < 0 {
		return fmt.Errorf("DB_CONN_MAX_LIFETIME must be non-negative")
	}

	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("invalid LOG_LEVEL: %s", c.LogLevel)
	}

	switch c.LogFormat {
	case "json", "console":
	default:
		return fmt.Errorf("invalid LOG_FORMAT: %s", c.LogFormat)
	}

	if strings.TrimSpace(c.InventoryBaseURL) == "" {
		return fmt.Errorf("INVENTORY_BASE_URL must not be empty")
	}
	if c.InventoryTimeout <= 0 {
		return fmt.Errorf("INVENTORY_TIMEOUT must be positive")
	}
	if c.InventoryMaxRetries < 0 || c.InventoryMaxRetries > 10 {
		return fmt.Errorf("INVENTORY_MAX_RETRIES must be between 0 and 10")
	}
	if c.InventoryRetryDelay < 0 {
		return fmt.Errorf("INVENTORY_RETRY_DELAY must be non-negative")
	}
	if c.PollInterval < 5*time.Second || c.PollInterval > time.Hour {
		return fmt.Errorf("POLL_INTERVAL must be between 5s and 1h")
	}
	if c.PollPageSize < 1 || c.PollPageSize > 200 {
		return fmt.Errorf("POLL_PAGE_SIZE must be between 1 and 200")
	}

	return nil
}
