// Package emulator implements a small in-memory Vietful Inventory Service
// stand-in. It only exposes the limited product features needed by the CDMS
// prototype and is completely separate from the change database.
package emulator

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"CDMS/internal/change"

	"github.com/brianvoe/gofakeit/v7"
)

var (
	ErrNotFound       = errors.New("product not found")
	ErrProductIDInUse = errors.New("product_id already exists")
)

const (
	FaultNone  = "none"
	FaultError = "error"
	FaultSlow  = "slow"
)

type CreateRequest struct {
	ProductID     string                `json:"product_id"`
	SKU           string                `json:"sku"`
	Name          string                `json:"name"`
	Description   *string               `json:"description"`
	Price         *change.FlexibleFloat `json:"price"`
	StockQuantity *int                  `json:"stock_quantity"`
	Status        string                `json:"status"`
}

type UpdateRequest struct {
	SKU           *string               `json:"sku"`
	Name          *string               `json:"name"`
	Description   *string               `json:"description"`
	Price         *change.FlexibleFloat `json:"price"`
	StockQuantity *int                  `json:"stock_quantity"`
	Status        *string               `json:"status"`
}

type Store struct {
	mu       sync.Mutex
	faker    *gofakeit.Faker
	products map[string]change.Product
	fault    atomic.Value
	now      func() time.Time
}

func NewStore(seedCount int) *Store {
	if seedCount < 0 {
		seedCount = 0
	}
	s := &Store{
		faker:    gofakeit.New(20261218),
		products: make(map[string]change.Product),
		now:      func() time.Time { return time.Now().UTC().Truncate(time.Second) },
	}
	s.fault.Store(FaultNone)

	now := s.now()
	for i := 1; i <= seedCount; i++ {
		id := fmt.Sprintf("PRD-%04d", i)
		product := s.fakeProductLocked(id, i, now.Add(-time.Duration(seedCount-i)*time.Minute))
		s.products[id] = product
	}
	return s
}

func (s *Store) fakeProductLocked(id string, sequence int, updatedAt time.Time) change.Product {
	description := s.faker.ProductDescription()
	if len(description) > 180 {
		description = strings.TrimSpace(description[:180])
	}
	status := "active"
	if s.faker.IntRange(0, 5) == 0 {
		status = "inactive"
	}
	price := math.Round(s.faker.Price(5, 450)*100) / 100
	product, err := change.Normalize(change.Product{
		ProductID:     id,
		SKU:           fmt.Sprintf("SKU-%04d", sequence),
		Name:          s.faker.ProductName(),
		Description:   description,
		Price:         price,
		StockQuantity: s.faker.IntRange(0, 500),
		Status:        status,
		Version:       1,
		UpdatedAt:     updatedAt,
	})
	if err != nil {
		// Generated data should always be valid; fall back to a minimal product.
		return change.Product{
			ProductID: id, SKU: fmt.Sprintf("SKU-%04d", sequence), Name: "Sample product",
			Price: 9.99, StockQuantity: 10, Status: "active", Version: 1, UpdatedAt: updatedAt,
		}
	}
	return product
}

func (s *Store) nextSequenceLocked() int {
	max := 0
	for id := range s.products {
		if strings.HasPrefix(id, "PRD-") {
			if n, err := strconv.Atoi(strings.TrimPrefix(id, "PRD-")); err == nil && n > max {
				max = n
			}
		}
	}
	return max + 1
}

// Create inserts a product at version 1. Empty optional fields are filled with
// Faker data so the UI can generate demo products with a single request.
func (s *Store) Create(req CreateRequest) (change.Product, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sequence := s.nextSequenceLocked()
	productID := strings.TrimSpace(req.ProductID)
	if productID == "" {
		productID = fmt.Sprintf("PRD-%04d", sequence)
	} else if _, exists := s.products[productID]; exists {
		return change.Product{}, ErrProductIDInUse
	}

	sku := strings.TrimSpace(req.SKU)
	if sku == "" {
		sku = fmt.Sprintf("SKU-%04d", sequence)
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = s.faker.ProductName()
	}
	description := ""
	if req.Description != nil {
		description = strings.TrimSpace(*req.Description)
	} else {
		description = s.faker.ProductDescription()
		if len(description) > 180 {
			description = strings.TrimSpace(description[:180])
		}
	}
	price := math.Round(s.faker.Price(5, 450)*100) / 100
	if req.Price != nil {
		price = float64(*req.Price)
	}
	stock := s.faker.IntRange(0, 500)
	if req.StockQuantity != nil {
		stock = *req.StockQuantity
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "active"
	}

	product, err := change.Normalize(change.Product{
		ProductID:     productID,
		SKU:           sku,
		Name:          name,
		Description:   description,
		Price:         price,
		StockQuantity: stock,
		Status:        status,
		Version:       1,
		UpdatedAt:     s.now(),
	})
	if err != nil {
		return change.Product{}, err
	}
	s.products[product.ProductID] = product
	return product, nil
}

