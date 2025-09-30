package middlewarex

import (
	"errors"
	"go-template/pkg/errorsx"
	"go-template/pkg/loggerx"
	"go-template/pkg/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ErrorHandlerMiddleware 是一个 Gin 中间件，用于统一处理错误。
// 它可以捕获 panic 和业务逻辑返回的 error，并将其转换为标准的 JSON API 响应。
func ErrorHandlerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				// 记录 panic 错误
				loggerx.Error("Panic recovered",
					zap.Any("error", r),
					zap.Stack("stack"),
				)

				// 响应服务器内部错误
				response.Fail(c, errorsx.InternalServerError)
			}
		}()

		c.Next()

		// 检查 Gin Context 中是否有错误
		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			// 尝试将 error 转换为 AppError
			var appErr *errorsx.AppError
			if errors.As(err, &appErr) {
				// 已知的业务错误
				response.Fail(c, appErr)
				return
			}

			// 对未知错误进行包装
			unknownErr := errorsx.Wrap(err, errorsx.CodeInternalServerError, "Internal server error")
			loggerx.Error("Unknown error caught by middleware", zap.Error(unknownErr))
			response.Fail(c, unknownErr)
		}
	}
}
