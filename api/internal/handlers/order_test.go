package handlers_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"CDMS/internal/handlers"
	"CDMS/internal/services"
	"CDMS/internal/utils"
	"CDMS/internal/validations"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
	if err := validations.InitValidator(); err != nil {
		panic(err)
	}
}

type fakeOrderService struct {
	err       error
	getErr    error
	replayed  bool
	gotParams services.CreateOrderParams
	gotID     string
}

func (f *fakeOrderService) CreateOrder(_ context.Context, params services.CreateOrderParams) (services.CreateOrderResult, error) {
	f.gotParams = params
	if f.err != nil {
		return services.CreateOrderResult{}, f.err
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

func (f *fakeOrderService) GetOrder(_ context.Context, id string) (services.Order, error) {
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

func newOrderEngine(svc services.OrderService) *gin.Engine {
	r := gin.New()
	handler := handlers.NewOrderHandler(svc)
	r.POST("/orders", handler.Create)
	r.GET("/orders/:id", handler.Get)
	return r
}

func doRequest(r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	return doRequestWithHeaders(r, method, path, body, nil)
}

func doRequestWithHeaders(r *gin.Engine, method, path, body string, headers map[string][]string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	for key, values := range headers {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}
	r.ServeHTTP(w, req)
	return w
}

func TestOrderHandler_CreateSuccess(t *testing.T) {
	svc := &fakeOrderService{}
	r := newOrderEngine(svc)

	w := doRequest(r, http.MethodPost, "/orders",
		`{"user_id":"11111111-1111-1111-1111-111111111111","total_amount":"123.45"}`)

	if w.Code != http.StatusCreated {
		t.Fatalf("POST /orders: got status %d, want %d (body: %s)", w.Code, http.StatusCreated, w.Body.String())
	}

	for _, want := range []string{
		`"message":"success"`,
		`"id":"01a27db5-7109-7123-80ca-fe466234cddf"`,
		`"user_id":"11111111-1111-1111-1111-111111111111"`,
		`"total_amount":"123.45"`,
		`"status":"pending"`,
		`"created_at":"2026-12-16T07:00:00Z"`,
	} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("POST /orders: body %q missing %s", w.Body.String(), want)
		}
	}

	if svc.gotParams.UserID != "11111111-1111-1111-1111-111111111111" || svc.gotParams.TotalAmount != "123.45" {
		t.Errorf("POST /orders: service params = %+v", svc.gotParams)
	}
	if svc.gotParams.IdempotencyKey != "" {
		t.Errorf("POST /orders without header: idempotency key = %q, want empty", svc.gotParams.IdempotencyKey)
	}
	if w.Header().Get("Idempotent-Replayed") != "" {
		t.Errorf("POST /orders: unexpected Idempotent-Replayed header %q", w.Header().Get("Idempotent-Replayed"))
	}
}

func TestOrderHandler_CreateIdempotencyKey(t *testing.T) {
	body := `{"user_id":"11111111-1111-1111-1111-111111111111","total_amount":"123.45"}`

	t.Run("header is forwarded to service", func(t *testing.T) {
		svc := &fakeOrderService{}
		w := doRequestWithHeaders(newOrderEngine(svc), http.MethodPost, "/orders", body,
			map[string][]string{"Idempotency-Key": {"  key-1  "}})

		if w.Code != http.StatusCreated {
			t.Fatalf("POST /orders: got status %d, want 201 (body: %s)", w.Code, w.Body.String())
		}
		if svc.gotParams.IdempotencyKey != "key-1" {
			t.Errorf("idempotency key = %q, want key-1", svc.gotParams.IdempotencyKey)
		}
	})

	t.Run("replayed response is marked", func(t *testing.T) {
		w := doRequestWithHeaders(newOrderEngine(&fakeOrderService{replayed: true}), http.MethodPost, "/orders", body,
			map[string][]string{"Idempotency-Key": {"key-1"}})

		if w.Code != http.StatusCreated {
			t.Fatalf("POST /orders: got status %d, want 201 (body: %s)", w.Code, w.Body.String())
		}
		if w.Header().Get("Idempotent-Replayed") != "true" {
			t.Errorf("Idempotent-Replayed = %q, want true", w.Header().Get("Idempotent-Replayed"))
		}
	})

	t.Run("blank header is rejected", func(t *testing.T) {
		svc := &fakeOrderService{}
		w := doRequestWithHeaders(newOrderEngine(svc), http.MethodPost, "/orders", body,
			map[string][]string{"Idempotency-Key": {"   "}})

		if w.Code != http.StatusBadRequest {
			t.Fatalf("POST /orders: got status %d, want 400 (body: %s)", w.Code, w.Body.String())
		}
		if svc.gotParams.UserID != "" {
			t.Errorf("service should not be called for blank Idempotency-Key")
		}
	})

	t.Run("multiple headers are rejected", func(t *testing.T) {
		w := doRequestWithHeaders(newOrderEngine(&fakeOrderService{}), http.MethodPost, "/orders", body,
			map[string][]string{"Idempotency-Key": {"key-1", "key-2"}})

		if w.Code != http.StatusBadRequest {
			t.Fatalf("POST /orders: got status %d, want 400 (body: %s)", w.Code, w.Body.String())
		}
	})

	t.Run("idempotency conflict maps to 409", func(t *testing.T) {
		svc := &fakeOrderService{err: utils.NewAppError(http.StatusConflict, "idempotency key was already used with a different request")}
		w := doRequestWithHeaders(newOrderEngine(svc), http.MethodPost, "/orders", body,
			map[string][]string{"Idempotency-Key": {"key-1"}})

		if w.Code != http.StatusConflict {
			t.Fatalf("POST /orders: got status %d, want 409 (body: %s)", w.Code, w.Body.String())
		}
	})
}

func TestOrderHandler_CreateErrors(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		svcErr     error
		wantStatus int
		wantBody   string
	}{
		{
			name:       "invalid JSON body",
			body:       `{"user_id":`,
			wantStatus: http.StatusBadRequest,
			wantBody:   "Yêu cầu không hợp lệ",
		},
		{
			name:       "missing required fields",
			body:       `{}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   "Validation error",
		},
		{
			name:       "invalid uuid and amount",
			body:       `{"user_id":"not-a-uuid","total_amount":"-2"}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   "phải là UUID hợp lệ",
		},
		{
			name:       "service error is generic 500",
			body:       `{"user_id":"11111111-1111-1111-1111-111111111111","total_amount":"1.00"}`,
			svcErr:     errors.New("db password=secret"),
			wantStatus: http.StatusInternalServerError,
			wantBody:   "internal server error",
		},
		{
			name:       "application error keeps its status",
			body:       `{"user_id":"11111111-1111-1111-1111-111111111111","total_amount":"1.00"}`,
			svcErr:     utils.NewAppError(http.StatusBadRequest, "user not found"),
			wantStatus: http.StatusBadRequest,
			wantBody:   "user not found",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newOrderEngine(&fakeOrderService{err: tc.svcErr})

			w := doRequest(r, http.MethodPost, "/orders", tc.body)

			if w.Code != tc.wantStatus {
				t.Fatalf("POST /orders: got status %d, want %d (body: %s)", w.Code, tc.wantStatus, w.Body.String())
			}
			if !strings.Contains(w.Body.String(), tc.wantBody) {
				t.Errorf("POST /orders: body %q missing %q", w.Body.String(), tc.wantBody)
			}
			if strings.Contains(w.Body.String(), "secret") {
				t.Errorf("POST /orders: response must not leak internal error: %s", w.Body.String())
			}
		})
	}
}

