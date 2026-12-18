package vo

import "CDMS/internal/change"

type ProductPayload struct {
	ProductID     string                `json:"product_id"`
	SKU           string                `json:"sku"`
	Name          string                `json:"name"`
	Description   string                `json:"description"`
	Price         *change.FlexibleFloat `json:"price"`
	StockQuantity *int                  `json:"stock_quantity"`
	Status        string                `json:"status"`
	Version       int                   `json:"version"`
	UpdatedAt     string                `json:"updated_at"`
}

type WebhookRequest struct {
	EventID string          `json:"event_id"`
	Product *ProductPayload `json:"product" binding:"required"`
}

type PollingConfigRequest struct {
	Enabled         *bool `json:"enabled"`
	IntervalSeconds *int  `json:"interval_seconds"`
}

type PaginationResponse struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

type ListResponse struct {
	Items      any                `json:"items"`
	Pagination PaginationResponse `json:"pagination"`
}

type ProductResponse struct {
	ProductID     string `json:"product_id"`
	SKU           string `json:"sku"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	Price         string `json:"price"`
	StockQuantity int    `json:"stock_quantity"`
	Status        string `json:"status"`
	Version       int    `json:"version"`
	UpdatedAt     string `json:"updated_at"`
	IngestedAt    string `json:"ingested_at"`
	LastChannel   string `json:"last_channel"`
}

type ChangeResponse struct {
	ID              string `json:"id"`
	ChangeKey       string `json:"change_key"`
	ProductID       string `json:"product_id"`
	ProductName     string `json:"product_name"`
	SKU             string `json:"sku"`
	Version         int    `json:"version"`
	ContentHash     string `json:"content_hash"`
	Channel         string `json:"channel"`
	EventID         string `json:"event_id"`
	SourceUpdatedAt string `json:"source_updated_at"`
	ReceivedAt      string `json:"received_at"`
}

type IngestionEventResponse struct {
	ID        int64  `json:"id"`
	Channel   string `json:"channel"`
	Result    string `json:"result"`
	ProductID string `json:"product_id"`
	Version   int    `json:"version"`
	ChangeKey string `json:"change_key"`
	Message   string `json:"message"`
	CreatedAt string `json:"created_at"`
}

type SummaryResponse struct {
	ProductsTotal    int64                    `json:"products_total"`
	ChangesTotal     int64                    `json:"changes_total"`
	AcceptedTotal    int64                    `json:"accepted_total"`
	DuplicateBlocked int64                    `json:"duplicate_blocked"`
	EventCounts      map[string]int64         `json:"event_counts"`
	ChangesByChannel map[string]int64         `json:"changes_by_channel"`
	RecentChanges    []ChangeResponse         `json:"recent_changes"`
	RecentEvents     []IngestionEventResponse `json:"recent_events"`
}

type ProcessResultResponse struct {
	Result    string `json:"result"`
	Channel   string `json:"channel"`
	ProductID string `json:"product_id"`
	Version   int    `json:"version"`
	ChangeKey string `json:"change_key"`
	Message   string `json:"message"`
}

type PollingRunResponse struct {
	ID           string  `json:"id"`
	Trigger      string  `json:"trigger"`
	Status       string  `json:"status"`
	StartedAt    string  `json:"started_at"`
	FinishedAt   string  `json:"finished_at"`
	Pages        int     `json:"pages"`
	Fetched      int     `json:"fetched"`
	Accepted     int     `json:"accepted"`
	Duplicate    int     `json:"duplicate"`
	Stale        int     `json:"stale"`
	Conflict     int     `json:"conflict"`
	Failed       int     `json:"failed"`
	ErrorMessage string  `json:"error_message"`
	Watermark    *string `json:"watermark"`
}

type PollingStateResponse struct {
	Watermark     *string `json:"watermark"`
	LastSuccessAt *string `json:"last_success_at"`
	UpdatedAt     string  `json:"updated_at"`
}

type PollingStatusResponse struct {
	Enabled         bool                 `json:"enabled"`
	IntervalSeconds int                  `json:"interval_seconds"`
	Running         bool                 `json:"running"`
	State           PollingStateResponse `json:"state"`
	LastRun         *PollingRunResponse  `json:"last_run"`
	RecentRuns      []PollingRunResponse `json:"recent_runs"`
}

type ExcelRowResponse struct {
	Row       int    `json:"row"`
	ProductID string `json:"product_id"`
	Version   int    `json:"version"`
	Result    string `json:"result"`
	Message   string `json:"message"`
}

type ExcelImportResponse struct {
	TotalRows int                `json:"total_rows"`
	Accepted  int                `json:"accepted"`
	Duplicate int                `json:"duplicate"`
	Stale     int                `json:"stale"`
	Conflict  int                `json:"conflict"`
	Rejected  int                `json:"rejected"`
	Failed    int                `json:"failed"`
	Rows      []ExcelRowResponse `json:"rows"`
}
