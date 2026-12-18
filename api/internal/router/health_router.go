package router

import (
	"CDMS/internal/handlers"

	"github.com/gin-gonic/gin"
)

func registerHealthRoutes(r *gin.Engine, healthHandler *handlers.HealthHandler) {
	if healthHandler == nil {
		return
	}

	r.GET("/health", healthHandler.Check)
}
