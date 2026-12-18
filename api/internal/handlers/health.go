package handlers

import (
	"net/http"

	"CDMS/internal/services"
	"CDMS/internal/utils"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	service services.HealthService
}

func NewHealthHandler(service services.HealthService) *HealthHandler {
	if service == nil {
		panic("handlers: HealthService is nil")
	}
	return &HealthHandler{service: service}
}

func (h *HealthHandler) Check(c *gin.Context) {
	result, err := h.service.Check(c.Request.Context())
	if err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "service unavailable", gin.H{"status": "unavailable"})
		return
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{
		"status": result.Status,
		"env":    result.Env,
	})
}
