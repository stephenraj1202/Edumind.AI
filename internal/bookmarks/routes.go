package bookmarks

import (
	"ai-education-platform/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes mounts the bookmark and notes endpoints with JWT auth.
// All routes are JWT-protected (Requirement 12.6).
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtSecret string) {
	protected := rg.Group("")
	protected.Use(middleware.JWTAuth(jwtSecret))
	{
		protected.POST("/bookmarks", h.CreateBookmark)
		protected.GET("/bookmarks/revision/:chapterId", h.GetRevisionSheet)
		protected.POST("/notes", h.CreateNote)
		protected.PUT("/notes/:id", h.UpdateNote)
		protected.DELETE("/notes/:id", h.DeleteNote)
		protected.GET("/notes/search", h.SearchByTag)
	}
}
