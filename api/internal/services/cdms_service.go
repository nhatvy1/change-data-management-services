package services

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"CDMS/internal/change"
	"CDMS/internal/utils"

	"go.uber.org/zap"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

type ProductPage struct {
	Items      []ProductRecord
	Page       int
	PageSize   int
	Total      int64
	TotalPages int
}

type ChangePage struct {
	Items      []ChangeRecord
	Page       int
	PageSize   int
	Total      int64
	TotalPages int
}

type EventPage struct {
	Items      []IngestionEventRecord
	Page       int
	PageSize   int
	Total      int64
	TotalPages int
}

type Summary struct {
	ProductsTotal    int64
	ChangesTotal     int64
	EventCounts      map[string]int64
	ChangesByChannel map[string]int64
	RecentChanges    []ChangeRecord
	RecentEvents     []IngestionEventRecord
}

type ChangeService interface {
	Process(ctx context.Context, channel, eventID string, product change.Product) (ProcessResult, error)
	RecordRejected(ctx context.Context, channel, productID string, version int, message string)

	ListProducts(ctx context.Context, search string, page, pageSize int) (ProductPage, error)
	ListChanges(ctx context.Context, channel string, page, pageSize int) (ChangePage, error)
	ListEvents(ctx context.Context, channel, result string, page, pageSize int) (EventPage, error)
	Summary(ctx context.Context) (Summary, error)
}

type changeService struct {
	repo CDMSRepository
	log  *zap.Logger
}

func NewChangeService(repo CDMSRepository, log *zap.Logger) ChangeService {
	if repo == nil {
		panic("services: CDMSRepository is nil")
	}
	if log == nil {
		log = zap.NewNop()
	}
	return &changeService{repo: repo, log: log}
}

// Process is the single shared pipeline used by polling, webhook and Excel.
func (s *changeService) Process(ctx context.Context, channel, eventID string, product change.Product) (ProcessResult, error) {
	if !change.IsValidChannel(channel) {
		return ProcessResult{}, utils.NewAppError(http.StatusBadRequest, "invalid ingestion channel", nil)
	}

	cleanEventID, err := change.ValidateEventID(eventID)
	if err != nil {
		s.RecordRejected(ctx, channel, product.ProductID, product.Version, err.Error())
		return ProcessResult{}, utils.NewAppError(http.StatusBadRequest, err.Error(), validationDetail(err))
	}

	normalized, err := change.Normalize(product)
	if err != nil {
		s.RecordRejected(ctx, channel, product.ProductID, product.Version, err.Error())
		return ProcessResult{}, utils.NewAppError(http.StatusBadRequest, err.Error(), validationDetail(err))
	}

	result, err := s.repo.ProcessChange(ctx, ProcessChangeParams{
		Product:     normalized,
		Channel:     channel,
		EventID:     cleanEventID,
		ChangeKey:   normalized.ChangeKey(),
		ContentHash: normalized.ContentHash(),
	})
	if err != nil {
		s.log.Error("process change failed",
			zap.String("channel", channel),
			zap.String("product_id", normalized.ProductID),
			zap.Int("version", normalized.Version),
			zap.Error(err),
		)
		return ProcessResult{}, utils.NewAppError(http.StatusServiceUnavailable, "database is temporarily unavailable; retry the request", nil)
	}

	s.log.Info("change processed",
		zap.String("channel", channel),
		zap.String("result", result.Result),
		zap.String("product_id", result.ProductID),
		zap.Int("version", result.Version),
		zap.String("change_key", result.ChangeKey),
	)

	return result, nil
}

// RecordRejected stores an audit event for a payload/row that failed validation.
// It is best-effort: a logging failure must not replace the real validation error.
func (s *changeService) RecordRejected(ctx context.Context, channel, productID string, version int, message string) {
	if !change.IsValidChannel(channel) {
		return
	}
	changeKey := ""
	if strings.TrimSpace(productID) != "" && version > 0 {
		changeKey = fmt.Sprintf("%s:%d", strings.TrimSpace(productID), version)
	}
	if err := s.repo.InsertIngestionEvent(ctx, EventRecordParams{
		Channel:   channel,
		Result:    change.ResultRejected,
		ProductID: productID,
		Version:   version,
		ChangeKey: changeKey,
		Message:   message,
	}); err != nil {
		s.log.Warn("could not record rejected ingestion event", zap.Error(err))
	}
}

