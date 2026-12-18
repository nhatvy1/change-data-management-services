package change

import (
	"strings"
	"testing"
	"time"
)

func validProduct() Product {
	return Product{
		ProductID:     "PRD-0001",
		SKU:           "SKU-0001",
		Name:          "Green Tea",
		Description:   "  Box of 20 tea bags  ",
		Price:         12.5,
		StockQuantity: 100,
		Status:        "ACTIVE",
		Version:       1,
		UpdatedAt:     time.Date(2026, 12, 18, 8, 0, 0, 123456789, time.FixedZone("ICT", 7*3600)),
	}
}

func TestNormalizeCanonicalizesProduct(t *testing.T) {
	got, err := Normalize(validProduct())
	if err != nil {
		t.Fatalf("Normalize() error = %v", err)
	}

	if got.Status != "active" {
		t.Errorf("status = %q, want active", got.Status)
	}
	if got.Description != "Box of 20 tea bags" {
		t.Errorf("description = %q", got.Description)
	}
	if !got.UpdatedAt.Equal(time.Date(2026, 12, 18, 1, 0, 0, 0, time.UTC)) {
		t.Errorf("updated_at = %s, want UTC second precision", got.UpdatedAt)
	}
	if got.Price != 12.5 {
		t.Errorf("price = %v, want 12.5", got.Price)
	}
}

func TestNormalizeRoundsPrice(t *testing.T) {
	p := validProduct()
	p.Price = 10.005

	got, err := Normalize(p)
	if err != nil {
		t.Fatalf("Normalize() error = %v", err)
	}
	if FormatPrice(got.Price) != "10.01" {
		t.Errorf("formatted price = %q, want 10.01", FormatPrice(got.Price))
	}
}

func TestNormalizeValidation(t *testing.T) {
	tests := []struct {
		name  string
		mut   func(*Product)
		field string
	}{
		{"missing product id", func(p *Product) { p.ProductID = " " }, "product_id"},
		{"bad product id", func(p *Product) { p.ProductID = "product id!" }, "product_id"},
		{"missing sku", func(p *Product) { p.SKU = "" }, "sku"},
		{"missing name", func(p *Product) { p.Name = "" }, "name"},
		{"bad status", func(p *Product) { p.Status = "deleted" }, "status"},
		{"negative price", func(p *Product) { p.Price = -1 }, "price"},
		{"negative stock", func(p *Product) { p.StockQuantity = -1 }, "stock_quantity"},
		{"zero version", func(p *Product) { p.Version = 0 }, "version"},
		{"missing time", func(p *Product) { p.UpdatedAt = time.Time{} }, "updated_at"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := validProduct()
			tc.mut(&p)

			_, err := Normalize(p)
			if err == nil {
				t.Fatal("Normalize() error = nil, want validation error")
			}
			vErr, ok := err.(*ValidationError)
			if !ok {
				t.Fatalf("error type = %T, want *ValidationError", err)
			}
			if _, exists := vErr.Fields[tc.field]; !exists {
				t.Errorf("fields = %v, want field %q", vErr.Fields, tc.field)
			}
		})
	}
}

func TestChangeIdentityAndHash(t *testing.T) {
	p1, _ := Normalize(validProduct())
	p2, _ := Normalize(validProduct())

	if got, want := p1.ChangeKey(), "PRD-0001:1"; got != want {
		t.Errorf("ChangeKey() = %q, want %q", got, want)
	}
	if p1.ContentHash() != p2.ContentHash() {
		t.Error("identical normalized payloads must have identical hashes")
	}

	p3 := validProduct()
	p3.StockQuantity++
	p3n, _ := Normalize(p3)
	if p1.ChangeKey() != p3n.ChangeKey() {
		t.Error("stock change without version bump must keep the same change key")
	}
	if p1.ContentHash() == p3n.ContentHash() {
		t.Error("different content must have a different hash")
	}

	p4 := validProduct()
	p4.Version = 2
	p4n, _ := Normalize(p4)
	if p1.ChangeKey() == p4n.ChangeKey() {
		t.Error("new version must produce a new change key")
	}
}

func TestParseTime(t *testing.T) {
	for _, input := range []string{
		"2026-12-18T08:00:00Z",
		"2026-12-18T15:00:00+07:00",
		"2026-12-18 15:00:00",
		"2026-12-18T15:00:00",
		"2026-12-18",
	} {
		got, err := ParseTime(input)
		if err != nil {
			t.Errorf("ParseTime(%q) error = %v", input, err)
			continue
		}
		if got.Location() != time.UTC || got.Nanosecond() != 0 {
			t.Errorf("ParseTime(%q) = %s, want UTC second precision", input, got)
		}
	}

	if _, err := ParseTime("not-a-date"); err == nil {
		t.Error("ParseTime(invalid) error = nil, want error")
	}
}

func TestFlexibleFloat(t *testing.T) {
	for _, payload := range []string{`12.5`, `"12.5"`} {
		got, err := DecodeProductJSON([]byte(`{
			"product_id":"PRD-1","sku":"SKU-1","name":"Tea","description":"",
			"price":` + payload + `,"stock_quantity":5,"status":"active",
			"version":1,"updated_at":"2026-12-18T08:00:00Z"
		}`))
		if err != nil {
			t.Fatalf("DecodeProductJSON(price=%s) error = %v", payload, err)
		}
		if got.Price != 12.5 {
			t.Errorf("price = %v, want 12.5", got.Price)
		}
	}

	if _, err := DecodeProductJSON([]byte(`{"price":"abc"}`)); err == nil {
		t.Error("DecodeProductJSON(invalid price) error = nil")
	}
}

func TestValidationErrorIsStable(t *testing.T) {
	p := validProduct()
	p.ProductID = ""
	p.SKU = ""
	_, err := Normalize(p)
	if err == nil {
		t.Fatal("expected validation error")
	}
	msg := err.Error()
	if !strings.HasPrefix(msg, "product_id:") {
		t.Errorf("Error() = %q, want sorted field order", msg)
	}
}
