package analytics

import (
	"ai-education-platform/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes mounts the analytics endpoints under /analytics with JWT auth.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtSecret string) {
	analytics := rg.Group("/analytics")
	analytics.Use(middleware.JWTAuth(jwtSecret))
	{
		analytics.POST("/activity", h.RecordActivity)
		analytics.GET("/dashboard", h.GetDashboard)
		analytics.GET("/weak-areas", h.GetWeakAreas)
		analytics.GET("/trends", h.GetTrends)
	}
}
