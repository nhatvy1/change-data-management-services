package services

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"CDMS/internal/change"
	sqlc "CDMS/sqlc/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRecord struct {
	Product     change.Product
	ContentHash string
	IngestedAt  time.Time
	LastChannel string
}

type ChangeRecord struct {
	ID              string
	ChangeKey       string
	ProductID       string
	ProductName     string
	SKU             string
	Version         int
	ContentHash     string
	Channel         string
	EventID         string
	SourceUpdatedAt time.Time
	ReceivedAt      time.Time
}

type IngestionEventRecord struct {
	ID        int64
	Channel   string
	Result    string
	ProductID string
	Version   int
	ChangeKey string
	Message   string
	CreatedAt time.Time
}

type PollingStateRecord struct {
	Watermark     *time.Time
	LastSuccessAt *time.Time
	UpdatedAt     time.Time
}

type PollingRunRecord struct {
	ID           string
	Trigger      string
	Status       string
	StartedAt    time.Time
	FinishedAt   time.Time
	Pages        int
	Fetched      int
	Accepted     int
	Duplicate    int
	Stale        int
	Conflict     int
	Failed       int
	ErrorMessage string
	Watermark    *time.Time
}

type ProcessChangeParams struct {
	Product     change.Product
	Channel     string
	EventID     string
	ChangeKey   string
	ContentHash string
}

type ProcessResult struct {
	Result    string
	ProductID string
	Version   int
	ChangeKey string
	Message   string
}

type EventRecordParams struct {
	Channel   string
	Result    string
	ProductID string
	Version   int
	ChangeKey string
	Message   string
}

type PollingRunParams struct {
	Trigger      string
	Status       string
	StartedAt    time.Time
	FinishedAt   time.Time
	Pages        int
	Fetched      int
	Accepted     int
	Duplicate    int
	Stale        int
	Conflict     int
	Failed       int
	ErrorMessage string
	Watermark    *time.Time
}

// CDMSRepository is the persistence boundary for the shared change pipeline
// and the read models used by the API/UI.
type CDMSRepository interface {
	ProcessChange(ctx context.Context, params ProcessChangeParams) (ProcessResult, error)
	InsertIngestionEvent(ctx context.Context, params EventRecordParams) error

	GetProduct(ctx context.Context, productID string) (ProductRecord, error)
	ListProducts(ctx context.Context, search string, limit, offset int) ([]ProductRecord, int64, error)

	ListChanges(ctx context.Context, channel string, limit, offset int) ([]ChangeRecord, int64, error)
	CountChangesByChannel(ctx context.Context) (map[string]int64, error)
	ListIngestionEvents(ctx context.Context, channel, result string, limit, offset int) ([]IngestionEventRecord, int64, error)
	CountIngestionEventsByResult(ctx context.Context) (map[string]int64, error)

	GetPollingState(ctx context.Context) (PollingStateRecord, error)
	UpdatePollingState(ctx context.Context, watermark *time.Time) error
	InsertPollingRun(ctx context.Context, params PollingRunParams) (PollingRunRecord, error)
	ListPollingRuns(ctx context.Context, limit int) ([]PollingRunRecord, error)
}

type sqlcCDMSRepository struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

func NewSQLCCDMSRepository(pool *pgxpool.Pool) CDMSRepository {
	if pool == nil {
		panic("services: pgxpool.Pool is nil")
	}
	return &sqlcCDMSRepository{
		pool:    pool,
		queries: sqlc.New(pool),
	}
}

