package services_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"CDMS/internal/services"
	"CDMS/internal/utils"

	"github.com/jackc/pgx/v5"
)

type fakeOrderRepository struct {
	createErr error
	getErr    error

	replayed bool

	gotCreateParams services.CreateOrderParams
	gotID           string
}

func (f *fakeOrderRepository) CreateOrder(_ context.Context, params services.CreateOrderParams) (services.CreateOrderResult, error) {
	f.gotCreateParams = params
	if f.createErr != nil {
		return services.CreateOrderResult{}, f.createErr
	}
	return services.CreateOrderResult{
		Order: services.Order{
			ID:          "01a27db5-7109-7123-80ca-fe466234cddf",
			UserID:      params.UserID,
			TotalAmount: params.TotalAmount,
			Status:      "pending",
			CreatedAt:   time.Date(2026, 12, 16, 7, 0, 0, 0, time.UTC),
		},
		Replayed: f.replayed,
	}, nil
}

func (f *fakeOrderRepository) GetOrder(_ context.Context, id string) (services.Order, error) {
	f.gotID = id
	if f.getErr != nil {
		return services.Order{}, f.getErr
	}
	return services.Order{
		ID:          id,
		UserID:      "11111111-1111-1111-1111-111111111111",
		TotalAmount: "123.45",
		Status:      "pending",
		CreatedAt:   time.Date(2026, 12, 16, 7, 0, 0, 0, time.UTC),
	}, nil
}

func TestOrderService_CreateOrder(t *testing.T) {
	repo := &fakeOrderRepository{}
	svc := services.NewOrderService(repo)

	result, err := svc.CreateOrder(context.Background(), services.CreateOrderParams{
		UserID:      "11111111-1111-1111-1111-111111111111",
		TotalAmount: "123.45",
	})
	if err != nil {
		t.Fatalf("CreateOrder: unexpected error: %v", err)
	}
	order := result.Order

	if order.UserID != "11111111-1111-1111-1111-111111111111" {
		t.Errorf("CreateOrder: got user_id %s, want 11111111-1111-1111-1111-111111111111", order.UserID)
	}
	if order.TotalAmount != "123.45" {
		t.Errorf("CreateOrder: got total_amount %s, want 123.45", order.TotalAmount)
	}
	if order.ID == "" {
		t.Error("CreateOrder: id must not be empty")
	}
	if order.Status != "pending" {
		t.Errorf("CreateOrder: got status %s, want pending", order.Status)
	}
	if order.CreatedAt.IsZero() {
		t.Error("CreateOrder: created_at must not be zero")
	}
	if repo.gotCreateParams.UserID != "11111111-1111-1111-1111-111111111111" {
		t.Errorf("CreateOrder: repository params = %+v", repo.gotCreateParams)
	}
	if repo.gotCreateParams.RequestHash != "" {
		t.Errorf("CreateOrder without key: request_hash = %q, want empty", repo.gotCreateParams.RequestHash)
	}
}

func TestOrderService_CreateOrderIdempotencyParams(t *testing.T) {
	repo := &fakeOrderRepository{}
	svc := services.NewOrderService(repo)

	params := services.CreateOrderParams{
		UserID:         " 11111111-1111-1111-1111-111111111111 ",
		TotalAmount:    " 123.45 ",
		IdempotencyKey: " key-1 ",
	}
	if _, err := svc.CreateOrder(context.Background(), params); err != nil {
		t.Fatalf("CreateOrder: unexpected error: %v", err)
	}

	if repo.gotCreateParams.IdempotencyKey != "key-1" {
		t.Errorf("idempotency key = %q, want key-1", repo.gotCreateParams.IdempotencyKey)
	}
	if repo.gotCreateParams.UserID != "11111111-1111-1111-1111-111111111111" {
		t.Errorf("user_id = %q", repo.gotCreateParams.UserID)
	}
	if repo.gotCreateParams.TotalAmount != "123.45" {
		t.Errorf("total_amount = %q", repo.gotCreateParams.TotalAmount)
	}
	firstHash := repo.gotCreateParams.RequestHash
	if len(firstHash) != 64 {
		t.Fatalf("request_hash = %q, want 64 hex chars", firstHash)
	}

	// Same payload from a different request must produce the same hash.
	if _, err := svc.CreateOrder(context.Background(), params); err != nil {
		t.Fatalf("CreateOrder: unexpected error: %v", err)
	}
	if repo.gotCreateParams.RequestHash != firstHash {
		t.Errorf("request_hash changed for identical payload: %q != %q", repo.gotCreateParams.RequestHash, firstHash)
	}

	// A different payload must produce a different hash.
	params.TotalAmount = "123.46"
	if _, err := svc.CreateOrder(context.Background(), params); err != nil {
		t.Fatalf("CreateOrder: unexpected error: %v", err)
	}
	if repo.gotCreateParams.RequestHash == firstHash {
		t.Errorf("request_hash did not change for different payload")
	}
}

