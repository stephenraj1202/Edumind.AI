// Package middleware_test contains property-based tests for the rate limiter middleware.
// Feature: ai-education-platform, Property 8: No IP address can exceed 100 requests per minute; the 101st request always receives a 429 response
// Validates: Requirements 12.3
package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"ai-education-platform/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// newRateLimiterRouter builds a minimal Gin router with RateLimiter applied globally.
func newRateLimiterRouter(limit int) *gin.Engine {
	gin.SetMode(gin.TestMode)
	rl := middleware.NewRateLimiter(limit)
	r := gin.New()
	r.Use(rl.GinMiddleware())
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	return r
}

// sendRequests fires n requests from the given IP and returns all status codes.
// RemoteAddr is set directly so Gin's ClientIP() resolves to the intended IP.
func sendRequests(r *gin.Engine, ip string, n int) []int {
	codes := make([]int, n)
	for i := 0; i < n; i++ {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/ping", nil)
		req.RemoteAddr = ip + ":12345"
		r.ServeHTTP(w, req)
		codes[i] = w.Code
	}
	return codes
}

// ─── Unit Tests ───────────────────────────────────────────────────────────────

// TestRateLimiter_First100RequestsSucceed verifies that exactly 100 requests pass.
func TestRateLimiter_First100RequestsSucceed(t *testing.T) {
	r := newRateLimiterRouter(100)
	codes := sendRequests(r, "10.0.0.1", 100)
	for i, code := range codes {
		if code != http.StatusOK {
			t.Errorf("request %d: expected 200, got %d", i+1, code)
		}
	}
}

// TestRateLimiter_101stRequestRejected verifies that the 101st request returns 429.
func TestRateLimiter_101stRequestRejected(t *testing.T) {
	r := newRateLimiterRouter(100)
	// exhaust the limit
	sendRequests(r, "10.0.0.2", 100)
	// 101st request
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/ping", nil)
	req.RemoteAddr = "10.0.0.2:12345"
	r.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests {
		t.Errorf("expected 429 on 101st request, got %d", w.Code)
	}
}

// TestRateLimiter_DifferentIPsAreIndependent verifies that two IPs have separate limits.
func TestRateLimiter_DifferentIPsAreIndependent(t *testing.T) {
	r := newRateLimiterRouter(100)
	// exhaust limit for IP A
	sendRequests(r, "192.168.1.1", 100)
	// IP B should still be allowed
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/ping", nil)
	req.RemoteAddr = "192.168.1.2:12345"
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200 for a different IP, got %d", w.Code)
	}
}

// ─── Property-Based Tests ─────────────────────────────────────────────────────

// Feature: ai-education-platform, Property 8: No IP address can exceed 100 requests per minute; the 101st request always receives a 429 response
// Validates: Requirements 12.3
func TestProperty8_RateLimiter101stRequestAlways429(t *testing.T) {
	params := gopter.DefaultTestParameters()
	params.MinSuccessfulTests = 20

	properties := gopter.NewProperties(params)

	// Property: for any offset in [1,50], sending 100+offset requests from the same IP
	// means the 101st request (index 100) always returns 429.
	properties.Property("101st request from same IP always returns 429", prop.ForAll(
		func(offset int) bool {
			// Each iteration gets a fresh router (fresh in-memory state).
			r := newRateLimiterRouter(100)
			ip := "203.0.113.1"
			total := 100 + offset

			codes := sendRequests(r, ip, total)

			// First 100 must all be 200.
			for i := 0; i < 100; i++ {
				if codes[i] != http.StatusOK {
					return false
				}
			}

			// Request at index 100 (the 101st) must be 429.
			if codes[100] != http.StatusTooManyRequests {
				return false
			}

			return true
		},
		gen.IntRange(1, 50),
	))

	properties.TestingRun(t)
}
