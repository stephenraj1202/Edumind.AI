package chat

import (
	"errors"
	"net/http"

	"ai-education-platform/internal/middleware"

	"github.com/gin-gonic/gin"
)

// Handler holds HTTP handlers for chat endpoints.
type Handler struct {
	svc ChatService
}

// NewHandler constructs a chat Handler.
func NewHandler(svc ChatService) *Handler {
	return &Handler{svc: svc}
}

// SendMessage handles POST /chat/message.
// Body:    {"session_id": 0, "content": "explain recursion"}
// Returns: {"session_id": 123, "message": {"role": "assistant", "content": "..."}}
// Requirements: 4.1, 4.4, 4.5
func (h *Handler) SendMessage(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized", "message": "missing user identity", "details": []any{},
		})
		return
	}

	var body struct {
		SessionID uint   `json:"session_id"`
		Content   string `json:"content" binding:"required"`
		Language  string `json:"language"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "validation_failed", "message": "content is required", "details": []any{},
		})
		return
	}

	// Default language to "en" if not provided (Requirement 4.2)
	if body.Language == "" {
		body.Language = "en"
	}

	assistantMsg, sessionID, err := h.svc.SendMessage(c.Request.Context(), userID, body.SessionID, body.Content, body.Language)
	if err != nil {
		switch {
		case errors.Is(err, ErrSessionNotFound):
			c.JSON(http.StatusNotFound, gin.H{
				"error": "not_found", "message": "session not found", "details": []any{},
			})
		case errors.Is(err, ErrUnauthorized):
			c.JSON(http.StatusForbidden, gin.H{
				"error": "forbidden", "message": "session does not belong to you", "details": []any{},
			})
		case errors.Is(err, ErrSessionEnded):
			c.JSON(http.StatusConflict, gin.H{
				"error": "session_ended", "message": "session has already ended", "details": []any{},
			})
		case errors.Is(err, ErrAIUnavailable):
			// Requirement 4.6: user-friendly error with retry flag
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error":   "ai_unavailable",
				"message": "AI tutor is temporarily unavailable. Please try again.",
				"retry":   true,
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal_error", "message": err.Error(), "details": []any{},
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"session_id": sessionID,
		"message": gin.H{
			"role":    assistantMsg.Role,
			"content": assistantMsg.Content,
		},
	})
}

// EndSession handles POST /chat/end.
// Body:    {"session_id": 123}
// Returns: {"status": "ok"}
// Requirement: 4.3
func (h *Handler) EndSession(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized", "message": "missing user identity", "details": []any{},
		})
		return
	}

	var body struct {
		SessionID uint `json:"session_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "validation_failed", "message": "session_id is required", "details": []any{},
		})
		return
	}

	if err := h.svc.EndSession(c.Request.Context(), userID, body.SessionID); err != nil {
		switch {
		case errors.Is(err, ErrSessionNotFound):
			c.JSON(http.StatusNotFound, gin.H{
				"error": "not_found", "message": "session not found", "details": []any{},
			})
		case errors.Is(err, ErrUnauthorized):
			c.JSON(http.StatusForbidden, gin.H{
				"error": "forbidden", "message": "session does not belong to you", "details": []any{},
			})
		case errors.Is(err, ErrSessionEnded):
			c.JSON(http.StatusConflict, gin.H{
				"error": "session_ended", "message": "session has already ended", "details": []any{},
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal_error", "message": err.Error(), "details": []any{},
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
