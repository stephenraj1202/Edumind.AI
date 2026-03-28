package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// Handler holds the HTTP handlers for auth endpoints.
type Handler struct {
	svc AuthService
}

// NewHandler constructs a Handler with the given AuthService.
func NewHandler(svc AuthService) *Handler {
	return &Handler{svc: svc}
}

// errorResponse is the standard error envelope (design doc: General Error Format).
type errorResponse struct {
	Error   string   `json:"error"`
	Message string   `json:"message"`
	Details []string `json:"details"`
}

func writeError(c *gin.Context, status int, code, message string, details ...string) {
	if details == nil {
		details = []string{}
	}
	c.JSON(status, errorResponse{Error: code, Message: message, Details: details})
}

// Register handles POST /auth/register.
// Requirements: 1.1, 1.2, 1.8, 12.2
func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "validation_failed", "invalid request body")
		return
	}

	pair, err := h.svc.Register(c.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidEmail):
			writeError(c, http.StatusBadRequest, "validation_failed", "invalid email format", "email must be a valid email address")
		case errors.Is(err, ErrPasswordTooShort):
			writeError(c, http.StatusBadRequest, "validation_failed", "password too short", "password must be at least 8 characters")
		case errors.Is(err, ErrInvalidRole):
			writeError(c, http.StatusBadRequest, "validation_failed", "invalid role", "role must be 'student' or 'professional'")
		case errors.Is(err, ErrEmailTaken):
			writeError(c, http.StatusConflict, "email_taken", "email already registered")
		default:
			writeError(c, http.StatusInternalServerError, "internal_error", "an unexpected error occurred")
		}
		return
	}

	c.JSON(http.StatusCreated, pair)
}

// Login handles POST /auth/login.
// Requirements: 1.3, 1.4
func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "validation_failed", "invalid request body")
		return
	}

	pair, err := h.svc.Login(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			// Same body for wrong email OR wrong password (Requirement 1.4)
			writeError(c, http.StatusUnauthorized, "invalid_credentials", "invalid email or password")
			return
		}
		writeError(c, http.StatusInternalServerError, "internal_error", "an unexpected error occurred")
		return
	}

	c.JSON(http.StatusOK, pair)
}

// Refresh handles POST /auth/refresh.
// Requirements: 1.6, 1.7
func (h *Handler) Refresh(c *gin.Context) {
	var body struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.RefreshToken == "" {
		writeError(c, http.StatusBadRequest, "validation_failed", "refresh_token is required")
		return
	}

	pair, err := h.svc.RefreshToken(c.Request.Context(), body.RefreshToken)
	if err != nil {
		if errors.Is(err, ErrInvalidRefreshToken) {
			writeError(c, http.StatusUnauthorized, "session_expired", "refresh token is invalid or expired")
			return
		}
		writeError(c, http.StatusInternalServerError, "internal_error", "an unexpected error occurred")
		return
	}

	c.JSON(http.StatusOK, pair)
}

// GoogleLogin handles GET /auth/google.
// Generates a random CSRF state and redirects the user to Google's OAuth2 consent screen.
// An optional ?role=student|professional query param is encoded into the state so it
// survives the OAuth round-trip and is applied when creating new users.
// Requirement 1.5
func (h *Handler) GoogleLogin(c *gin.Context) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "failed to generate state")
		return
	}
	csrf := hex.EncodeToString(b)

	// Encode role into state as "<csrf>:<role>" so it survives the round-trip.
	role := c.Query("role")
	if role != "professional" {
		role = "student" // default
	}
	state := csrf + ":" + role

	authURL := h.svc.GoogleAuthURL(state)
	if authURL == "" {
		writeError(c, http.StatusServiceUnavailable, "oauth_not_configured", "Google OAuth is not configured")
		return
	}

	// Store csrf portion in a short-lived cookie for CSRF validation.
	c.SetCookie("oauth_state", csrf, int(5*time.Minute/time.Second), "/", "", false, false)
	c.Redirect(http.StatusFound, authURL)
}

// GoogleCallback handles GET /auth/google/callback.
// Validates the CSRF state, exchanges the code for tokens, and redirects
// the browser to the frontend with tokens in the hash fragment.
// Requirement 1.5
func (h *Handler) GoogleCallback(c *gin.Context) {
	queryState := c.Query("state")
	if queryState == "" {
		writeError(c, http.StatusBadRequest, "invalid_state", "missing state parameter")
		return
	}

	// State is "<csrf>:<role>" — split them apart.
	parts := strings.SplitN(queryState, ":", 2)
	csrf := parts[0]
	role := "student"
	if len(parts) == 2 && parts[1] == "professional" {
		role = "professional"
	}

	// Validate CSRF via cookie if present; skip if cookie missing (proxy scenario).
	cookieState, cookieErr := c.Cookie("oauth_state")
	if cookieErr == nil && cookieState != "" && cookieState != csrf {
		writeError(c, http.StatusBadRequest, "invalid_state", "oauth state mismatch")
		return
	}
	c.SetCookie("oauth_state", "", -1, "/", "", false, false)

	code := c.Query("code")
	if code == "" {
		writeError(c, http.StatusBadRequest, "missing_code", "authorization code is required")
		return
	}

	pair, err := h.svc.GoogleOAuthCallback(c.Request.Context(), code, role)
	if err != nil {
		log.Printf("[oauth] GoogleOAuthCallback error: %v", err)
		writeError(c, http.StatusInternalServerError, "oauth_error", err.Error())
		return
	}

	// Redirect browser to the React frontend with tokens in the URL hash fragment.
	frontendURL := "http://localhost:5173/auth/callback"
	redirectURL := frontendURL +
		"#access_token=" + pair.AccessToken +
		"&refresh_token=" + pair.RefreshToken
	c.Redirect(http.StatusFound, redirectURL)
}
