package notifications

import (
	"net/http"
	"strconv"

	"ai-education-platform/internal/middleware"

	"github.com/gin-gonic/gin"
)

// Handler holds HTTP handlers for notification endpoints.
type Handler struct {
	svc NotificationService
}

// NewHandler constructs a notifications Handler.
func NewHandler(svc NotificationService) *Handler {
	return &Handler{svc: svc}
}

// GetNotifications handles GET /notifications.
// Returns all unread notifications for the authenticated user.
func (h *Handler) GetNotifications(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "missing user identity",
			"details": []any{},
		})
		return
	}

	notifications, err := h.svc.GetNotifications(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": err.Error(),
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"notifications": notifications})
}

// MarkRead handles PUT /notifications/:id/read.
// Marks the specified notification as read for the authenticated user.
func (h *Handler) MarkRead(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "missing user identity",
			"details": []any{},
		})
		return
	}

	idParam := c.Param("id")
	notificationID, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation_failed",
			"message": "invalid notification id",
			"details": []any{},
		})
		return
	}

	if err := h.svc.MarkRead(c.Request.Context(), uint(notificationID), userID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "not_found",
			"message": err.Error(),
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "notification marked as read"})
}
