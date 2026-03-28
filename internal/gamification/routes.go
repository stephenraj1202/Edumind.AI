package gamification

import (
	"ai-education-platform/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes mounts the gamification endpoints under /gamification with JWT auth.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtSecret string) {
	g := rg.Group("/gamification")
	g.Use(middleware.JWTAuth(jwtSecret))
	{
		g.POST("/xp/award", h.AwardXP)
		g.GET("/leaderboard", h.GetLeaderboard)
		g.GET("/badges", h.GetBadges)
		g.GET("/daily-goal", h.GetDailyGoal)
	}
}
