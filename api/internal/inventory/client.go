// Package inventory is the HTTP client used by the polling adapter to read
// product data from the (emulated) Vietful Inventory Service.
package inventory

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"CDMS/internal/change"
)

type Pagination struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type ProductDTO struct {
	ProductID     string               `json:"product_id"`
	SKU           string               `json:"sku"`
	Name          string               `json:"name"`
	Description   string               `json:"description"`
	Price         change.FlexibleFloat `json:"price"`
	StockQuantity int                  `json:"stock_quantity"`
	Status        string               `json:"status"`
	Version       int                  `json:"version"`
	UpdatedAt     string               `json:"updated_at"`
}

func (dto ProductDTO) ToProduct() (change.Product, error) {
	updatedAt, err := change.ParseTime(dto.UpdatedAt)
	if err != nil {
		return change.Product{}, fmt.Errorf("updated_at: %w", err)
	}
	return change.Normalize(change.Product{
		ProductID:     dto.ProductID,
		SKU:           dto.SKU,
		Name:          dto.Name,
		Description:   dto.Description,
		Price:         float64(dto.Price),
		StockQuantity: dto.StockQuantity,
		Status:        dto.Status,
		Version:       dto.Version,
		UpdatedAt:     updatedAt,
	})
}

type ProductPage struct {
	Items      []ProductDTO `json:"items"`
	Pagination Pagination   `json:"pagination"`
}

type Client interface {
	ListProducts(ctx context.Context, since *time.Time, page, pageSize int) (ProductPage, error)
}

type httpClient struct {
	baseURL    string
	http       *http.Client
	maxRetries int
	retryDelay time.Duration
}

// NewClient creates an inventory client. maxRetries is the number of retries
// after the first attempt (0 means a single attempt).
func NewClient(baseURL string, timeout time.Duration, maxRetries int, retryDelay time.Duration) Client {
	if maxRetries < 0 {
		maxRetries = 0
	}
	if retryDelay <= 0 {
		retryDelay = 200 * time.Millisecond
	}
	return &httpClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		http: &http.Client{
			Timeout: timeout,
		},
		maxRetries: maxRetries,
		retryDelay: retryDelay,
	}
}

func (c *httpClient) ListProducts(ctx context.Context, since *time.Time, page, pageSize int) (ProductPage, error) {
	query := url.Values{}
	query.Set("page", strconv.Itoa(page))
	query.Set("page_size", strconv.Itoa(pageSize))
	if since != nil && !since.IsZero() {
		query.Set("updated_since", since.UTC().Format(time.RFC3339Nano))
	}
	endpoint := c.baseURL + "/api/v1/products?" + query.Encode()

	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			delay := c.retryDelay * time.Duration(1<<(attempt-1))
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ProductPage{}, ctx.Err()
			case <-timer.C:
			}
		}

		pageData, retryable, err := c.fetchOnce(ctx, endpoint)
		if err == nil {
			return pageData, nil
		}
		lastErr = err
		if !retryable || ctx.Err() != nil {
			break
		}
	}

	return ProductPage{}, fmt.Errorf("inventory request failed after %d attempt(s): %w", c.maxRetries+1, lastErr)
}

func (c *httpClient) fetchOnce(ctx context.Context, endpoint string) (ProductPage, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return ProductPage{}, false, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		// Network errors and timeouts are transient.
		return ProductPage{}, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return ProductPage{}, true, fmt.Errorf("read inventory response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		retryable := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500
		return ProductPage{}, retryable, fmt.Errorf("inventory API returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var pageData ProductPage
	if err := json.Unmarshal(body, &pageData); err != nil {
		return ProductPage{}, false, fmt.Errorf("decode inventory response: %w", err)
	}
	return pageData, false, nil
}
