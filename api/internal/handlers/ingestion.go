package handlers

import (
	"errors"
	"net/http"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"CDMS/internal/change"
	"CDMS/internal/ingestion/excel"
	"CDMS/internal/services"
	"CDMS/internal/utils"
	"CDMS/internal/validations"
	"CDMS/internal/vo"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const excelContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

type IngestionHandler struct {
	changes services.ChangeService
	polling services.PollingController
	log     *zap.Logger
}

func NewIngestionHandler(changes services.ChangeService, polling services.PollingController, log *zap.Logger) *IngestionHandler {
	if changes == nil {
		panic("handlers: ChangeService is nil")
	}
	if polling == nil {
		panic("handlers: PollingController is nil")
	}
	if log == nil {
		log = zap.NewNop()
	}
	return &IngestionHandler{changes: changes, polling: polling, log: log}
}

// Webhook receives a single product change from a callback client.
func (h *IngestionHandler) Webhook(c *gin.Context) {
	var req vo.WebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validations.HandleValidationError(c, err)
		return
	}
	if req.Product == nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Validation error", map[string]string{"product": "is required"})
		return
	}

	product, err := payloadToProduct(req.Product)
	if err != nil {
		h.changes.RecordRejected(c.Request.Context(), change.ChannelWebhook, req.Product.ProductID, req.Product.Version, err.Error())
		utils.ErrorResponse(c, http.StatusBadRequest, "Validation error", validationDetail(err))
		return
	}

	eventID, err := change.ValidateEventID(req.EventID)
	if err != nil {
		h.changes.RecordRejected(c.Request.Context(), change.ChannelWebhook, product.ProductID, product.Version, err.Error())
		utils.ErrorResponse(c, http.StatusBadRequest, "Validation error", validationDetail(err))
		return
	}

	result, err := h.changes.Process(c.Request.Context(), change.ChannelWebhook, eventID, product)
	if utils.HandleError(c, err) {
		return
	}

	c.Header("X-CDMS-Result", result.Result)
	response := vo.ProcessResultResponse{
		Result:    result.Result,
		Channel:   change.ChannelWebhook,
		ProductID: result.ProductID,
		Version:   result.Version,
		ChangeKey: result.ChangeKey,
		Message:   result.Message,
	}

	switch result.Result {
	case change.ResultAccepted:
		utils.SuccessResponse(c, http.StatusCreated, response, result.Message)
	case change.ResultConflict:
		utils.ErrorResponse(c, http.StatusConflict, result.Message, response)
	default:
		utils.SuccessResponse(c, http.StatusOK, response, result.Message)
	}
}

func (h *IngestionHandler) UploadExcel(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, excel.MaxFileSizeBytes+(2<<20))

	fileHeader, err := c.FormFile("file")
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(strings.ToLower(err.Error()), "too large") {
			status = http.StatusRequestEntityTooLarge
		}
		utils.ErrorResponse(c, status, "file field is required (multipart/form-data)", err.Error())
		return
	}
	if !strings.EqualFold(filepath.Ext(fileHeader.Filename), ".xlsx") {
		utils.ErrorResponse(c, http.StatusBadRequest, "only .xlsx files are supported", nil)
		return
	}
	if fileHeader.Size > excel.MaxFileSizeBytes {
		utils.ErrorResponse(c, http.StatusRequestEntityTooLarge, "Excel file is too large (max 10 MiB)", nil)
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "cannot open uploaded file", nil)
		return
	}
	defer func() { _ = file.Close() }()

	parsed, err := excel.Parse(file)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "invalid Excel file", err.Error())
		return
	}

	summary := vo.ExcelImportResponse{
		TotalRows: parsed.TotalRows,
		Rows:      make([]vo.ExcelRowResponse, 0, parsed.TotalRows),
	}

	for _, issue := range parsed.Issues {
		summary.Rejected++
		summary.Rows = append(summary.Rows, vo.ExcelRowResponse{
			Row:       issue.RowNumber,
			ProductID: issue.ProductID,
			Version:   issue.Version,
			Result:    change.ResultRejected,
			Message:   issue.Message,
		})
	}

	for _, row := range parsed.Rows {
		result, procErr := h.changes.Process(c.Request.Context(), change.ChannelExcel, row.EventID, row.Product)
		if procErr != nil {
			message := procErr.Error()
			var appErr *utils.AppErr
			if errors.As(procErr, &appErr) {
				message = appErr.Message
				if details, ok := appErr.Detail.(map[string]string); ok && len(details) > 0 {
					message = formatFieldErrors(details)
				}
				if appErr.StatusCode < 500 {
					summary.Rejected++
					summary.Rows = append(summary.Rows, vo.ExcelRowResponse{
						Row: row.RowNumber, ProductID: row.Product.ProductID, Version: row.Product.Version,
						Result: change.ResultRejected, Message: message,
					})
					continue
				}
			}
			summary.Failed++
			summary.Rows = append(summary.Rows, vo.ExcelRowResponse{
				Row: row.RowNumber, ProductID: row.Product.ProductID, Version: row.Product.Version,
				Result: "failed", Message: message,
			})
			h.log.Error("excel row processing failed", zap.Int("row", row.RowNumber), zap.Error(procErr))
			continue
		}

		switch result.Result {
		case change.ResultAccepted:
			summary.Accepted++
		case change.ResultDuplicate:
			summary.Duplicate++
		case change.ResultStale:
			summary.Stale++
		case change.ResultConflict:
			summary.Conflict++
		}
		summary.Rows = append(summary.Rows, vo.ExcelRowResponse{
			Row:       row.RowNumber,
			ProductID: result.ProductID,
			Version:   result.Version,
			Result:    result.Result,
			Message:   result.Message,
		})
	}

	sort.SliceStable(summary.Rows, func(i, j int) bool { return summary.Rows[i].Row < summary.Rows[j].Row })

	status := http.StatusOK
	message := "Excel import completed"
	if summary.Failed > 0 {
		status = http.StatusMultiStatus
		message = "Excel import completed with failed rows"
	}
	utils.SuccessResponse(c, status, summary, message)
}

