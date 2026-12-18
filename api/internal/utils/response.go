package utils

import (
	"errors"

	"github.com/gin-gonic/gin"
)

// ApiResponse is the success envelope used by every endpoint.
type ApiResponse struct {
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Status  int    `json:"status"`
}

// AppErr describes an expected application error. Handlers must return it
// instead of leaking internal errors to clients.
type AppErr struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
	Detail     any    `json:"detail,omitempty"`
}

func (e *AppErr) Error() string {
	return e.Message
}

func NewAppError(status int, msg string, detail ...any) *AppErr {
	appErr := &AppErr{
		StatusCode: status,
		Message:    msg,
	}
	if len(detail) > 0 {
		appErr.Detail = detail[0]
	}
	return appErr
}

func SuccessResponse(ctx *gin.Context, status int, data any, message ...string) {
	msg := "success"
	if len(message) > 0 && message[0] != "" {
		msg = message[0]
	}

	ctx.JSON(status, ApiResponse{
		Status:  status,
		Message: msg,
		Data:    data,
	})
}

func ErrorResponse(ctx *gin.Context, status int, err string, detail any) {
	ctx.JSON(status, AppErr{
		StatusCode: status,
		Message:    err,
		Detail:     detail,
	})
}

// HandleError writes err to the response and reports whether it was handled.
// Unknown errors are reported as a generic 500 so internal details stay hidden.
func HandleError(c *gin.Context, err error) bool {
	if err == nil {
		return false
	}

	var appErr *AppErr
	if errors.As(err, &appErr) {
		ErrorResponse(c, appErr.StatusCode, appErr.Message, appErr.Detail)
		return true
	}

	ErrorResponse(c, 500, "internal server error", nil)

	return true
}
