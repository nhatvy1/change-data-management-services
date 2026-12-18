package services_test

import (
	"context"
	"testing"

	"CDMS/internal/services"
)

func TestHealthService_Check(t *testing.T) {
	tests := []struct {
		appEnv string
		want   string
	}{
		{"development", "dev"},
		{"", "dev"},
		{"stage", "stage"},
		{"staging", "stage"},
		{"production", "prod"},
		{"prod", "prod"},
	}

	for _, tc := range tests {
		t.Run(tc.appEnv, func(t *testing.T) {
			result, err := services.NewHealthService(tc.appEnv).Check(context.Background())
			if err != nil {
				t.Fatalf("Check: unexpected error: %v", err)
			}
			if result.Status != "ok" {
				t.Errorf("Check: got status %s, want ok", result.Status)
			}
			if result.Env != tc.want {
				t.Errorf("Check: got env %s, want %s", result.Env, tc.want)
			}
		})
	}
}
