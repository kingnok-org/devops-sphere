package middleware

import (
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"

	"devops-sphere/backend/pkg/response"
)

// CORS 跨域处理
func CORS(origins string) gin.HandlerFunc {
	allowed := make(map[string]bool)
	allowAll := false
	for _, origin := range strings.Split(origins, ",") {
		origin = strings.TrimSpace(origin)
		if origin == "*" {
			allowAll = true
		}
		if origin != "" {
			allowed[origin] = true
		}
	}
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && (allowAll || allowed[origin]) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Authorization,Content-Type,X-Requested-With")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// RequestLogger 请求日志中间件
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		slog.Info("HTTP 请求",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"latency", time.Since(start).Milliseconds(),
			"ip", c.ClientIP(),
			"user", CurrentUsername(c),
		)
	}
}

// Recovery 统一 panic 恢复
func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, err any) {
		slog.Error("请求发生 panic", "error", err, "path", c.Request.URL.Path)
		response.Fail(c, errAsError(err))
		c.Abort()
	})
}

type panicError struct{ value any }

func (p panicError) Error() string {
	if s, ok := p.value.(string); ok {
		return s
	}
	return "服务器内部错误"
}

func errAsError(v any) error { return panicError{value: v} }

// RateLimit 基于 IP 的令牌桶限流
func RateLimit(perSecond float64, burst int) gin.HandlerFunc {
	type entry struct {
		limiter *rate.Limiter
		seen    time.Time
	}
	var (
		mu        sync.Mutex
		visitors  = make(map[string]*entry)
		lastSweep = time.Now()
	)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		mu.Lock()
		item, ok := visitors[ip]
		if !ok {
			item = &entry{limiter: rate.NewLimiter(rate.Limit(perSecond), burst)}
			visitors[ip] = item
		}
		item.seen = time.Now()
		// 定期清理长时间未访问的 IP，避免内存膨胀
		if time.Since(lastSweep) > 10*time.Minute {
			for key, value := range visitors {
				if time.Since(value.seen) > 10*time.Minute {
					delete(visitors, key)
				}
			}
			lastSweep = time.Now()
		}
		allowed := item.limiter.Allow()
		mu.Unlock()

		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"code": 429, "message": "请求过于频繁，请稍后再试"})
			return
		}
		c.Next()
	}
}

