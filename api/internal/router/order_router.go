package router

import (
	"CDMS/internal/handlers"

	"github.com/gin-gonic/gin"
)

func registerOrderRoutes(r *gin.RouterGroup, orderHandler *handlers.OrderHandler) {
	if orderHandler == nil {
		return
	}

	orders := r.Group("/orders")
	{
		orders.POST("", orderHandler.Create)
		orders.GET("/:id", orderHandler.Get)
	}
}
