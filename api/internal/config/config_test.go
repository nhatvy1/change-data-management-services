package config

import "testing"

func TestResolveEnvFile(t *testing.T) {
	tests := []struct {
		name    string
		envFile string
		appEnv  string
		want    string
	}{
		{name: "ENV_FILE wins over APP_ENV", envFile: "/run/secrets/app.env", appEnv: "prod", want: "/run/secrets/app.env"},
		{name: "prod", appEnv: "prod", want: ".env.prod"},
		{name: "production alias", appEnv: "production", want: ".env.prod"},
		{name: "stage", appEnv: "stage", want: ".env.stage"},
		{name: "staging alias", appEnv: "staging", want: ".env.stage"},
		{name: "development falls back to dev", appEnv: "development", want: ".env.dev"},
		{name: "empty falls back to dev", appEnv: "", want: ".env.dev"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ENV_FILE", tt.envFile)
			t.Setenv("APP_ENV", tt.appEnv)

			if got := ResolveEnvFile(); got != tt.want {
				t.Errorf("ResolveEnvFile() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSplitCSV(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  []string
	}{
		{name: "multiple origins", value: "http://a.test, http://b.test", want: []string{"http://a.test", "http://b.test"}},
		{name: "single origin", value: "http://a.test", want: []string{"http://a.test"}},
		{name: "empty items are dropped", value: " ,http://a.test,, ", want: []string{"http://a.test"}},
		{name: "empty value", value: "", want: []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := splitCSV(tt.value)
			if len(got) != len(tt.want) {
				t.Fatalf("splitCSV(%q) = %v, want %v", tt.value, got, tt.want)
			}
			for i := range tt.want {
				if got[i] != tt.want[i] {
					t.Errorf("splitCSV(%q)[%d] = %q, want %q", tt.value, i, got[i], tt.want[i])
				}
			}
		})
	}
}
