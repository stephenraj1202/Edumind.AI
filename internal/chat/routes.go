package chat

import (
	"ai-education-platform/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes mounts the chat endpoints under /chat with JWT auth.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtSecret string) {
	chat := rg.Group("/chat")
	chat.Use(middleware.JWTAuth(jwtSecret))
	{
		chat.POST("/message", h.SendMessage)
		chat.POST("/end", h.EndSession)
	}
}
