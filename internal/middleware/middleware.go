package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rateguard/rateguard/internal/limiter"
	"github.com/rateguard/rateguard/internal/metrics"
)

const (
	globalKey = "__global__"
	headerKey = "X-API-Key"
)

// RateLimit wraps a limiter store and applies rate limiting in Gin middleware.
func RateLimit(store *limiter.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := clientIP(c.Request)
		apiKey := strings.TrimSpace(c.GetHeader(headerKey))
		allowed := store.Allow(globalKey, ip, apiKey)
		if !allowed {
			metrics.IncRejected(c.Request.URL.Path)
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
			})
			return
		}
		metrics.IncAllowed(c.Request.URL.Path)
		c.Next()
	}
}

// clientIP returns the real client IP (supports X-Forwarded-For, X-Real-IP).
func clientIP(r *http.Request) string {
	if x := r.Header.Get("X-Forwarded-For"); x != "" {
		if i := strings.Index(x, ","); i > 0 {
			return strings.TrimSpace(x[:i])
		}
		return strings.TrimSpace(x)
	}
	if x := r.Header.Get("X-Real-IP"); x != "" {
		return strings.TrimSpace(x)
	}
	return r.RemoteAddr
}
