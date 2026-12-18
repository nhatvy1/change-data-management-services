package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"CDMS/internal/change"
	"CDMS/internal/services"
	"CDMS/internal/utils"
	"CDMS/internal/vo"

	"github.com/gin-gonic/gin"
)

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func formatTimePtr(t *time.Time) *string {
	if t == nil || t.IsZero() {
		return nil
	}
	value := t.UTC().Format(time.RFC3339)
	return &value
}

func toProductResponse(record services.ProductRecord) vo.ProductResponse {
	return vo.ProductResponse{
		ProductID:     record.Product.ProductID,
		SKU:           record.Product.SKU,
		Name:          record.Product.Name,
		Description:   record.Product.Description,
		Price:         change.FormatPrice(record.Product.Price),
		StockQuantity: record.Product.StockQuantity,
		Status:        record.Product.Status,
		Version:       record.Product.Version,
		UpdatedAt:     formatTime(record.Product.UpdatedAt),
		IngestedAt:    formatTime(record.IngestedAt),
		LastChannel:   record.LastChannel,
	}
}

func toChangeResponse(record services.ChangeRecord) vo.ChangeResponse {
	return vo.ChangeResponse{
		ID:              record.ID,
		ChangeKey:       record.ChangeKey,
		ProductID:       record.ProductID,
		ProductName:     record.ProductName,
		SKU:             record.SKU,
		Version:         record.Version,
		ContentHash:     record.ContentHash,
		Channel:         record.Channel,
		EventID:         record.EventID,
		SourceUpdatedAt: formatTime(record.SourceUpdatedAt),
		ReceivedAt:      formatTime(record.ReceivedAt),
	}
}

func toEventResponse(record services.IngestionEventRecord) vo.IngestionEventResponse {
	return vo.IngestionEventResponse{
		ID:        record.ID,
		Channel:   record.Channel,
		Result:    record.Result,
		ProductID: record.ProductID,
		Version:   record.Version,
		ChangeKey: record.ChangeKey,
		Message:   record.Message,
		CreatedAt: formatTime(record.CreatedAt),
	}
}

func toPollingRunResponse(record services.PollingRunRecord) vo.PollingRunResponse {
	return vo.PollingRunResponse{
		ID:           record.ID,
		Trigger:      record.Trigger,
		Status:       record.Status,
		StartedAt:    formatTime(record.StartedAt),
		FinishedAt:   formatTime(record.FinishedAt),
		Pages:        record.Pages,
		Fetched:      record.Fetched,
		Accepted:     record.Accepted,
		Duplicate:    record.Duplicate,
		Stale:        record.Stale,
		Conflict:     record.Conflict,
		Failed:       record.Failed,
		ErrorMessage: record.ErrorMessage,
		Watermark:    formatTimePtr(record.Watermark),
	}
}

func toPollingStatusResponse(status services.PollingStatus) vo.PollingStatusResponse {
	response := vo.PollingStatusResponse{
		Enabled:         status.Enabled,
		IntervalSeconds: status.IntervalSeconds,
		Running:         status.Running,
		State: vo.PollingStateResponse{
			Watermark:     formatTimePtr(status.State.Watermark),
			LastSuccessAt: formatTimePtr(status.State.LastSuccessAt),
			UpdatedAt:     formatTime(status.State.UpdatedAt),
		},
		RecentRuns: make([]vo.PollingRunResponse, 0, len(status.RecentRuns)),
	}
	if status.LastRun != nil {
		last := toPollingRunResponse(*status.LastRun)
		response.LastRun = &last
	}
	for _, run := range status.RecentRuns {
		response.RecentRuns = append(response.RecentRuns, toPollingRunResponse(run))
	}
	return response
}

func queryInt(c *gin.Context, key string, fallback int) (int, bool) {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return fallback, true
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, key+" must be an integer", nil)
		return 0, false
	}
	return value, true
}
