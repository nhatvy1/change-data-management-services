package services

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"CDMS/internal/change"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

// TestProcessChangeIntegration exercises the real PostgreSQL repository.
// It is skipped unless TEST_DATABASE_URL is set and TRUNCATES the CDMS tables
// in that database, so only point it at a disposable/test database.
func TestProcessChangeIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping PostgreSQL integration test")
	}

	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = "app"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("connect PostgreSQL: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping PostgreSQL: %v", err)
	}

	reset := func() {
		t.Helper()
		_, err := pool.Exec(ctx, `
			TRUNCATE app.ingestion_events, app.product_changes, app.products, app.polling_runs RESTART IDENTITY;
			UPDATE app.polling_state SET watermark = NULL, last_success_at = NULL, updated_at = now() WHERE id = 1;
		`)
		if err != nil {
			t.Fatalf("reset tables: %v", err)
		}
	}
	reset()
	defer reset()

	repo := NewSQLCCDMSRepository(pool)
	service := NewChangeService(repo, zap.NewNop())

	updatedAt := time.Date(2026, 12, 18, 8, 0, 0, 0, time.UTC)
	base := change.Product{
		ProductID: "IT-PRD-0001", SKU: "IT-SKU-1", Name: "Integration Tea",
		Description: "Test product", Price: 12.5, StockQuantity: 100,
		Status: "active", Version: 1, UpdatedAt: updatedAt,
	}

	t.Run("cross-channel duplicate, update, stale and conflict", func(t *testing.T) {
		reset()

		mustResult := func(channel, eventID string, product change.Product, want string) ProcessResult {
			t.Helper()
			result, err := service.Process(ctx, channel, eventID, product)
			if err != nil {
				t.Fatalf("Process(%s, v%d): %v", channel, product.Version, err)
			}
			if result.Result != want {
				t.Errorf("Process(%s, v%d) = %q, want %q (%s)", channel, product.Version, result.Result, want, result.Message)
			}
			return result
		}

		// The same change arrives through all three channels.
		mustResult(change.ChannelPolling, "", base, change.ResultAccepted)
		mustResult(change.ChannelWebhook, "evt-1", base, change.ResultDuplicate)
		mustResult(change.ChannelExcel, "", base, change.ResultDuplicate)

		// A newer version is a new change and must update the current state.
		v2 := base
		v2.Version = 2
		v2.StockQuantity = 42
		v2.Price = 13.75
		mustResult(change.ChannelWebhook, "evt-2", v2, change.ResultAccepted)

		// An older version must never overwrite newer data.
		mustResult(change.ChannelExcel, "", base, change.ResultStale)

		// Same change key with different content is rejected as a conflict.
		conflict := v2
		conflict.StockQuantity = 999
		mustResult(change.ChannelExcel, "", conflict, change.ResultConflict)

		// Another newer version is accepted again.
		v3 := base
		v3.Version = 3
		v3.Name = "Integration Tea v3"
		mustResult(change.ChannelPolling, "", v3, change.ResultAccepted)

		page, err := service.ListProducts(ctx, "Integration", 1, 20)
		if err != nil {
			t.Fatalf("ListProducts: %v", err)
		}
		if page.Total != 1 || len(page.Items) != 1 {
			t.Fatalf("products total = %d, items = %d, want 1", page.Total, len(page.Items))
		}
		stored := page.Items[0]
		if stored.Product.Version != 3 || stored.Product.Name != "Integration Tea v3" {
			t.Errorf("stored product = v%d %q, want v3 Integration Tea v3", stored.Product.Version, stored.Product.Name)
		}

		changes, err := service.ListChanges(ctx, "", 1, 20)
		if err != nil {
			t.Fatalf("ListChanges: %v", err)
		}
		if changes.Total != 3 {
			t.Errorf("changes total = %d, want 3 (v1, v2, v3 only)", changes.Total)
		}

		summary, err := service.Summary(ctx)
		if err != nil {
			t.Fatalf("Summary: %v", err)
		}
		wantCounts := map[string]int64{
			change.ResultAccepted:  3,
			change.ResultDuplicate: 2,
			change.ResultStale:     1,
			change.ResultConflict:  1,
		}
		for result, want := range wantCounts {
			if got := summary.EventCounts[result]; got != want {
				t.Errorf("event count %q = %d, want %d", result, got, want)
			}
		}
	})

	t.Run("concurrent same change from many goroutines", func(t *testing.T) {
		reset()

		const workers = 24
		channels := []string{change.ChannelPolling, change.ChannelWebhook, change.ChannelExcel}
		start := make(chan struct{})
		results := make(chan ProcessResult, workers)
		errs := make(chan error, workers)

		var wg sync.WaitGroup
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func(index int) {
				defer wg.Done()
				<-start
				channel := channels[index%len(channels)]
				result, err := service.Process(ctx, channel, "", base)
				if err != nil {
					errs <- err
					return
				}
				results <- result
			}(i)
		}

		close(start)
		wg.Wait()
		close(results)
		close(errs)

		for err := range errs {
			t.Fatalf("concurrent Process returned error: %v", err)
		}

		counts := map[string]int{}
		for result := range results {
			counts[result.Result]++
		}
		if counts[change.ResultAccepted] != 1 {
			t.Errorf("accepted = %d, want exactly 1", counts[change.ResultAccepted])
		}
		if counts[change.ResultDuplicate] != workers-1 {
			t.Errorf("duplicate = %d, want %d", counts[change.ResultDuplicate], workers-1)
		}

		products, err := service.ListProducts(ctx, "", 1, 10)
		if err != nil {
			t.Fatalf("ListProducts: %v", err)
		}
		if products.Total != 1 {
			t.Errorf("product rows = %d, want 1", products.Total)
		}
		changes, err := service.ListChanges(ctx, "", 1, 10)
		if err != nil {
			t.Fatalf("ListChanges: %v", err)
		}
		if changes.Total != 1 {
			t.Errorf("product_changes rows = %d, want 1", changes.Total)
		}
	})
}
