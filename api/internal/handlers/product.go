package handlers

import (
	"net/http"

	"CDMS/internal/change"
	"CDMS/internal/services"
	"CDMS/internal/utils"
	"CDMS/internal/vo"

	"github.com/gin-gonic/gin"
)

type CatalogHandler struct {
	service services.ChangeService
}

func NewCatalogHandler(service services.ChangeService) *CatalogHandler {
	if service == nil {
		panic("handlers: ChangeService is nil")
	}
	return &CatalogHandler{service: service}
}

func (h *CatalogHandler) Summary(c *gin.Context) {
	summary, err := h.service.Summary(c.Request.Context())
	if utils.HandleError(c, err) {
		return
	}

	eventCounts := make(map[string]int64, len(summary.EventCounts))
	for key, value := range summary.EventCounts {
		eventCounts[key] = value
	}
	duplicateBlocked := eventCounts[change.ResultDuplicate] + eventCounts[change.ResultStale] + eventCounts[change.ResultConflict]

	recentChanges := make([]vo.ChangeResponse, 0, len(summary.RecentChanges))
	for _, record := range summary.RecentChanges {
		recentChanges = append(recentChanges, toChangeResponse(record))
	}
	recentEvents := make([]vo.IngestionEventResponse, 0, len(summary.RecentEvents))
	for _, record := range summary.RecentEvents {
		recentEvents = append(recentEvents, toEventResponse(record))
	}

	utils.SuccessResponse(c, http.StatusOK, vo.SummaryResponse{
		ProductsTotal:    summary.ProductsTotal,
		ChangesTotal:     summary.ChangesTotal,
		AcceptedTotal:    eventCounts[change.ResultAccepted],
		DuplicateBlocked: duplicateBlocked,
		EventCounts:      eventCounts,
		ChangesByChannel: summary.ChangesByChannel,
		RecentChanges:    recentChanges,
		RecentEvents:     recentEvents,
	})
}

func (h *CatalogHandler) ListProducts(c *gin.Context) {
	page, ok := queryInt(c, "page", 1)
	if !ok {
		return
	}
	pageSize, ok := queryInt(c, "page_size", 20)
	if !ok {
		return
	}

	result, err := h.service.ListProducts(c.Request.Context(), c.Query("search"), page, pageSize)
	if utils.HandleError(c, err) {
		return
	}

	items := make([]vo.ProductResponse, 0, len(result.Items))
	for _, record := range result.Items {
		items = append(items, toProductResponse(record))
	}

	utils.SuccessResponse(c, http.StatusOK, vo.ListResponse{
		Items: items,
		Pagination: vo.PaginationResponse{
			Page:       result.Page,
			PageSize:   result.PageSize,
			Total:      result.Total,
			TotalPages: result.TotalPages,
		},
	})
}

func (h *CatalogHandler) ListChanges(c *gin.Context) {
	page, ok := queryInt(c, "page", 1)
	if !ok {
		return
	}
	pageSize, ok := queryInt(c, "page_size", 20)
	if !ok {
		return
	}

	result, err := h.service.ListChanges(c.Request.Context(), c.Query("channel"), page, pageSize)
	if utils.HandleError(c, err) {
		return
	}

	items := make([]vo.ChangeResponse, 0, len(result.Items))
	for _, record := range result.Items {
		items = append(items, toChangeResponse(record))
	}

	utils.SuccessResponse(c, http.StatusOK, vo.ListResponse{
		Items: items,
		Pagination: vo.PaginationResponse{
			Page:       result.Page,
			PageSize:   result.PageSize,
			Total:      result.Total,
			TotalPages: result.TotalPages,
		},
	})
}

func (h *CatalogHandler) ListEvents(c *gin.Context) {
	page, ok := queryInt(c, "page", 1)
	if !ok {
		return
	}
	pageSize, ok := queryInt(c, "page_size", 20)
	if !ok {
		return
	}

	result, err := h.service.ListEvents(c.Request.Context(), c.Query("channel"), c.Query("result"), page, pageSize)
	if utils.HandleError(c, err) {
		return
	}

	items := make([]vo.IngestionEventResponse, 0, len(result.Items))
	for _, record := range result.Items {
		items = append(items, toEventResponse(record))
	}

	utils.SuccessResponse(c, http.StatusOK, vo.ListResponse{
		Items: items,
		Pagination: vo.PaginationResponse{
			Page:       result.Page,
			PageSize:   result.PageSize,
			Total:      result.Total,
			TotalPages: result.TotalPages,
		},
	})
}
