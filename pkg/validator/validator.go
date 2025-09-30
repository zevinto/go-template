package validator

import (
	"errors"
	"fmt"
	"go-template/pkg/errorsx"
	"go-template/pkg/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type ValidationErrorDetail struct {
	Field   string      `json:"field"`
	Message string      `json:"message"`
	Value   interface{} `json:"value,omitempty"`
}

func BindAndValidate(c *gin.Context, obj interface{}) bool {
	if err := c.ShouldBind(obj); err != nil {
		handleValidationError(c, err)
		return false
	}
	return true
}

func BindJSONAndValidate(c *gin.Context, obj interface{}) bool {
	if err := c.ShouldBindJSON(obj); err != nil {
		handleValidationError(c, err)
		return false
	}
	return true
}

func handleValidationError(c *gin.Context, err error) {
	var details []ValidationErrorDetail

	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		for _, fieldErr := range validationErrs {
			detail := ValidationErrorDetail{
				Field:   getJSONFieldName(fieldErr),
				Message: getValidationMessage(fieldErr),
				Value:   fieldErr.Value(),
			}
			details = append(details, detail)
		}

		c.JSON(http.StatusOK, response.Response{
			Code:    errorsx.CodeValidationError,
			Message: errorsx.ValidationError.Message,
			Data:    details,
		})
		return
	}

	response.Fail(c, errorsx.ValidationError)
}

func getJSONFieldName(fieldErr validator.FieldError) string {
	return strings.ToLower(fieldErr.Field())
}

func getValidationMessage(fieldErr validator.FieldError) string {
	field := fieldErr.Field()
	tag := fieldErr.Tag()
	param := fieldErr.Param()

	switch tag {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "email":
		return fmt.Sprintf("%s must be a valid email", field)
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", field, param)
	case "max":
		return fmt.Sprintf("%s must be at most %s characters", field, param)
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}
