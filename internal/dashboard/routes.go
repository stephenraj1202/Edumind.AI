package dashboard

import (
	"ai-education-platform/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes wires dashboard endpoints onto the provided router group.
// Both routes are protected by JWT authentication and role enforcement.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtSecret string) {
	rg.GET("/dashboard/student",
		middleware.JWTAuth(jwtSecret),
		middleware.RequireRole("student"),
		h.StudentDashboard,
	)
	rg.GET("/dashboard/professional",
		middleware.JWTAuth(jwtSecret),
		middleware.RequireRole("professional"),
		h.ProfessionalDashboard,
	)
}
