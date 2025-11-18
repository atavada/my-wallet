package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/atavada/my-wallet/config"

	"github.com/gin-gonic/gin"
)

// RateLimiter middleware to limit requests
func RateLimiter() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := context.Background()
		
		// Rate limit key
		key := "my-rate-limit"
		
		// Using Redis with sliding window (100 requests per 60 seconds)
		// Get current count
		pipe := config.RedisClient.Pipeline()
		
		// Increment counter
		incr := pipe.Incr(ctx, key)
		
		// Set expiry if it's a new key
		pipe.Expire(ctx, key, 60*time.Second)
		
		_, err := pipe.Exec(ctx)
		
		if err != nil {
			// If Redis fails, allow the request (fail open)
			c.Next()
			return
		}
		
		count := incr.Val()
		
		// Check if rate limit exceeded (100 requests per 60 seconds)
		if count > 100 {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"message": "Too many requests, please try again later.",
			})
			c.Abort()
			return
		}
		
		// Add rate limit headers
		c.Header("X-RateLimit-Limit", "100")
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", 100-count))
		
		c.Next()
	}
}