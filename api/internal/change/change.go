// Package change contains the common change model shared by every ingestion
// adapter (polling, webhook, Excel) and by the processing pipeline.
package change

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	ChannelPolling = "polling"
	ChannelWebhook = "webhook"
	ChannelExcel   = "excel"

	ResultAccepted  = "accepted"
	ResultDuplicate = "duplicate"
	ResultStale     = "stale"
	ResultConflict  = "conflict"
	ResultRejected  = "rejected"
)

const (
	MaxProductIDLength   = 64
	MaxSKULength         = 64
	MaxNameLength        = 255
	MaxDescriptionLength = 2000
	MaxEventIDLength     = 255
	MaxPrice             = 999999999999.99
	MaxStockQuantity     = math.MaxInt32
	MaxVersion           = math.MaxInt32
)

var (
	productIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	allowedStatuses  = map[string]struct{}{
		"active":       {},
		"inactive":     {},
		"discontinued": {},
	}
	validChannels = map[string]struct{}{
		ChannelPolling: {},
		ChannelWebhook: {},
		ChannelExcel:   {},
	}
	validResults = map[string]struct{}{
		ResultAccepted:  {},
		ResultDuplicate: {},
		ResultStale:     {},
		ResultConflict:  {},
		ResultRejected:  {},
	}
)

// Product is the normalized product change model used by every adapter.
// (ProductID, Version) is the change identity.
type Product struct {
	ProductID     string
	SKU           string
	Name          string
	Description   string
	Price         float64
	StockQuantity int
	Status        string
	Version       int
	UpdatedAt     time.Time
}

// FlexibleFloat accepts both JSON numbers and numeric strings for price.
type FlexibleFloat float64

func (f *FlexibleFloat) UnmarshalJSON(data []byte) error {
	raw := strings.TrimSpace(string(data))
	if raw == "" || raw == "null" {
		return fmt.Errorf("price must be a number")
	}
	raw = strings.Trim(raw, `"`)
	value, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return fmt.Errorf("price must be a number")
	}
	*f = FlexibleFloat(value)
	return nil
}

// ValidationError carries field-level validation messages.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string {
	keys := make([]string, 0, len(e.Fields))
	for key := range e.Fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+": "+e.Fields[key])
	}
	return strings.Join(parts, "; ")
}

func (e *ValidationError) add(field, message string) {
	if e.Fields == nil {
		e.Fields = make(map[string]string)
	}
	if _, exists := e.Fields[field]; !exists {
		e.Fields[field] = message
	}
}

// Normalize trims, canonicalizes and validates a product.
// The returned product is safe to hash, compare and persist.
func Normalize(p Product) (Product, error) {
	p.ProductID = strings.TrimSpace(p.ProductID)
	p.SKU = strings.TrimSpace(p.SKU)
	p.Name = strings.TrimSpace(p.Name)
	p.Description = strings.TrimSpace(p.Description)
	p.Status = strings.ToLower(strings.TrimSpace(p.Status))

	vErr := &ValidationError{}

	switch {
	case p.ProductID == "":
		vErr.add("product_id", "is required")
	case len(p.ProductID) > MaxProductIDLength:
		vErr.add("product_id", fmt.Sprintf("must be at most %d characters", MaxProductIDLength))
	case !productIDPattern.MatchString(p.ProductID):
		vErr.add("product_id", "may only contain letters, digits, dot, underscore and hyphen")
	}

	switch {
	case p.SKU == "":
		vErr.add("sku", "is required")
	case len(p.SKU) > MaxSKULength:
		vErr.add("sku", fmt.Sprintf("must be at most %d characters", MaxSKULength))
	}

	switch {
	case p.Name == "":
		vErr.add("name", "is required")
	case len(p.Name) > MaxNameLength:
		vErr.add("name", fmt.Sprintf("must be at most %d characters", MaxNameLength))
	}

	if len(p.Description) > MaxDescriptionLength {
		vErr.add("description", fmt.Sprintf("must be at most %d characters", MaxDescriptionLength))
	}

	if _, ok := allowedStatuses[p.Status]; !ok {
		vErr.add("status", "must be one of active, inactive, discontinued")
	}

	switch {
	case math.IsNaN(p.Price) || math.IsInf(p.Price, 0):
		vErr.add("price", "must be a finite number")
	case p.Price < 0:
		vErr.add("price", "must be greater than or equal to 0")
	case p.Price > MaxPrice:
		vErr.add("price", "is too large")
	default:
		p.Price = math.Round(p.Price*100) / 100
		if p.Price == 0 {
			p.Price = 0 // normalize -0
		}
	}

	switch {
	case p.StockQuantity < 0:
		vErr.add("stock_quantity", "must be greater than or equal to 0")
	case p.StockQuantity > MaxStockQuantity:
		vErr.add("stock_quantity", "is too large")
	}

	switch {
	case p.Version < 1:
		vErr.add("version", "must be greater than or equal to 1")
	case p.Version > MaxVersion:
		vErr.add("version", "is too large")
	}

	if p.UpdatedAt.IsZero() {
		vErr.add("updated_at", "is required")
	} else {
		p.UpdatedAt = p.UpdatedAt.UTC().Truncate(time.Second)
	}

	if len(vErr.Fields) > 0 {
		return Product{}, vErr
	}

	return p, nil
}

