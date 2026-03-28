package middleware

import (
	"bytes"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

// sqlInjectionPattern matches common SQL injection sequences.
// Note: standalone double-quotes are intentionally excluded because they appear
// in every valid JSON body. The dangerous patterns are SQL keywords and the
// classic single-quote / comment sequences used in injection attacks.
var sqlInjectionPattern = regexp.MustCompile(
	`(?i)(--|'|` +
		`\b(SELECT|INSERT|UPDATE|DELETE|DROP|CREATE|ALTER|EXEC|UNION|SCRIPT)\b)`,
)

// xssPattern matches common XSS payloads.
var xssPattern = regexp.MustCompile(
	`(?i)(<\s*script|javascript:|on\w+\s*=|<\s*iframe|<\s*object|<\s*embed)`,
)

// containsMaliciousInput returns true if the string contains SQL injection
// or XSS patterns that should be rejected at the API boundary (Requirement 12.5).
func containsMaliciousInput(s string) bool {
	return sqlInjectionPattern.MatchString(s) || xssPattern.MatchString(s)
}

// InputSanitizer returns a Gin middleware that inspects the raw request body
// for SQL injection and XSS payloads and rejects the request with 400 if found.
// This runs before any handler so that no unsanitized input reaches business logic.
func InputSanitizer() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only inspect bodies for mutating methods
		if c.Request.Method == http.MethodPost ||
			c.Request.Method == http.MethodPut ||
			c.Request.Method == http.MethodPatch {

			if c.Request.Body != nil {
				bodyBytes, err := io.ReadAll(c.Request.Body)
				if err == nil {
					body := string(bodyBytes)
					if containsMaliciousInput(body) {
						c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
							"error":   "invalid_input",
							"message": "request contains disallowed content",
						})
						return
					}
					// Restore body for downstream handlers
					c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
				}
			}
		}

		// Inspect query parameters
		for _, values := range c.Request.URL.Query() {
			for _, v := range values {
				if containsMaliciousInput(strings.TrimSpace(v)) {
					c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
						"error":   "invalid_input",
						"message": "query parameter contains disallowed content",
					})
					return
				}
			}
		}

		c.Next()
	}
}