func TestOrderService_CreateOrderReplayed(t *testing.T) {
	repo := &fakeOrderRepository{replayed: true}
	svc := services.NewOrderService(repo)

	result, err := svc.CreateOrder(context.Background(), services.CreateOrderParams{
		UserID:         "11111111-1111-1111-1111-111111111111",
		TotalAmount:    "123.45",
		IdempotencyKey: "key-1",
	})
	if err != nil {
		t.Fatalf("CreateOrder: unexpected error: %v", err)
	}
	if !result.Replayed {
		t.Error("CreateOrder: expected Replayed=true")
	}
}

func TestOrderService_CreateOrderValidation(t *testing.T) {
	tests := []struct {
		name       string
		params     services.CreateOrderParams
		wantStatus int
	}{
		{
			name:       "missing required fields",
			params:     services.CreateOrderParams{},
			wantStatus: 400,
		},
		{
			name: "whitespace only fields",
			params: services.CreateOrderParams{
				UserID:      "   ",
				TotalAmount: "   ",
			},
			wantStatus: 400,
		},
		{
			name: "idempotency key too long",
			params: services.CreateOrderParams{
				UserID:         "11111111-1111-1111-1111-111111111111",
				TotalAmount:    "123.45",
				IdempotencyKey: strings.Repeat("a", 256),
			},
			wantStatus: 400,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeOrderRepository{}
			svc := services.NewOrderService(repo)

			_, err := svc.CreateOrder(context.Background(), tc.params)
			if err == nil {
				t.Fatal("CreateOrder: expected validation error")
			}

			var appErr *utils.AppErr
			if !errors.As(err, &appErr) || appErr.StatusCode != tc.wantStatus {
				t.Fatalf("CreateOrder: got %v, want %d AppErr", err, tc.wantStatus)
			}
			if repo.gotCreateParams.UserID != "" {
				t.Errorf("CreateOrder: repository should not be called on validation error")
			}
		})
	}
}

func TestOrderService_ErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		repoErr    error
		wantStatus int
	}{
		{name: "not found", repoErr: pgx.ErrNoRows, wantStatus: 404},
		{name: "idempotency conflict", repoErr: services.ErrIdempotencyConflict, wantStatus: 409},
		{name: "idempotency in progress", repoErr: services.ErrIdempotencyInProgress, wantStatus: 409},
		{name: "unknown error stays internal", repoErr: errors.New("db password=secret"), wantStatus: 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := services.NewOrderService(&fakeOrderRepository{getErr: tc.repoErr})

			_, err := svc.GetOrder(context.Background(), "01a27db5-7109-7123-80ca-fe466234cddf")
			if err == nil {
				t.Fatal("GetOrder: expected error")
			}

			var appErr *utils.AppErr
			if tc.wantStatus == 0 {
				if errors.As(err, &appErr) {
					t.Fatalf("GetOrder: got AppErr %v, want raw internal error", err)
				}
				return
			}

			if !errors.As(err, &appErr) || appErr.StatusCode != tc.wantStatus {
				t.Fatalf("GetOrder: got %v, want %d AppErr", err, tc.wantStatus)
			}
		})
	}
}

func TestOrderService_CreateOrderErrorMapping(t *testing.T) {
	svc := services.NewOrderService(&fakeOrderRepository{createErr: services.ErrIdempotencyConflict})

	_, err := svc.CreateOrder(context.Background(), services.CreateOrderParams{
		UserID:         "11111111-1111-1111-1111-111111111111",
		TotalAmount:    "123.45",
		IdempotencyKey: "key-1",
	})
	if err == nil {
		t.Fatal("CreateOrder: expected error")
	}

	var appErr *utils.AppErr
	if !errors.As(err, &appErr) || appErr.StatusCode != 409 {
		t.Fatalf("CreateOrder: got %v, want 409 AppErr", err)
	}
}
