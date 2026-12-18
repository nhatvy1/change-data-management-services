package validations

import (
	"fmt"
	"strings"

	"CDMS/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// InitValidator registers the custom validation rules used by request VOs.
// It must run once before the HTTP router serves any request.
func InitValidator() error {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return fmt.Errorf("failed to get validator engine")
	}

	RegisterCustomValidation(v)

	return nil
}

// HandleValidationError returns a consistent 400 response for binding errors.
func HandleValidationError(ctx *gin.Context, err error) {
	validationError, ok := err.(validator.ValidationErrors)
	if !ok {
		utils.ErrorResponse(ctx, 400, "Yêu cầu không hợp lệ", err.Error())
		return
	}

	errors := make(map[string]string)
	for _, e := range validationError {
		root := strings.Split(e.Namespace(), ".")[0]
		rawPath := strings.TrimPrefix(e.Namespace(), root+".")
		parts := strings.Split(rawPath, ".")

		for i, part := range parts {
			if strings.Contains(part, "[") {
				idx := strings.Index(part, "[")
				base := utils.CamelToSnake(part[:idx])
				parts[i] = base + part[idx:]
				continue
			}
			parts[i] = utils.CamelToSnake(part)
		}

		fieldPath := strings.Join(parts, ".")
		errors[fieldPath] = validationMessage(e, fieldPath)
	}

	utils.ErrorResponse(ctx, 400, "Validation error", errors)
}

func validationMessage(e validator.FieldError, fieldPath string) string {
	switch e.Tag() {
	case "gt":
		return fmt.Sprintf("%s phải lớn hơn %s", fieldPath, e.Param())
	case "lt":
		return fmt.Sprintf("%s phải nhỏ hơn %s", fieldPath, e.Param())
	case "gte":
		return fmt.Sprintf("%s phải lớn hơn hoặc bằng %s", fieldPath, e.Param())
	case "lte":
		return fmt.Sprintf("%s phải nhỏ hơn hoặc bằng %s", fieldPath, e.Param())
	case "uuid":
		return fmt.Sprintf("%s phải là UUID hợp lệ", fieldPath)
	case "slug":
		return fmt.Sprintf("%s chỉ được chứa chữ thường, số, dấu gạch ngang hoặc dấu chấm", fieldPath)
	case "min":
		return fmt.Sprintf("%s phải nhiều hơn %s ký tự", fieldPath, e.Param())
	case "max":
		return fmt.Sprintf("%s phải ít hơn %s ký tự", fieldPath, e.Param())
	case "min_int":
		return fmt.Sprintf("%s phải có giá trị lớn hơn %s", fieldPath, e.Param())
	case "max_int":
		return fmt.Sprintf("%s phải có giá trị bé hơn %s", fieldPath, e.Param())
	case "oneof":
		allowedValues := strings.Join(strings.Split(e.Param(), " "), ",")
		return fmt.Sprintf("%s phải là một trong các giá trị: %s", fieldPath, allowedValues)
	case "required":
		return fmt.Sprintf("%s là bắt buộc", fieldPath)
	case "search":
		return fmt.Sprintf("%s chỉ được chứa chữ thường, in hoa, số và khoảng trắng", fieldPath)
	case "email":
		return fmt.Sprintf("%s phải đúng định dạng là email", fieldPath)
	case "datetime":
		return fmt.Sprintf("%s phải theo đúng định dạng YYYY-MM-DD", fieldPath)
	case "password_strong":
		return fmt.Sprintf("%s phải ít nhất 6 ký tự bao gồm (chữ thường, chữ in hoa, số và ký tự đặc biệt)", fieldPath)
	case "file_ext":
		allowedValues := strings.Join(strings.Split(e.Param(), " "), ",")
		return fmt.Sprintf("%s chỉ cho phép những file có extension: %s", fieldPath, allowedValues)
	case "iso_datetime":
		return fmt.Sprintf(
			"%s phải đúng định dạng ISO 8601 (ví dụ: 2024-12-31T23:59:59Z hoặc 2024-12-31T23:59:59+07:00)",
			fieldPath,
		)
	case "future_datetime":
		return fmt.Sprintf("%s phải là thời điểm trong tương lai", fieldPath)
	case "decimal":
		return fmt.Sprintf("%s phải là số hợp lệ (tối đa 2 chữ số thập phân)", fieldPath)
	case "url":
		return fmt.Sprintf("%s phải là URL hợp lệ (ví dụ: https://example.com)", fieldPath)
	default:
		return fmt.Sprintf("%s không hợp lệ", fieldPath)
	}
}
