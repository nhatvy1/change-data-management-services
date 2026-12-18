package router

import (
	"CDMS/internal/handlers"

	"github.com/gin-gonic/gin"
)

func registerCDMSRoutes(r *gin.RouterGroup, catalogHandler *handlers.CatalogHandler, ingestionHandler *handlers.IngestionHandler) {
	if catalogHandler != nil {
		r.GET("/dashboard/summary", catalogHandler.Summary)
		r.GET("/products", catalogHandler.ListProducts)
		r.GET("/changes", catalogHandler.ListChanges)
		r.GET("/ingestion-events", catalogHandler.ListEvents)
	}

	if ingestionHandler != nil {
		r.POST("/webhooks/inventory", ingestionHandler.Webhook)
		r.POST("/ingest/excel", ingestionHandler.UploadExcel)
		r.GET("/ingest/excel/template", ingestionHandler.DownloadTemplate)
		r.GET("/polling/status", ingestionHandler.PollingStatus)
		r.PATCH("/polling/config", ingestionHandler.UpdatePollingConfig)
		r.POST("/polling/run", ingestionHandler.PollNow)
	}
}
