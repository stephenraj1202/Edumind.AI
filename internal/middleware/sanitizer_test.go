// Package middleware_test contains unit and property-based tests for the input sanitizer middleware.
// Feature: ai-education-platform
// Validates: Requirements 12.5
package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ai-education-platform/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// newSanitizerRouter builds a minimal Gin router with InputSanitizer applied globally.
func newSanitizerRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.InputSanitizer())
	r.POST("/data", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
	r.PUT("/data", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
	r.PATCH("/data", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
	r.GET("/search", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
	return r
}

// ─── Unit Tests ───────────────────────────────────────────────────────────────

func TestSanitizer_CleanBodyAllowed(t *testing.T) {
	r := newSanitizerRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/data", strings.NewReader(`{"name":"Alice","age":30}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200 for clean body, got %d: %s", w.Code, w.Body.String())
	}
}

func TestSanitizer_SQLInjectionInBodyRejected(t *testing.T) {
	payloads := []string{
		`{"name":"' OR '1'='1"}`,
		`{"query":"SELECT * FROM users"}`,
		`{"cmd":"DROP TABLE users; --"}`,
		`{"x":"1; DELETE FROM sessions"}`,
		`{"x":"UNION SELECT password FROM users"}`,
	}
	r := newSanitizerRouter()
	for _, p := range payloads {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/data", strings.NewReader(p))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("expected 400 for SQL injection payload %q, got %d", p, w.Code)
		}
	}
}

func TestSanitizer_XSSInBodyRejected(t *testing.T) {
	payloads := []string{
		`{"bio":"<script>alert(1)</script>"}`,
		`{"url":"javascript:alert(1)"}`,
		`{"html":"<iframe src='evil.com'></iframe>"}`,
		`{"content":"<object data='x'></object>"}`,
		`{"x":"<embed src='x'>"}`,
		`{"x":"<img onload=alert(1)>"}`,
	}
	r := newSanitizerRouter()
	for _, p := range payloads {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/data", strings.NewReader(p))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("expected 400 for XSS payload %q, got %d", p, w.Code)
		}
	}
}

func TestSanitizer_SQLInjectionInQueryParamRejected(t *testing.T) {
	r := newSanitizerRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, `/search?q=SELECT+*+FROM+users`, nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for SQL injection in query param, got %d", w.Code)
	}
}

func TestSanitizer_XSSInQueryParamRejected(t *testing.T) {
	r := newSanitizerRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, `/search?q=%3Cscript%3Ealert(1)%3C/script%3E`, nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for XSS in query param, got %d", w.Code)
	}
}

func TestSanitizer_PUTAndPATCHAlsoInspected(t *testing.T) {
	r := newSanitizerRouter()
	for _, method := range []string{http.MethodPut, http.MethodPatch} {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(method, "/data", strings.NewReader(`{"x":"<script>bad</script>"}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("expected 400 for XSS in %s body, got %d", method, w.Code)
		}
	}
}

func TestSanitizer_BodyRestoredForDownstreamHandler(t *testing.T) {
	// A clean body must reach the downstream handler intact (body is restored after read).
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.InputSanitizer())
	r.POST("/echo", func(c *gin.Context) {
		var m map[string]string
		if err := c.ShouldBindJSON(&m); err != nil {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, m)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/echo", strings.NewReader(`{"hello":"world"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "world") {
		t.Errorf("expected body to contain 'world', got: %s", w.Body.String())
	}
}

// ─── Property-Based Tests ─────────────────────────────────────────────────────

// Property: Any POST body containing a known SQL injection keyword always returns 400.
// Validates: Requirements 12.5
func TestProperty_SQLInjectionAlwaysRejected(t *testing.T) {
	params := gopter.DefaultTestParameters()
	params.MinSuccessfulTests = 20

	properties := gopter.NewProperties(params)

	sqlKeywords := []interface{}{"SELECT", "INSERT", "UPDATE", "DELETE", "DROP", "UNION", "EXEC", "--", "'"}
	properties.Property("body with SQL injection keyword always returns 400", prop.ForAll(
		func(prefix, suffix, keyword string) bool {
			// Wrap keyword with spaces so word boundaries are respected by the regex.
			body := prefix + " " + keyword + " " + suffix
			r := newSanitizerRouter()
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodPost, "/data", strings.NewReader(body))
			r.ServeHTTP(w, req)
			return w.Code == http.StatusBadRequest
		},
		gen.AlphaString(),
		gen.AlphaString(),
		gen.OneConstOf(sqlKeywords...),
	))

	properties.TestingRun(t)
}

// Property: Any POST body containing a known XSS pattern always returns 400.
// Validates: Requirements 12.5
func TestProperty_XSSAlwaysRejected(t *testing.T) {
	params := gopter.DefaultTestParameters()
	params.MinSuccessfulTests = 20

	properties := gopter.NewProperties(params)

	xssPatterns := []interface{}{"<script", "javascript:", "<iframe", "<object", "<embed", "onload=", "onclick="}

	properties.Property("body with XSS pattern always returns 400", prop.ForAll(
		func(prefix, suffix, pattern string) bool {
			body := prefix + pattern + suffix
			r := newSanitizerRouter()
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodPost, "/data", strings.NewReader(body))
			r.ServeHTTP(w, req)
			return w.Code == http.StatusBadRequest
		},
		gen.AlphaString(),
		gen.AlphaString(),
		gen.OneConstOf(xssPatterns...),
	))

	properties.TestingRun(t)
}

// Property: A clean alphanumeric body never triggers the sanitizer (always returns 200).
// Validates: Requirements 12.5
func TestProperty_CleanInputNeverRejected(t *testing.T) {
	params := gopter.DefaultTestParameters()
	params.MinSuccessfulTests = 20

	properties := gopter.NewProperties(params)

	properties.Property("clean alphanumeric body always passes through", prop.ForAll(
		func(body string) bool {
			r := newSanitizerRouter()
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodPost, "/data", strings.NewReader(body))
			r.ServeHTTP(w, req)
			return w.Code == http.StatusOK
		},
		// Generate only alphanumeric + space strings — guaranteed no SQL/XSS patterns
		gen.RegexMatch(`[a-zA-Z0-9 ]{1,50}`),
	))

	properties.TestingRun(t)
}
