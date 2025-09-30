package middlewarex

import (
	"go-template/pkg/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

// IDMiddlewareFactory 创建一个 Gin 中间件，用于处理请求 ID、追踪 ID 等。
// 它会从指定的 headerName 读取 ID，如果不存在，则生成一个新的 UUIDv7。
// 然后将该 ID 设置到 Gin 上下文的 contextKey 和响应头中。
func IDMiddlewareFactory(headerName, contextKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(headerName)
		if id == "" {
			var err error
			id, err = utils.GenerateUUID()
			if err != nil {
				// UUID 生成失败是服务器内部错误
				c.AbortWithStatus(http.StatusInternalServerError)
				return
			}
		}

		c.Set(contextKey, id)
		c.Header(headerName, id)

		c.Next()
	}
}
