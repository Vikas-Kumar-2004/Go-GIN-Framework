package middleware

import (
	"fmt"
	"net/http"

	"api_rate_limiting/service"

	"github.com/gin-gonic/gin"
)

func RateLimiter(svc service.RateLimitService, exceedStatus int) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.GetHeader("X-API-Key")
		if key == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "missing API key",
			})
			c.Abort()
			return
		}

		allowed, retryAfter, err := svc.Check(key)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error",
			})
			c.Abort()
			return
		}

		if !allowed {
			c.Header("Retry-After", fmt.Sprint(retryAfter))
			c.JSON(exceedStatus, gin.H{
				"error":       "rate limit exceeded",
				"retry_after": retryAfter,
				"status":      exceedStatus,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
