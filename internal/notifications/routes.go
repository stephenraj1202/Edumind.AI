package notifications

import (
	"ai-education-platform/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes mounts the notification endpoints under /notifications with JWT auth.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtSecret string) {
	notifs := rg.Group("/notifications")
	notifs.Use(middleware.JWTAuth(jwtSecret))
	{
		notifs.GET("", h.GetNotifications)
		notifs.PUT("/:id/read", h.MarkRead)
	}
}
