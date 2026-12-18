package utils

import "testing"

func TestCamelToSnake(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"UserID", "user_id"},
		{"TotalAmount", "total_amount"},
		{"createdAt", "created_at"},
		{"APIKey", "api_key"},
		{"email", "email"},
		{"", ""},
	}

	for _, tc := range tests {
		if got := CamelToSnake(tc.in); got != tc.want {
			t.Errorf("CamelToSnake(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
