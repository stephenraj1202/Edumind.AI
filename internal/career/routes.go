package career

import (
	"ai-education-platform/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes mounts the career endpoints under /career with JWT auth.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtSecret string) {
	career := rg.Group("/career")
	career.Use(middleware.JWTAuth(jwtSecret))
	{
		career.GET("/questions/daily", h.GetDailyQuestions)
		career.POST("/resume/analyze", h.AnalyzeResume)
		career.POST("/roadmap", h.GenerateRoadmap)
		career.POST("/skillgap", h.SkillGapAnalysis)
		career.GET("/company/:id/prep", h.GetCompanyPrep)
		career.GET("/salary", h.GetSalaryInsights)
	}
}
