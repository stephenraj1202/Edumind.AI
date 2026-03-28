package spoken

import (
	"ai-education-platform/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes mounts the spoken English endpoints under /spoken with JWT auth.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtSecret string) {
	spoken := rg.Group("/spoken")
	spoken.Use(middleware.JWTAuth(jwtSecret))
	{
		spoken.POST("/submit", h.SubmitAudio)
	}
}
