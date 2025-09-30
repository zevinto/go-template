package middlewarex

import (
	"go-template/pkg/loggerx"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// LoggerMiddleware 日志中间件
func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		duration := time.Since(start)
		statusCode := c.Writer.Status()

		// 获取请求参数（排除格式、控制器、动作等系统参数）
		params := make(map[string]interface{})
		for key, values := range c.Request.URL.Query() {
			if !isSystemParam(key) && len(values) > 0 {
				if len(values) == 1 {
					params[key] = values[0]
				} else {
					params[key] = values
				}
			}
		}

		// 处理 POST/PUT 等请求体参数
		if c.Request.Method == "POST" || c.Request.Method == "PUT" || c.Request.Method == "PATCH" {
			if contentType := c.GetHeader("Content-Type"); strings.Contains(contentType, "application/json") {
				if bodyParams, exists := c.Get("body_params"); exists {
					if bodyMap, ok := bodyParams.(map[string]interface{}); ok {
						for key, value := range bodyMap {
							if !isSystemParam(key) {
								params[key] = value
							}
						}
					}
				}
			}
		}

		// 获取当前用户信息
		currentUser := make(map[string]interface{})
		if userID, exists := c.Get("user_id"); exists {
			currentUser["id"] = userID
		}
		if username, exists := c.Get("username"); exists {
			currentUser["username"] = username
		}

		// 构建日志字段
		logFields := []zap.Field{
			zap.Time("timestamp", start),
			zap.String("type", "api"),
			zap.String("host", c.Request.Host),
			zap.String("remote_ip", c.ClientIP()),
			zap.String("origin", c.GetHeader("Origin")),
			zap.String("user_agent", c.Request.UserAgent()),

			// 额外的有用字段
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.String("uri", c.Request.RequestURI),
			zap.Int("status", statusCode),
			zap.Duration("duration", duration),
			zap.Int("response_size", c.Writer.Size()),
			zap.Any("current_user", currentUser),
			zap.Any("params", params),
		}

		// 从 Gin Context 中获取并添加 request_id 和 trace_id
		if requestID, exists := c.Get(RequestIDContextKey); exists {
			if idStr, ok := requestID.(string); ok {
				logFields = append(logFields, zap.String("request_id", idStr))
			}
		}
		if traceID, exists := c.Get(TraceIDContextKey); exists {
			if idStr, ok := traceID.(string); ok {
				logFields = append(logFields, zap.String("trace_id", idStr))
			}
		}

		// 添加错误信息（如果存在）
		if len(c.Errors) > 0 {
			errors := make([]string, len(c.Errors))
			for i, err := range c.Errors {
				errors[i] = err.Error()
			}
			logFields = append(logFields, zap.Strings("errors", errors))
		}

		// 根据状态码选择日志级别
		switch {
		case statusCode >= 500:
			loggerx.Error("HTTP Request", logFields...)
		case statusCode >= 400:
			loggerx.Warn("HTTP Request", logFields...)
		default:
			loggerx.Info("HTTP Request", logFields...)
		}
	}
}

// isSystemParam 检查是否为系统参数
func isSystemParam(key string) bool {
	systemParams := []string{"format", "controller", "action", "_method", "authenticity_token"}
	key = strings.ToLower(key)
	for _, param := range systemParams {
		if key == param {
			return true
		}
	}
	return false
}