func (h *IngestionHandler) DownloadTemplate(c *gin.Context) {
	data, err := excel.Template()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "could not build Excel template", nil)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="cdms-product-template.xlsx"`)
	c.Data(http.StatusOK, excelContentType, data)
}

func (h *IngestionHandler) PollNow(c *gin.Context) {
	run, err := h.polling.RunNow(c.Request.Context())
	if utils.HandleError(c, err) {
		return
	}
	message := "polling completed"
	if run.Status == "failed" {
		message = "polling failed; see error_message for details"
	}
	utils.SuccessResponse(c, http.StatusOK, toPollingRunResponse(run), message)
}

func (h *IngestionHandler) PollingStatus(c *gin.Context) {
	status, err := h.polling.Status(c.Request.Context())
	if utils.HandleError(c, err) {
		return
	}
	utils.SuccessResponse(c, http.StatusOK, toPollingStatusResponse(status))
}

func (h *IngestionHandler) UpdatePollingConfig(c *gin.Context) {
	var req vo.PollingConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validations.HandleValidationError(c, err)
		return
	}
	status, err := h.polling.UpdateConfig(c.Request.Context(), req.Enabled, req.IntervalSeconds)
	if utils.HandleError(c, err) {
		return
	}
	utils.SuccessResponse(c, http.StatusOK, toPollingStatusResponse(status), "polling configuration updated")
}

func payloadToProduct(payload *vo.ProductPayload) (change.Product, error) {
	fields := make(map[string]string)

	var price float64
	if payload.Price == nil {
		fields["price"] = "is required"
	} else {
		price = float64(*payload.Price)
	}

	var stock int
	if payload.StockQuantity == nil {
		fields["stock_quantity"] = "is required"
	} else {
		stock = *payload.StockQuantity
	}

	var updatedAt time.Time
	if parsed, err := change.ParseTime(payload.UpdatedAt); err != nil {
		fields["updated_at"] = err.Error()
	} else {
		updatedAt = parsed
	}

	product, err := change.Normalize(change.Product{
		ProductID:     payload.ProductID,
		SKU:           payload.SKU,
		Name:          payload.Name,
		Description:   payload.Description,
		Price:         price,
		StockQuantity: stock,
		Status:        payload.Status,
		Version:       payload.Version,
		UpdatedAt:     updatedAt,
	})
	if err != nil {
		vErr, ok := err.(*change.ValidationError)
		if !ok {
			return change.Product{}, err
		}
		for field, message := range vErr.Fields {
			if _, exists := fields[field]; !exists {
				fields[field] = message
			}
		}
	}

	if len(fields) > 0 {
		return change.Product{}, &change.ValidationError{Fields: fields}
	}
	return product, nil
}

func validationDetail(err error) any {
	if vErr, ok := err.(*change.ValidationError); ok {
		return vErr.Fields
	}
	return nil
}

func formatFieldErrors(fields map[string]string) string {
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+": "+fields[key])
	}
	return strings.Join(parts, "; ")
}
