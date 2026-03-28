package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// slidingWindow tracks request timestamps for a single IP within a rolling window.
type slidingWindow struct {
	mu         sync.Mutex
	timestamps []time.Time
}

// count removes stale entries and returns the number of requests in the window.
func (sw *slidingWindow) count(window time.Duration) int {
	sw.mu.Lock()
	defer sw.mu.Unlock()

	cutoff := time.Now().Add(-window)
	valid := sw.timestamps[:0]
	for _, t := range sw.timestamps {
		if t.After(cutoff) {
			valid = append(valid, t)
		}
	}
	sw.timestamps = valid
	return len(sw.timestamps)
}

// add records a new request timestamp.
func (sw *slidingWindow) add() {
	sw.mu.Lock()
	defer sw.mu.Unlock()
	sw.timestamps = append(sw.timestamps, time.Now())
}

// RateLimiter is an in-memory sliding-window rate limiter keyed by IP address.
// It enforces a maximum of `limit` requests per minute per IP (Requirement 12.3).
// No Redis dependency — uses sync.Map for concurrent access.
type RateLimiter struct {
	windows sync.Map
	limit   int
	window  time.Duration
}

// NewRateLimiter creates a RateLimiter with the given per-minute request limit.
func NewRateLimiter(limit int) *RateLimiter {
	return &RateLimiter{
		limit:  limit,
		window: time.Minute,
	}
}

// GinMiddleware returns a Gin handler that enforces the rate limit.
// The 101st request from the same IP within 60 s receives a 429 response.
func (rl *RateLimiter) GinMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()

		val, _ := rl.windows.LoadOrStore(ip, &slidingWindow{})
		sw := val.(*slidingWindow)

		if sw.count(rl.window) >= rl.limit {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":   "rate_limit_exceeded",
				"message": "too many requests, please slow down",
			})
			return
		}

		sw.add()
		c.Next()
	}
}
