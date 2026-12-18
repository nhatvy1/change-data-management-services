package handlers

import (
	"net/http"
	"strings"
	"time"

	"CDMS/internal/services"
	"CDMS/internal/utils"
	"CDMS/internal/validations"
	"CDMS/internal/vo"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	idempotencyKeyHeader     = "Idempotency-Key"
	idempotentReplayedHeader = "Idempotent-Replayed"
)

type OrderHandler struct {
	service services.OrderService
}

func NewOrderHandler(service services.OrderService) *OrderHandler {
	if service == nil {
		panic("handlers: OrderService is nil")
	}
	return &OrderHandler{service: service}
}

func (h *OrderHandler) Create(c *gin.Context) {
	var req vo.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validations.HandleValidationError(c, err)
		return
	}

	idempotencyKey, ok := extractIdempotencyKey(c)
	if !ok {
		return
	}

	result, err := h.service.CreateOrder(c.Request.Context(), services.CreateOrderParams{
		UserID:         req.UserID,
		TotalAmount:    req.TotalAmount,
		IdempotencyKey: idempotencyKey,
	})
	if utils.HandleError(c, err) {
		return
	}

	if result.Replayed {
		c.Header(idempotentReplayedHeader, "true")
	}

	utils.SuccessResponse(c, http.StatusCreated, toOrderResponse(result.Order))
}

// extractIdempotencyKey reads the optional Idempotency-Key header. When the
// header is present it must contain a single non-empty value; otherwise the
// handler writes a 400 response and reports ok=false.
func extractIdempotencyKey(c *gin.Context) (string, bool) {
	values := c.Request.Header.Values(idempotencyKeyHeader)
	if len(values) == 0 {
		return "", true
	}
	if len(values) > 1 {
		utils.ErrorResponse(c, http.StatusBadRequest, "multiple Idempotency-Key headers are not allowed", nil)
		return "", false
	}

	key := strings.TrimSpace(values[0])
	if key == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Idempotency-Key must not be empty", nil)
		return "", false
	}

	return key, true
}

func (h *OrderHandler) Get(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "invalid order id", nil)
		return
	}

	order, err := h.service.GetOrder(c.Request.Context(), id)
	if utils.HandleError(c, err) {
		return
	}

	utils.SuccessResponse(c, http.StatusOK, toOrderResponse(order))
}

func toOrderResponse(order services.Order) vo.OrderResponse {
	return vo.OrderResponse{
		ID:          order.ID,
		UserID:      order.UserID,
		TotalAmount: order.TotalAmount,
		Status:      order.Status,
		CreatedAt:   order.CreatedAt.Format(time.RFC3339),
	}
}