// ParseTime parses the timestamp formats accepted by webhook and Excel inputs.
// Values are normalized to UTC with second precision so that every channel
// produces byte-identical change content.
func ParseTime(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, fmt.Errorf("is required")
	}

	layouts := []string{
		time.RFC3339Nano,
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.UTC().Truncate(time.Second), nil
		}
	}
	return time.Time{}, fmt.Errorf("must be an ISO 8601 timestamp (for example 2026-12-18T08:00:00Z)")
}

// ChangeKey is the deterministic identity of a change across all channels.
func (p Product) ChangeKey() string {
	return p.ProductID + ":" + strconv.Itoa(p.Version)
}

// ContentHash is the canonical hash of the change payload. It is used to tell
// a harmless duplicate (same key, same content) from a conflict (same key,
// different content) and to compare versions.
func (p Product) ContentHash() string {
	payload := struct {
		ProductID     string `json:"product_id"`
		SKU           string `json:"sku"`
		Name          string `json:"name"`
		Description   string `json:"description"`
		Price         string `json:"price"`
		StockQuantity int    `json:"stock_quantity"`
		Status        string `json:"status"`
		Version       int    `json:"version"`
		UpdatedAt     string `json:"updated_at"`
	}{
		ProductID:     p.ProductID,
		SKU:           p.SKU,
		Name:          p.Name,
		Description:   p.Description,
		Price:         FormatPrice(p.Price),
		StockQuantity: p.StockQuantity,
		Status:        p.Status,
		Version:       p.Version,
		UpdatedAt:     p.UpdatedAt.UTC().Truncate(time.Second).Format(time.RFC3339),
	}

	encoded, _ := json.Marshal(payload)
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:])
}

// FormatPrice renders a price with exactly two decimal places (DB numeric(14,2)).
func FormatPrice(price float64) string {
	return strconv.FormatFloat(math.Round(price*100)/100, 'f', 2, 64)
}

func IsValidChannel(channel string) bool {
	_, ok := validChannels[channel]
	return ok
}

func IsValidResult(result string) bool {
	_, ok := validResults[result]
	return ok
}

// ValidateEventID normalizes an optional source event identifier.
func ValidateEventID(eventID string) (string, error) {
	eventID = strings.TrimSpace(eventID)
	if len(eventID) > MaxEventIDLength {
		return "", &ValidationError{Fields: map[string]string{
			"event_id": fmt.Sprintf("must be at most %d characters", MaxEventIDLength),
		}}
	}
	return eventID, nil
}

// DecodeProductJSON decodes a JSON product using the flexible input rules and
// returns the normalized product. Used by tests and the polling client.
func DecodeProductJSON(data []byte) (Product, error) {
	var raw struct {
		ProductID     string        `json:"product_id"`
		SKU           string        `json:"sku"`
		Name          string        `json:"name"`
		Description   string        `json:"description"`
		Price         FlexibleFloat `json:"price"`
		StockQuantity int           `json:"stock_quantity"`
		Status        string        `json:"status"`
		Version       int           `json:"version"`
		UpdatedAt     string        `json:"updated_at"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&raw); err != nil {
		return Product{}, err
	}

	updatedAt, err := ParseTime(raw.UpdatedAt)
	if err != nil {
		return Product{}, &ValidationError{Fields: map[string]string{"updated_at": err.Error()}}
	}

	return Normalize(Product{
		ProductID:     raw.ProductID,
		SKU:           raw.SKU,
		Name:          raw.Name,
		Description:   raw.Description,
		Price:         float64(raw.Price),
		StockQuantity: raw.StockQuantity,
		Status:        raw.Status,
		Version:       raw.Version,
		UpdatedAt:     updatedAt,
	})
}
