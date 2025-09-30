package middlewarex

import (
	"go-template/pkg/errorsx"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimiter 限流器接口
type RateLimiter interface {
	Allow(key string) bool
}

// TokenBucket 令牌桶限流器
type TokenBucket struct {
	capacity int64     // 桶容量
	tokens   int64     // 当前令牌数
	rate     int64     // 令牌生成速率(每秒)
	lastTime time.Time // 上次更新时间
	mu       sync.Mutex
}

func NewTokenBucket(capacity, rate int64) *TokenBucket {
	return &TokenBucket{
		capacity: capacity,
		tokens:   capacity,
		rate:     rate,
		lastTime: time.Now(),
	}
}

func (t *TokenBucket) Allow(key string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(t.lastTime).Seconds()

	// 添加新令牌
	t.tokens += int64(elapsed * float64(t.rate))
	if t.tokens > t.capacity {
		t.tokens = t.capacity
	}
	t.lastTime = now
	if t.tokens > 0 {
		t.tokens--
		return true
	}
	return false
}

// RateLimitMiddleware 限流中间件
func RateLimitMiddleware(limiter RateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.ClientIP()
		if !limiter.Allow(key) {
			c.Error(errorsx.TooManyRequestsError)
			return
		}
		c.Next()
	}
}
