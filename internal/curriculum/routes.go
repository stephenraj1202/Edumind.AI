package curriculum

import (
	"ai-education-platform/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes wires curriculum endpoints onto the provided router group.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtSecret string) {
	auth := middleware.JWTAuth(jwtSecret)
	rg.GET("/curriculum/chapters", auth, h.ListChapters)
	rg.GET("/curriculum/chapter/:id", auth, h.GetChapter)
	rg.POST("/curriculum/chapter/:id/complete", auth, h.CompleteChapter)
	rg.POST("/curriculum/chapter/:id/next-question", auth, h.NextQuestion)
	rg.GET("/curriculum/chapter/:id/notes", auth, h.GetRevisionNotes)
}
