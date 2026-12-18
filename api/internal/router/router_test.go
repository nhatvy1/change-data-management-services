package router

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"CDMS/internal/handlers"
	"CDMS/internal/services"
	"CDMS/internal/validations"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
	if err := validations.InitValidator(); err != nil {
		panic(err)
	}
}

type fakeOrderService struct{}

func (fakeOrderService) CreateOrder(_ context.Context, params services.CreateOrderParams) (services.CreateOrderResult, error) {
	return services.CreateOrderResult{
		Order: services.Order{
			ID:          "01a27db5-7109-7123-80ca-fe466234cddf",
			UserID:      params.UserID,
			TotalAmount: params.TotalAmount,
			Status:      "pending",
			CreatedAt:   time.Date(2026, 12, 16, 7, 0, 0, 0, time.UTC),
		},
	}, nil
}

func (fakeOrderService) GetOrder(_ context.Context, id string) (services.Order, error) {
	return services.Order{
		ID:          id,
		UserID:      "11111111-1111-1111-1111-111111111111",
		TotalAmount: "123.45",
		Status:      "pending",
		CreatedAt:   time.Date(2026, 12, 16, 7, 0, 0, 0, time.UTC),
	}, nil
}

func newTestRouter() *gin.Engine {
	return NewRouter(Dependencies{
		HealthHandler: handlers.NewHealthHandler(services.NewHealthService("development")),
		OrderHandler:  handlers.NewOrderHandler(fakeOrderService{}),
	})
}

func TestNewRouter_HealthRoute(t *testing.T) {
	w := httptest.NewRecorder()
	newTestRouter().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("GET /health: got status %d, want %d (body: %s)", w.Code, http.StatusOK, w.Body.String())
	}
	for _, want := range []string{`"status":"ok"`, `"env":"dev"`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("GET /health: body %q missing %s", w.Body.String(), want)
		}
	}
}

func TestNewRouter_OrderRoutes(t *testing.T) {
	r := newTestRouter()

	t.Run("create", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/orders",
			strings.NewReader(`{"user_id":"11111111-1111-1111-1111-111111111111","total_amount":"123.45"}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Fatalf("POST /api/v1/orders: got status %d, want %d (body: %s)", w.Code, http.StatusCreated, w.Body.String())
		}
		if !strings.Contains(w.Body.String(), `"status":"pending"`) {
			t.Errorf("POST /api/v1/orders: body %q missing pending status", w.Body.String())
		}
	})

	t.Run("get", func(t *testing.T) {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet,
			"/api/v1/orders/01a27db5-7109-7123-80ca-fe466234cddf", nil))

		if w.Code != http.StatusOK {
			t.Fatalf("GET /api/v1/orders/{id}: got status %d, want 200 (body: %s)", w.Code, w.Body.String())
		}
	})
}

func TestNewRouter_OrderRouteAbsentWithoutHandler(t *testing.T) {
	r := NewRouter(Dependencies{
		HealthHandler: handlers.NewHealthHandler(services.NewHealthService("development")),
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/orders", nil))

	if w.Code != http.StatusNotFound {
		t.Errorf("POST /api/v1/orders without handler: got status %d, want %d", w.Code, http.StatusNotFound)
	}
}
