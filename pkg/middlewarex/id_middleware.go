package middlewarex

import "github.com/gin-gonic/gin"

const (
	TraceIDHeader     = "X-Trace-ID"
	TraceIDContextKey = "trace_id" // Gin Context 中存储 trace_id 的键

	RequestIDHeader     = "X-Request-ID"
	RequestIDContextKey = "request_id" // Gin Context 中存储 request_id 的键
)

// TraceMiddleware 追踪 ID 中间件，使用工厂函数创建
func TraceMiddleware() gin.HandlerFunc {
	return IDMiddlewareFactory(TraceIDHeader, TraceIDContextKey)
}

// RequestIDMiddleware 请求 ID 中间件，使用工厂函数创建
func RequestIDMiddleware() gin.HandlerFunc {
	return IDMiddlewareFactory(RequestIDHeader, RequestIDContextKey)
}
