package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"CDMS/internal/utils"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const maxIdempotencyKeyLength = 255

var (
	// ErrIdempotencyConflict means the same Idempotency-Key was reused with a
	// different user_id/total_amount payload.
	ErrIdempotencyConflict = errors.New("idempotency key reused with different request payload")
	// ErrIdempotencyInProgress means another request with the same key has not
	// finished yet. With the transactional implementation this should only be
	// observed for legacy/stale rows stuck in "processing".
	ErrIdempotencyInProgress = errors.New("idempotent request is still in progress")
)

type Order struct {
	ID          string
	UserID      string
	TotalAmount string
	Status      string
	CreatedAt   time.Time
}

type CreateOrderParams struct {
	UserID         string
	TotalAmount    string
	IdempotencyKey string
	// RequestHash is computed by the service from the canonical request payload
	// so the repository can detect key reuse with a different body.
	RequestHash string
}

type CreateOrderResult struct {
	Order    Order
	Replayed bool
}

// OrderRepository abstracts persistence so services can be unit tested
// without a PostgreSQL instance.
type OrderRepository interface {
	CreateOrder(ctx context.Context, params CreateOrderParams) (CreateOrderResult, error)
	GetOrder(ctx context.Context, id string) (Order, error)
}

type OrderService interface {
	CreateOrder(ctx context.Context, params CreateOrderParams) (CreateOrderResult, error)
	GetOrder(ctx context.Context, id string) (Order, error)
}

type orderService struct {
	repo OrderRepository
}

func NewOrderService(repo OrderRepository) OrderService {
	if repo == nil {
		panic("services: OrderRepository is nil")
	}

	return &orderService{repo: repo}
}

func (s *orderService) CreateOrder(ctx context.Context, params CreateOrderParams) (CreateOrderResult, error) {
	params.UserID = strings.TrimSpace(params.UserID)
	params.TotalAmount = strings.TrimSpace(params.TotalAmount)
	params.IdempotencyKey = strings.TrimSpace(params.IdempotencyKey)

	if params.UserID == "" || params.TotalAmount == "" {
		return CreateOrderResult{}, utils.NewAppError(http.StatusBadRequest, "user_id and total_amount are required")
	}
	if len(params.IdempotencyKey) > maxIdempotencyKeyLength {
		return CreateOrderResult{}, utils.NewAppError(
			http.StatusBadRequest,
			fmt.Sprintf("Idempotency-Key must be at most %d characters", maxIdempotencyKeyLength),
		)
	}

	if params.IdempotencyKey != "" {
		params.RequestHash = hashCreateOrderRequest(params)
	} else {
		params.RequestHash = ""
	}

	result, err := s.repo.CreateOrder(ctx, params)
	if err != nil {
		return CreateOrderResult{}, mapOrderError(err)
	}

	return result, nil
}

func (s *orderService) GetOrder(ctx context.Context, id string) (Order, error) {
	if id == "" {
		return Order{}, utils.NewAppError(http.StatusBadRequest, "order id is required")
	}

	order, err := s.repo.GetOrder(ctx, id)
	if err != nil {
		return Order{}, mapOrderError(err)
	}

	return order, nil
}

// hashCreateOrderRequest returns a stable SHA-256 hex digest of the fields
// that define a "create order" request. A reused Idempotency-Key with a
// different digest is rejected instead of silently returning the first order.
func hashCreateOrderRequest(params CreateOrderParams) string {
	sum := sha256.Sum256([]byte("create_order\n" + params.UserID + "\n" + params.TotalAmount))
	return hex.EncodeToString(sum[:])
}

// mapOrderError converts persistence errors into safe application errors.
func mapOrderError(err error) error {
	if errors.Is(err, ErrIdempotencyConflict) {
		return utils.NewAppError(http.StatusConflict, "idempotency key was already used with a different request")
	}
	if errors.Is(err, ErrIdempotencyInProgress) {
		return utils.NewAppError(http.StatusConflict, "a request with this idempotency key is still in progress")
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return utils.NewAppError(http.StatusNotFound, "order not found")
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23503": // foreign_key_violation
			return utils.NewAppError(http.StatusBadRequest, "user not found")
		case "23505": // unique_violation
			return utils.NewAppError(http.StatusConflict, "duplicate order request")
		case "22P02": // invalid_text_representation (invalid UUID)
			return utils.NewAppError(http.StatusBadRequest, "invalid order id")
		case "22003": // numeric_value_out_of_range
			return utils.NewAppError(http.StatusBadRequest, "total_amount is out of range")
		}
	}

	return err
}
