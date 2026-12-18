package router

import (
	"CDMS/internal/handlers"
	"CDMS/internal/middlewares"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Dependencies struct {
	HealthHandler *handlers.HealthHandler
	OrderHandler  *handlers.OrderHandler

	Logger             *zap.Logger
	CORSAllowedOrigins []string
}

func NewRouter(deps Dependencies) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	if deps.Logger != nil {
		r.Use(middlewares.LoggerMiddleware(deps.Logger))
	}

	if len(deps.CORSAllowedOrigins) > 0 {
		r.Use(middlewares.CORS(deps.CORSAllowedOrigins))
	}

	registerHealthRoutes(r, deps.HealthHandler)

	v1 := r.Group("/api/v1")
	registerOrderRoutes(v1, deps.OrderHandler)

	return r
}
