// Package middleware_test contains unit and property-based tests for JWT middleware.
// Feature: ai-education-platform, Property 36: Expired or malformed JWT is rejected with 401
// Validates: Requirements 2.4, 12.6
package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"ai-education-platform/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

const testSecret = "test-jwt-secret-for-middleware"

// signToken creates a signed JWT with the given claims and secret.
func signToken(t *testing.T, claims *middleware.Claims, secret string) string {
	t.Helper()
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("failed to sign token: %v", err)
	}
	return tok
}

// newRouter builds a minimal Gin router with JWTAuth applied to a protected route.
func newRouter(secret string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	protected := r.Group("/api")
	protected.Use(middleware.JWTAuth(secret))
	protected.GET("/me", func(c *gin.Context) {
		uid, _ := middleware.GetUserID(c)
		role, _ := middleware.GetRole(c)
		c.JSON(http.StatusOK, gin.H{"user_id": uid, "role": role})
	})
	return r
}

// newRouterWithRole builds a router that also enforces a role guard.
func newRouterWithRole(secret, requiredRole string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	protected := r.Group("/api")
	protected.Use(middleware.JWTAuth(secret))
	protected.Use(middleware.RequireRole(requiredRole))
	protected.GET("/resource", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	return r
}

// ─── Unit Tests ───────────────────────────────────────────────────────────────

// TestJWTAuth_ValidToken verifies that a valid token passes through and sets context values.
func TestJWTAuth_ValidToken(t *testing.T) {
	claims := &middleware.Claims{
		UserID: 42,
		Role:   "student",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	tok := signToken(t, claims, testSecret)

	r := newRouter(testSecret)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/me", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

// TestJWTAuth_MissingHeader verifies that a missing Authorization header returns 401.
func TestJWTAuth_MissingHeader(t *testing.T) {
	r := newRouter(testSecret)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/me", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

// TestJWTAuth_MalformedToken verifies that a garbage token string returns 401.
func TestJWTAuth_MalformedToken(t *testing.T) {
	r := newRouter(testSecret)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/me", nil)
	req.Header.Set("Authorization", "Bearer not.a.valid.jwt")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

// TestJWTAuth_ExpiredToken verifies that an expired token returns 401.
func TestJWTAuth_ExpiredToken(t *testing.T) {
	claims := &middleware.Claims{
		UserID: 1,
		Role:   "student",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)), // already expired
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
		},
	}
	tok := signToken(t, claims, testSecret)

	r := newRouter(testSecret)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/me", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

// TestJWTAuth_WrongSecret verifies that a token signed with a different secret returns 401.
func TestJWTAuth_WrongSecret(t *testing.T) {
	claims := &middleware.Claims{
		UserID: 1,
		Role:   "student",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
		},
	}
	tok := signToken(t, claims, "wrong-secret")

	r := newRouter(testSecret)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/me", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

// TestRequireRole_CorrectRole verifies that a user with the correct role passes the guard.
func TestRequireRole_CorrectRole(t *testing.T) {
	claims := &middleware.Claims{
		UserID: 7,
		Role:   "professional",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
		},
	}
	tok := signToken(t, claims, testSecret)

	r := newRouterWithRole(testSecret, "professional")
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/resource", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

// TestRequireRole_WrongRole verifies that a user with the wrong role receives 403.
func TestRequireRole_WrongRole(t *testing.T) {
	claims := &middleware.Claims{
		UserID: 5,
		Role:   "student",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
		},
	}
	tok := signToken(t, claims, testSecret)

	r := newRouterWithRole(testSecret, "professional")
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/resource", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d: %s", w.Code, w.Body.String())
	}
}

// TestGetUserID_AndGetRole verifies the helper functions return correct values.
func TestGetUserID_AndGetRole(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.JWTAuth(testSecret))
	r.GET("/check", func(c *gin.Context) {
		uid, ok := middleware.GetUserID(c)
		if !ok || uid != 99 {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "bad userID"})
			return
		}
		role, ok := middleware.GetRole(c)
		if !ok || role != "student" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "bad role"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	claims := &middleware.Claims{
		UserID: 99,
		Role:   "student",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
		},
	}
	tok := signToken(t, claims, testSecret)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/check", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

// ─── Property-Based Tests ─────────────────────────────────────────────────────

// Feature: ai-education-platform, Property 36: Expired or malformed JWT is rejected with 401
// Validates: Requirements 12.6
func TestProperty36_ExpiredOrMalformedJWTRejectedWith401(t *testing.T) {
	params := gopter.DefaultTestParameters()
	params.MinSuccessfulTests = 20

	properties := gopter.NewProperties(params)

	// Sub-property A: Any random string used as a Bearer token must return 401.
	properties.Property("random token string always returns 401", prop.ForAll(
		func(tokenStr string) bool {
			r := newRouter(testSecret)
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodGet, "/api/me", nil)
			req.Header.Set("Authorization", "Bearer "+tokenStr)
			r.ServeHTTP(w, req)
			return w.Code == http.StatusUnauthorized
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 }),
	))

	// Sub-property B: A token signed with a wrong secret always returns 401.
	properties.Property("token signed with wrong secret always returns 401", prop.ForAll(
		func(wrongSecret string, userID uint, role string) bool {
			if wrongSecret == testSecret {
				return true // skip — same secret would be valid
			}
			validRole := "student"
			if role == "professional" {
				validRole = "professional"
			}
			claims := &middleware.Claims{
				UserID: userID,
				Role:   validRole,
				RegisteredClaims: jwt.RegisteredClaims{
					ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
				},
			}
			tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(wrongSecret))
			if err != nil {
				return true // skip generation errors
			}

			r := newRouter(testSecret)
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodGet, "/api/me", nil)
			req.Header.Set("Authorization", "Bearer "+tok)
			r.ServeHTTP(w, req)
			return w.Code == http.StatusUnauthorized
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) >= 8 && s != testSecret }),
		gen.UInt().Map(func(n uint) uint { return n%10000 + 1 }),
		gen.OneConstOf("student", "professional"),
	))

	properties.TestingRun(t)
}

// Feature: ai-education-platform, Property 8: Cross-role route access is forbidden
// Validates: Requirements 2.4
func TestProperty8_CrossRoleAccessForbidden(t *testing.T) {
	params := gopter.DefaultTestParameters()
	params.MinSuccessfulTests = 20

	properties := gopter.NewProperties(params)

	properties.Property("user with wrong role always receives 403", prop.ForAll(
		func(userID uint, userRole, requiredRole string) bool {
			if userRole == requiredRole {
				return true // skip — same role would be allowed
			}

			claims := &middleware.Claims{
				UserID: userID,
				Role:   userRole,
				RegisteredClaims: jwt.RegisteredClaims{
					ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
				},
			}
			tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testSecret))
			if err != nil {
				return true
			}

			r := newRouterWithRole(testSecret, requiredRole)
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodGet, "/api/resource", nil)
			req.Header.Set("Authorization", "Bearer "+tok)
			r.ServeHTTP(w, req)
			return w.Code == http.StatusForbidden
		},
		gen.UInt().Map(func(n uint) uint { return n%10000 + 1 }),
		gen.OneConstOf("student", "professional"),
		gen.OneConstOf("professional", "student"),
	))

	properties.TestingRun(t)
}
