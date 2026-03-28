package mocktest

import (
	"ai-education-platform/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes mounts the mock test endpoints under /tests with JWT auth.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtSecret string) {
	auth := middleware.JWTAuth(jwtSecret)
	rg.GET("/tests", auth, h.ListTests)
	rg.POST("/tests", auth, h.CreateTest)
	rg.POST("/tests/start", auth, h.StartTest)
	rg.POST("/tests/submit", auth, h.SubmitTest)
	rg.GET("/tests/result/:id", auth, h.GetResult)
}