// Update applies a partial update and always bumps version + updated_at.
func (s *Store) Update(id string, req UpdateRequest) (change.Product, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.updateLocked(id, req)
}

func (s *Store) updateLocked(id string, req UpdateRequest) (change.Product, error) {
	current, exists := s.products[id]
	if !exists {
		return change.Product{}, ErrNotFound
	}

	next := current
	if req.SKU != nil {
		next.SKU = *req.SKU
	}
	if req.Name != nil {
		next.Name = *req.Name
	}
	if req.Description != nil {
		next.Description = *req.Description
	}
	if req.Price != nil {
		next.Price = float64(*req.Price)
	}
	if req.StockQuantity != nil {
		next.StockQuantity = *req.StockQuantity
	}
	if req.Status != nil {
		next.Status = *req.Status
	}
	next.Version++
	next.UpdatedAt = s.now()
	if !next.UpdatedAt.After(current.UpdatedAt) {
		next.UpdatedAt = current.UpdatedAt.Add(time.Second)
	}

	normalized, err := change.Normalize(next)
	if err != nil {
		return change.Product{}, err
	}
	s.products[id] = normalized
	return normalized, nil
}

// RandomUpdate simulates a business update (stock/price change) in inventory.
func (s *Store) RandomUpdate(id string) (change.Product, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.products[id]; !exists {
		return change.Product{}, ErrNotFound
	}
	newStock := s.faker.IntRange(0, 500)
	newPrice := math.Round(s.faker.Price(5, 450)*100) / 100
	return s.updateLocked(id, UpdateRequest{
		StockQuantity: &newStock,
		Price:         (*change.FlexibleFloat)(&newPrice),
	})
}

func (s *Store) Get(id string) (change.Product, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	product, ok := s.products[id]
	return product, ok
}

func (s *Store) List(since *time.Time, page, pageSize int) ([]change.Product, int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 50
	}
	if pageSize > 200 {
		pageSize = 200
	}

	filtered := make([]change.Product, 0, len(s.products))
	for _, product := range s.products {
		// Inclusive cursor: the last timestamp is fetched again next time and
		// deduplicated by CDMS, so updates with the same second are never lost.
		if since == nil || !product.UpdatedAt.Before(*since) {
			filtered = append(filtered, product)
		}
	}
	sort.Slice(filtered, func(i, j int) bool {
		if filtered[i].UpdatedAt.Equal(filtered[j].UpdatedAt) {
			return filtered[i].ProductID < filtered[j].ProductID
		}
		return filtered[i].UpdatedAt.Before(filtered[j].UpdatedAt)
	})

	total := len(filtered)
	totalPages := 0
	if total > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	start := (page - 1) * pageSize
	if start >= total {
		return []change.Product{}, total, totalPages
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	items := make([]change.Product, end-start)
	copy(items, filtered[start:end])
	return items, total, totalPages
}

func (s *Store) All() []change.Product {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := make([]change.Product, 0, len(s.products))
	for _, product := range s.products {
		items = append(items, product)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ProductID < items[j].ProductID })
	return items
}

func (s *Store) FaultMode() string {
	mode, _ := s.fault.Load().(string)
	if mode == "" {
		return FaultNone
	}
	return mode
}

func (s *Store) SetFaultMode(mode string) error {
	switch mode {
	case FaultNone, FaultError, FaultSlow:
		s.fault.Store(mode)
		return nil
	default:
		return fmt.Errorf("fault mode must be one of none, error, slow")
	}
}