func TestOrderHandler_Get(t *testing.T) {
	const id = "01a27db5-7109-7123-80ca-fe466234cddf"

	t.Run("success", func(t *testing.T) {
		svc := &fakeOrderService{}
		w := doRequest(newOrderEngine(svc), http.MethodGet, "/orders/"+id, "")

		if w.Code != http.StatusOK {
			t.Fatalf("GET /orders/{id}: got status %d, want 200 (body: %s)", w.Code, w.Body.String())
		}
		if !strings.Contains(w.Body.String(), `"id":"`+id+`"`) {
			t.Errorf("GET /orders/{id}: body %q missing id", w.Body.String())
		}
		if svc.gotID != id {
			t.Errorf("GET /orders/{id}: service got id %q, want %q", svc.gotID, id)
		}
	})

	t.Run("invalid id", func(t *testing.T) {
		w := doRequest(newOrderEngine(&fakeOrderService{}), http.MethodGet, "/orders/not-a-uuid", "")

		if w.Code != http.StatusBadRequest {
			t.Fatalf("GET /orders/{id}: got status %d, want 400", w.Code)
		}
		if !strings.Contains(w.Body.String(), "invalid order id") {
			t.Errorf("GET /orders/{id}: body %q missing invalid order id", w.Body.String())
		}
	})

	t.Run("not found", func(t *testing.T) {
		svc := &fakeOrderService{getErr: utils.NewAppError(http.StatusNotFound, "order not found")}
		w := doRequest(newOrderEngine(svc), http.MethodGet, "/orders/"+id, "")

		if w.Code != http.StatusNotFound {
			t.Fatalf("GET /orders/{id}: got status %d, want 404 (body: %s)", w.Code, w.Body.String())
		}
	})
}
