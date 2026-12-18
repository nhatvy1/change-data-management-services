package inventory

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestListProductsBuildsQueryAndDecodes(t *testing.T) {
	var gotQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"items":[{
				"product_id":"PRD-1","sku":"SKU-1","name":"Tea","description":"",
				"price":12.5,"stock_quantity":3,"status":"active","version":2,
				"updated_at":"2026-12-18T08:00:00Z"
			}],
			"pagination":{"page":2,"page_size":50,"total":1,"total_pages":1}
		}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, time.Second, 0, 0)
	since := time.Date(2026, 12, 18, 7, 0, 0, 0, time.UTC)
	page, err := client.ListProducts(context.Background(), &since, 2, 50)
	if err != nil {
		t.Fatalf("ListProducts() error = %v", err)
	}
	if gotQuery == "" {
		t.Fatal("expected query parameters")
	}
	if page.Pagination.Total != 1 || len(page.Items) != 1 {
		t.Fatalf("page = %+v", page)
	}
	product, err := page.Items[0].ToProduct()
	if err != nil {
		t.Fatalf("ToProduct() error = %v", err)
	}
	if product.ChangeKey() != "PRD-1:2" {
		t.Errorf("change key = %q, want PRD-1:2", product.ChangeKey())
	}
}

func TestListProductsRetriesTransientErrors(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) < 3 {
			http.Error(w, "temporarily unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[],"pagination":{"page":1,"page_size":50,"total":0,"total_pages":0}}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, time.Second, 2, time.Millisecond)
	if _, err := client.ListProducts(context.Background(), nil, 1, 50); err != nil {
		t.Fatalf("ListProducts() error = %v", err)
	}
	if got := attempts.Load(); got != 3 {
		t.Errorf("attempts = %d, want 3", got)
	}
}

func TestListProductsDoesNotRetryClientErrors(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		http.Error(w, "bad request", http.StatusBadRequest)
	}))
	defer server.Close()

	client := NewClient(server.URL, time.Second, 3, time.Millisecond)
	if _, err := client.ListProducts(context.Background(), nil, 1, 50); err == nil {
		t.Fatal("ListProducts() error = nil, want error")
	}
	if got := attempts.Load(); got != 1 {
		t.Errorf("attempts = %d, want 1", got)
	}
}

func TestListProductsTimesOut(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(150 * time.Millisecond)
		_, _ = w.Write([]byte(`{"items":[],"pagination":{}}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, 30*time.Millisecond, 1, time.Millisecond)
	if _, err := client.ListProducts(context.Background(), nil, 1, 50); err == nil {
		t.Fatal("ListProducts() error = nil, want timeout error")
	}
}
