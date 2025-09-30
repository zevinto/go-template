package middlewarex

import (
	"go-template/pkg/errorsx"
	"go-template/pkg/loggerx"
	"net"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// IPWhitelistMiddleware IP 白名单中间件
func IPWhitelistMiddleware(allowedIPs ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		clientIP := c.ClientIP()

		allowed := false
		for _, ip := range allowedIPs {
			if strings.Contains(ip, "/") {
				// CIDR 格式
				_, ipNet, err := net.ParseCIDR(ip)
				if err == nil && ipNet.Contains(net.ParseIP(clientIP)) {
					allowed = true
					break
				}
			} else {
				// 单个 IP
				if clientIP == ip {
					allowed = true
					break
				}
			}
		}
		if !allowed {
			loggerx.Warn("IP not in whitelist",
				zap.String("clientIP", clientIP),
				zap.Strings("allowedIPs", allowedIPs))
			c.Error(errorsx.PermissionDeniedError)
			return
		}
		c.Next()
	}
}
