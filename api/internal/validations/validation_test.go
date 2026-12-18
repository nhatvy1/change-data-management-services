package validations

import (
	"testing"

	"github.com/go-playground/validator/v10"
)

func TestRegisterCustomValidation(t *testing.T) {
	v := validator.New()
	RegisterCustomValidation(v)

	type request struct {
		UserID      string `validate:"required,uuid"`
		TotalAmount string `validate:"required,decimal"`
	}

	t.Run("valid", func(t *testing.T) {
		err := v.Struct(request{
			UserID:      "11111111-1111-1111-1111-111111111111",
			TotalAmount: "123.45",
		})
		if err != nil {
			t.Fatalf("Struct() error = %v, want nil", err)
		}
	})

	for _, tc := range []struct {
		name string
		req  request
	}{
		{
			name: "invalid uuid",
			req:  request{UserID: "not-a-uuid", TotalAmount: "1.00"},
		},
		{
			name: "invalid decimal",
			req:  request{UserID: "11111111-1111-1111-1111-111111111111", TotalAmount: "-1"},
		},
		{
			name: "zero amount",
			req:  request{UserID: "11111111-1111-1111-1111-111111111111", TotalAmount: "0.00"},
		},
		{
			name: "too many decimal places",
			req:  request{UserID: "11111111-1111-1111-1111-111111111111", TotalAmount: "1.234"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := v.Struct(tc.req); err == nil {
				t.Fatal("Struct() error = nil, want validation error")
			}
		})
	}
}