func (s *changeService) ListProducts(ctx context.Context, search string, page, pageSize int) (ProductPage, error) {
	page, pageSize, offset := normalizePaging(page, pageSize)
	items, total, err := s.repo.ListProducts(ctx, search, pageSize, offset)
	if err != nil {
		return ProductPage{}, err
	}
	if items == nil {
		items = []ProductRecord{}
	}
	return ProductPage{
		Items:      items,
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages(total, pageSize),
	}, nil
}

func (s *changeService) ListChanges(ctx context.Context, channel string, page, pageSize int) (ChangePage, error) {
	channel = strings.ToLower(strings.TrimSpace(channel))
	if channel != "" && !change.IsValidChannel(channel) {
		return ChangePage{}, utils.NewAppError(http.StatusBadRequest, "invalid channel filter", nil)
	}

	page, pageSize, offset := normalizePaging(page, pageSize)
	items, total, err := s.repo.ListChanges(ctx, channel, pageSize, offset)
	if err != nil {
		return ChangePage{}, err
	}
	if items == nil {
		items = []ChangeRecord{}
	}
	return ChangePage{
		Items:      items,
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages(total, pageSize),
	}, nil
}

func (s *changeService) ListEvents(ctx context.Context, channel, result string, page, pageSize int) (EventPage, error) {
	channel = strings.ToLower(strings.TrimSpace(channel))
	result = strings.ToLower(strings.TrimSpace(result))
	if channel != "" && !change.IsValidChannel(channel) {
		return EventPage{}, utils.NewAppError(http.StatusBadRequest, "invalid channel filter", nil)
	}
	if result != "" && !change.IsValidResult(result) {
		return EventPage{}, utils.NewAppError(http.StatusBadRequest, "invalid result filter", nil)
	}

	page, pageSize, offset := normalizePaging(page, pageSize)
	items, total, err := s.repo.ListIngestionEvents(ctx, channel, result, pageSize, offset)
	if err != nil {
		return EventPage{}, err
	}
	if items == nil {
		items = []IngestionEventRecord{}
	}
	return EventPage{
		Items:      items,
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages(total, pageSize),
	}, nil
}

func (s *changeService) Summary(ctx context.Context) (Summary, error) {
	_, productsTotal, err := s.repo.ListProducts(ctx, "", 1, 0)
	if err != nil {
		return Summary{}, err
	}
	recentChanges, changesTotal, err := s.repo.ListChanges(ctx, "", 8, 0)
	if err != nil {
		return Summary{}, err
	}
	recentEvents, _, err := s.repo.ListIngestionEvents(ctx, "", "", 12, 0)
	if err != nil {
		return Summary{}, err
	}
	eventCounts, err := s.repo.CountIngestionEventsByResult(ctx)
	if err != nil {
		return Summary{}, err
	}
	channelCounts, err := s.repo.CountChangesByChannel(ctx)
	if err != nil {
		return Summary{}, err
	}

	if recentChanges == nil {
		recentChanges = []ChangeRecord{}
	}
	if recentEvents == nil {
		recentEvents = []IngestionEventRecord{}
	}
	if eventCounts == nil {
		eventCounts = map[string]int64{}
	}
	if channelCounts == nil {
		channelCounts = map[string]int64{}
	}

	return Summary{
		ProductsTotal:    productsTotal,
		ChangesTotal:     changesTotal,
		EventCounts:      eventCounts,
		ChangesByChannel: channelCounts,
		RecentChanges:    recentChanges,
		RecentEvents:     recentEvents,
	}, nil
}

func normalizePaging(page, pageSize int) (int, int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = defaultPageSize
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}
	return page, pageSize, (page - 1) * pageSize
}

func totalPages(total int64, pageSize int) int {
	if total <= 0 || pageSize <= 0 {
		return 0
	}
	pages := int((total + int64(pageSize) - 1) / int64(pageSize))
	if pages < 1 {
		return 1
	}
	return pages
}

func validationDetail(err error) any {
	if vErr, ok := err.(*change.ValidationError); ok {
		return vErr.Fields
	}
	return nil
}
