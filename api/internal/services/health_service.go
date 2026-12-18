package services

import (
	"context"
	"strings"
)

type Health struct {
	Status string
	Env    string
}

type HealthService interface {
	Check(ctx context.Context) (Health, error)
}

type healthService struct {
	env string
}

func NewHealthService(appEnv string) HealthService {
	return &healthService{env: normalizeEnv(appEnv)}
}

func (s *healthService) Check(ctx context.Context) (Health, error) {
	return Health{Status: "ok", Env: s.env}, nil
}

func normalizeEnv(appEnv string) string {
	switch strings.ToLower(strings.TrimSpace(appEnv)) {
	case "product", "prod", "production":
		return "prod"
	case "stage", "staging":
		return "stage"
	case "", "dev", "development":
		return "dev"
	default:
		return strings.ToLower(strings.TrimSpace(appEnv))
	}
}
