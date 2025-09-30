// pkg/response/response.go
package response

import (
	"go-template/pkg/errorsx"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`           // 业务状态码
	Message string      `json:"message"`        // 响应消息
	Data    interface{} `json:"data,omitempty"` // 响应数据
}

// PageData 分页数据结构
type PageData struct {
	Rows       interface{} `json:"rows"`        // 数据列表
	Total      int64       `json:"total"`       // 总数量
	Page       int         `json:"page"`        // 当前页码
	PageSize   int         `json:"page_size"`   // 每页大小
	TotalPages int         `json:"total_pages"` // 总页数
}

// Success 成功响应
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    errorsx.CodeSuccess,
		Message: errorsx.Success.Message,
		Data:    data,
	})
}

// SuccessWithPage 成功响应分页数据
func SuccessWithPage(c *gin.Context, row interface{}, total int64, page, pageSize int) {
	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))
	pageData := PageData{
		Rows:       row,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}
	Success(c, pageData)
}

// Fail 错误响应, 处理所有业务错误的唯一入口, 由 ErrorHandlerMiddleware 调用。
func Fail(c *gin.Context, err *errorsx.AppError) {
	c.JSON(http.StatusOK, Response{
		Code:    err.Code,
		Message: err.Message,
	})
}

// MapBusinessCodeToHTTPCode 将业务错误码映射到 HTTP 状态码。
func MapBusinessCodeToHTTPCode(code int) int {
	switch code {
	case errorsx.CodeSuccess:
		return http.StatusOK
	case errorsx.CodeValidationError:
		return http.StatusBadRequest
	case errorsx.CodeUnauthorized, errorsx.CodeTokenExpired, errorsx.CodeTokenInValid:
		return http.StatusUnauthorized
	case errorsx.CodePermissionDenied:
		return http.StatusForbidden
	case errorsx.CodeRecordNotFound:
		return http.StatusNotFound

	case errorsx.CodeInternalServerError, errorsx.CodeServiceError, errorsx.CodeDatabaseError, errorsx.CodeCacheError:
		return http.StatusInternalServerError
	default:
		// 对于未明确映射的业务错误码，可以返回 400 或 500
		// 这里选择 400，因为大部分业务错误源于客户端请求
		if code > 10000 && code < 20000 {
			return http.StatusBadRequest
		}
		return http.StatusInternalServerError
	}
}