// ProcessChange applies the exactly-once-change rule in one transaction.
//
// The transaction takes a per-product advisory lock, so concurrent processing
// of the same product is serialized, then compares versions:
//   - no stored product                -> accepted (insert)
//   - incoming version > stored        -> accepted (update)
//   - incoming version == stored/hash  -> duplicate (no product write)
//   - incoming version == stored/other -> conflict (no product write)
//   - incoming version < stored        -> stale (old data, ignored)
//
// The UNIQUE (product_id, version) constraint on product_changes is the final
// database-level guard against duplicate change records.
func (r *sqlcCDMSRepository) ProcessChange(ctx context.Context, params ProcessChangeParams) (ProcessResult, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return ProcessResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := r.queries.WithTx(tx)
	product := params.Product

	if err := qtx.AcquireProductLock(ctx, product.ProductID); err != nil {
		return ProcessResult{}, err
	}

	current, err := qtx.GetProductByID(ctx, product.ProductID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return ProcessResult{}, err
	}

	result := ProcessResult{
		ProductID: product.ProductID,
		Version:   product.Version,
		ChangeKey: params.ChangeKey,
	}

	switch {
	case errors.Is(err, pgx.ErrNoRows):
		if err := insertProduct(ctx, qtx, params); err != nil {
			return ProcessResult{}, err
		}
		if _, err := insertProductChange(ctx, qtx, params); err != nil {
			return ProcessResult{}, err
		}
		result.Result = change.ResultAccepted
		result.Message = "new product change accepted"

	case product.Version > int(current.Version):
		if err := updateProduct(ctx, qtx, params); err != nil {
			return ProcessResult{}, err
		}
		if _, err := insertProductChange(ctx, qtx, params); err != nil {
			return ProcessResult{}, err
		}
		result.Result = change.ResultAccepted
		result.Message = fmt.Sprintf("product change accepted (version %d -> %d)", current.Version, product.Version)

	case product.Version < int(current.Version):
		result.Result = change.ResultStale
		result.Message = fmt.Sprintf("stale change ignored: version %d is older than stored version %d", product.Version, current.Version)

	case params.ContentHash == current.ContentHash:
		result.Result = change.ResultDuplicate
		result.Message = "duplicate change ignored: same product, version and content already stored"

	default:
		result.Result = change.ResultConflict
		result.Message = "change key already processed with different content"
	}

	if err := qtx.InsertIngestionEvent(ctx, sqlc.InsertIngestionEventParams{
		Channel:   params.Channel,
		Result:    result.Result,
		ProductID: truncate(result.ProductID, change.MaxProductIDLength),
		Version:   int32(result.Version),
		ChangeKey: truncate(result.ChangeKey, 100),
		Message:   truncate(result.Message, 1000),
	}); err != nil {
		return ProcessResult{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return ProcessResult{}, err
	}

	return result, nil
}

func insertProduct(ctx context.Context, qtx *sqlc.Queries, params ProcessChangeParams) error {
	p := params.Product
	return qtx.InsertProduct(ctx, sqlc.InsertProductParams{
		ProductID:     p.ProductID,
		Sku:           p.SKU,
		Name:          p.Name,
		Description:   p.Description,
		Price:         change.FormatPrice(p.Price),
		StockQuantity: int32(p.StockQuantity),
		Status:        p.Status,
		Version:       int32(p.Version),
		UpdatedAt:     pgtype.Timestamptz{Time: p.UpdatedAt.UTC(), Valid: true},
		LastChannel:   params.Channel,
		ContentHash:   params.ContentHash,
	})
}

func updateProduct(ctx context.Context, qtx *sqlc.Queries, params ProcessChangeParams) error {
	p := params.Product
	return qtx.UpdateProduct(ctx, sqlc.UpdateProductParams{
		Sku:           p.SKU,
		Name:          p.Name,
		Description:   p.Description,
		Price:         change.FormatPrice(p.Price),
		StockQuantity: int32(p.StockQuantity),
		Status:        p.Status,
		Version:       int32(p.Version),
		UpdatedAt:     pgtype.Timestamptz{Time: p.UpdatedAt.UTC(), Valid: true},
		LastChannel:   params.Channel,
		ContentHash:   params.ContentHash,
		ProductID:     p.ProductID,
	})
}

func insertProductChange(ctx context.Context, qtx *sqlc.Queries, params ProcessChangeParams) (string, error) {
	p := params.Product
	return qtx.InsertProductChange(ctx, sqlc.InsertProductChangeParams{
		ChangeKey:       params.ChangeKey,
		ProductID:       p.ProductID,
		Version:         int32(p.Version),
		ContentHash:     params.ContentHash,
		Channel:         params.Channel,
		EventID:         params.EventID,
		SourceUpdatedAt: pgtype.Timestamptz{Time: p.UpdatedAt.UTC(), Valid: true},
	})
}

func (r *sqlcCDMSRepository) InsertIngestionEvent(ctx context.Context, params EventRecordParams) error {
	return r.queries.InsertIngestionEvent(ctx, sqlc.InsertIngestionEventParams{
		Channel:   params.Channel,
		Result:    params.Result,
		ProductID: truncate(params.ProductID, change.MaxProductIDLength),
		Version:   int32(params.Version),
		ChangeKey: truncate(params.ChangeKey, 100),
		Message:   truncate(params.Message, 1000),
	})
}

func (r *sqlcCDMSRepository) GetProduct(ctx context.Context, productID string) (ProductRecord, error) {
	row, err := r.queries.GetProductByID(ctx, productID)
	if err != nil {
		return ProductRecord{}, err
	}
	return productRecordFromRow(row)
}

func (r *sqlcCDMSRepository) ListProducts(ctx context.Context, search string, limit, offset int) ([]ProductRecord, int64, error) {
	search = strings.TrimSpace(search)
	total, err := r.queries.CountProducts(ctx, search)
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.queries.ListProducts(ctx, sqlc.ListProductsParams{
		Search:      search,
		LimitCount:  int32(limit),
		OffsetCount: int32(offset),
	})
	if err != nil {
		return nil, 0, err
	}

	items := make([]ProductRecord, 0, len(rows))
	for _, row := range rows {
		price, err := strconv.ParseFloat(strings.TrimSpace(row.Price), 64)
		if err != nil {
			return nil, 0, fmt.Errorf("parse product price %q: %w", row.Price, err)
		}
		items = append(items, ProductRecord{
			Product: change.Product{
				ProductID:     row.ProductID,
				SKU:           row.Sku,
				Name:          row.Name,
				Description:   row.Description,
				Price:         price,
				StockQuantity: int(row.StockQuantity),
				Status:        row.Status,
				Version:       int(row.Version),
				UpdatedAt:     row.UpdatedAt.Time.UTC(),
			},
			IngestedAt:  row.IngestedAt.Time.UTC(),
			LastChannel: row.LastChannel,
		})
	}
	return items, total, nil
}

func productRecordFromRow(row sqlc.GetProductByIDRow) (ProductRecord, error) {
	price, err := strconv.ParseFloat(strings.TrimSpace(row.Price), 64)
	if err != nil {
		return ProductRecord{}, fmt.Errorf("parse product price %q: %w", row.Price, err)
	}
	return ProductRecord{
		Product: change.Product{
			ProductID:     row.ProductID,
			SKU:           row.Sku,
			Name:          row.Name,
			Description:   row.Description,
			Price:         price,
			StockQuantity: int(row.StockQuantity),
			Status:        row.Status,
			Version:       int(row.Version),
			UpdatedAt:     row.UpdatedAt.Time.UTC(),
		},
		ContentHash: strings.TrimSpace(row.ContentHash),
		IngestedAt:  row.IngestedAt.Time.UTC(),
		LastChannel: row.LastChannel,
	}, nil
}

func (r *sqlcCDMSRepository) ListChanges(ctx context.Context, channel string, limit, offset int) ([]ChangeRecord, int64, error) {
	total, err := r.queries.CountChanges(ctx, channel)
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.queries.ListChanges(ctx, sqlc.ListChangesParams{
		Channel:     channel,
		LimitCount:  int32(limit),
		OffsetCount: int32(offset),
	})
	if err != nil {
		return nil, 0, err
	}
	items := make([]ChangeRecord, 0, len(rows))
	for _, row := range rows {
		items = append(items, ChangeRecord{
			ID:              row.ID,
			ChangeKey:       row.ChangeKey,
			ProductID:       row.ProductID,
			ProductName:     row.ProductName,
			SKU:             row.Sku,
			Version:         int(row.Version),
			ContentHash:     strings.TrimSpace(row.ContentHash),
			Channel:         row.Channel,
			EventID:         row.EventID,
			SourceUpdatedAt: row.SourceUpdatedAt.Time.UTC(),
			ReceivedAt:      row.ReceivedAt.Time.UTC(),
		})
	}
	return items, total, nil
}

func (r *sqlcCDMSRepository) CountChangesByChannel(ctx context.Context) (map[string]int64, error) {
	rows, err := r.queries.CountChangesByChannel(ctx)
	if err != nil {
		return nil, err
	}
	result := make(map[string]int64, len(rows))
	for _, row := range rows {
		result[row.Channel] = row.Total
	}
	return result, nil
}

func (r *sqlcCDMSRepository) ListIngestionEvents(ctx context.Context, channel, result string, limit, offset int) ([]IngestionEventRecord, int64, error) {
	total, err := r.queries.CountIngestionEvents(ctx, sqlc.CountIngestionEventsParams{
		Channel: channel,
		Result:  result,
	})
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.queries.ListIngestionEvents(ctx, sqlc.ListIngestionEventsParams{
		Channel:     channel,
		Result:      result,
		LimitCount:  int32(limit),
		OffsetCount: int32(offset),
	})
	if err != nil {
		return nil, 0, err
	}
	items := make([]IngestionEventRecord, 0, len(rows))
	for _, row := range rows {
		items = append(items, IngestionEventRecord{
			ID:        row.ID,
			Channel:   row.Channel,
			Result:    row.Result,
			ProductID: row.ProductID,
			Version:   int(row.Version),
			ChangeKey: row.ChangeKey,
			Message:   row.Message,
			CreatedAt: row.CreatedAt.Time.UTC(),
		})
	}
	return items, total, nil
}

func (r *sqlcCDMSRepository) CountIngestionEventsByResult(ctx context.Context) (map[string]int64, error) {
	rows, err := r.queries.CountIngestionEventsByResult(ctx)
	if err != nil {
		return nil, err
	}
	result := make(map[string]int64, len(rows))
	for _, row := range rows {
		result[row.Result] = row.Total
	}
	return result, nil
}

func (r *sqlcCDMSRepository) GetPollingState(ctx context.Context) (PollingStateRecord, error) {
	row, err := r.queries.GetPollingState(ctx)
	if err != nil {
		return PollingStateRecord{}, err
	}
	return PollingStateRecord{
		Watermark:     timePtrFromPG(row.Watermark),
		LastSuccessAt: timePtrFromPG(row.LastSuccessAt),
		UpdatedAt:     row.UpdatedAt.Time.UTC(),
	}, nil
}

func (r *sqlcCDMSRepository) UpdatePollingState(ctx context.Context, watermark *time.Time) error {
	return r.queries.UpdatePollingState(ctx, pgTimePtr(watermark))
}

func (r *sqlcCDMSRepository) InsertPollingRun(ctx context.Context, params PollingRunParams) (PollingRunRecord, error) {
	id, err := r.queries.InsertPollingRun(ctx, sqlc.InsertPollingRunParams{
		Trigger:      params.Trigger,
		Status:       params.Status,
		StartedAt:    pgtype.Timestamptz{Time: params.StartedAt.UTC(), Valid: true},
		FinishedAt:   pgtype.Timestamptz{Time: params.FinishedAt.UTC(), Valid: true},
		Pages:        int32(params.Pages),
		Fetched:      int32(params.Fetched),
		Accepted:     int32(params.Accepted),
		Duplicate:    int32(params.Duplicate),
		Stale:        int32(params.Stale),
		Conflict:     int32(params.Conflict),
		Failed:       int32(params.Failed),
		ErrorMessage: truncate(params.ErrorMessage, 2000),
		Watermark:    pgTimePtr(params.Watermark),
	})
	if err != nil {
		return PollingRunRecord{}, err
	}
	return PollingRunRecord{
		ID:           id,
		Trigger:      params.Trigger,
		Status:       params.Status,
		StartedAt:    params.StartedAt.UTC(),
		FinishedAt:   params.FinishedAt.UTC(),
		Pages:        params.Pages,
		Fetched:      params.Fetched,
		Accepted:     params.Accepted,
		Duplicate:    params.Duplicate,
		Stale:        params.Stale,
		Conflict:     params.Conflict,
		Failed:       params.Failed,
		ErrorMessage: params.ErrorMessage,
		Watermark:    params.Watermark,
	}, nil
}

func (r *sqlcCDMSRepository) ListPollingRuns(ctx context.Context, limit int) ([]PollingRunRecord, error) {
	rows, err := r.queries.ListPollingRuns(ctx, int32(limit))
	if err != nil {
		return nil, err
	}
	items := make([]PollingRunRecord, 0, len(rows))
	for _, row := range rows {
		items = append(items, PollingRunRecord{
			ID:           row.ID,
			Trigger:      row.Trigger,
			Status:       row.Status,
			StartedAt:    row.StartedAt.Time.UTC(),
			FinishedAt:   row.FinishedAt.Time.UTC(),
			Pages:        int(row.Pages),
			Fetched:      int(row.Fetched),
			Accepted:     int(row.Accepted),
			Duplicate:    int(row.Duplicate),
			Stale:        int(row.Stale),
			Conflict:     int(row.Conflict),
			Failed:       int(row.Failed),
			ErrorMessage: row.ErrorMessage,
			Watermark:    timePtrFromPG(row.Watermark),
		})
	}
	return items, nil
}

func pgTimePtr(t *time.Time) pgtype.Timestamptz {
	if t == nil || t.IsZero() {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}

func timePtrFromPG(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time.UTC()
	return &t
}

func truncate(value string, max int) string {
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	return string(runes[:max])
}
