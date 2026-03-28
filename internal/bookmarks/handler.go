package bookmarks

import (
	"net/http"
	"strconv"

	"ai-education-platform/internal/middleware"

	"github.com/gin-gonic/gin"
)

// Handler holds HTTP handlers for bookmark and notes endpoints.
type Handler struct {
	svc BookmarkService
}

// NewHandler constructs a bookmarks Handler.
func NewHandler(svc BookmarkService) *Handler {
	return &Handler{svc: svc}
}

// CreateBookmark handles POST /bookmarks.
// Body:    {"content_type": "chapter|question|lesson", "content_id": "..."}
// Returns: the created bookmark with timestamp. Requirement 8.1
func (h *Handler) CreateBookmark(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "missing user identity",
			"details": []any{},
		})
		return
	}

	var body struct {
		ContentType string `json:"content_type" binding:"required"`
		ContentID   string `json:"content_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation_failed",
			"message": "content_type and content_id are required",
			"details": []any{},
		})
		return
	}

	bookmark, err := h.svc.CreateBookmark(c.Request.Context(), userID, body.ContentType, body.ContentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": err.Error(),
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":           bookmark.ID,
		"user_id":      bookmark.UserID,
		"content_type": bookmark.ContentType,
		"content_id":   bookmark.ContentID,
		"created_at":   bookmark.CreatedAt,
	})
}

// CreateNote handles POST /notes.
// Body:    {"chapter_id": "...", "body": "...", "tags": ["..."]}
// Returns: the created note. Requirement 8.2
func (h *Handler) CreateNote(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "missing user identity",
			"details": []any{},
		})
		return
	}

	var body struct {
		ChapterID string   `json:"chapter_id"`
		Body      string   `json:"body" binding:"required"`
		Tags      []string `json:"tags"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation_failed",
			"message": "body is required",
			"details": []any{},
		})
		return
	}

	note, err := h.svc.CreateNote(c.Request.Context(), userID, body.ChapterID, body.Body, body.Tags)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": err.Error(),
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":         note.ID,
		"user_id":    note.UserID,
		"chapter_id": note.ChapterID,
		"body":       note.Body,
		"tags":       note.Tags,
		"created_at": note.CreatedAt,
		"updated_at": note.UpdatedAt,
	})
}

// UpdateNote handles PUT /notes/:id.
// Body:    {"body": "...", "tags": ["..."]}
// Returns: the updated note. Requirement 8.2
func (h *Handler) UpdateNote(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "missing user identity",
			"details": []any{},
		})
		return
	}

	noteIDStr := c.Param("id")
	noteID64, err := strconv.ParseUint(noteIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation_failed",
			"message": "invalid note id",
			"details": []any{},
		})
		return
	}

	var body struct {
		Body string   `json:"body" binding:"required"`
		Tags []string `json:"tags"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation_failed",
			"message": "body is required",
			"details": []any{},
		})
		return
	}

	note, err := h.svc.UpdateNote(c.Request.Context(), uint(noteID64), userID, body.Body, body.Tags)
	if err != nil {
		if err.Error() == "bookmarks: note not found" {
			c.JSON(http.StatusNotFound, gin.H{
				"error":   "not_found",
				"message": "note not found",
				"details": []any{},
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": err.Error(),
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":         note.ID,
		"user_id":    note.UserID,
		"chapter_id": note.ChapterID,
		"body":       note.Body,
		"tags":       note.Tags,
		"created_at": note.CreatedAt,
		"updated_at": note.UpdatedAt,
	})
}

// DeleteNote handles DELETE /notes/:id.
// Returns 204 No Content on success. Requirement 8.2
func (h *Handler) DeleteNote(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "missing user identity",
			"details": []any{},
		})
		return
	}

	noteIDStr := c.Param("id")
	noteID64, err := strconv.ParseUint(noteIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation_failed",
			"message": "invalid note id",
			"details": []any{},
		})
		return
	}

	if err := h.svc.DeleteNote(c.Request.Context(), uint(noteID64), userID); err != nil {
		if err.Error() == "bookmarks: note not found" {
			c.JSON(http.StatusNotFound, gin.H{
				"error":   "not_found",
				"message": "note not found",
				"details": []any{},
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": err.Error(),
			"details": []any{},
		})
		return
	}

	c.Status(http.StatusNoContent)
}

// GetRevisionSheet handles GET /bookmarks/revision/:chapterId.
// Returns all bookmarks and notes for the chapter as a structured view. Requirement 8.3
func (h *Handler) GetRevisionSheet(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "missing user identity",
			"details": []any{},
		})
		return
	}

	chapterID := c.Param("chapterId")
	if chapterID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation_failed",
			"message": "chapterId is required",
			"details": []any{},
		})
		return
	}

	sheet, err := h.svc.GetRevisionSheet(c.Request.Context(), userID, chapterID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": err.Error(),
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, sheet)
}

// SearchByTag handles GET /notes/search?tag=.
// Returns notes and bookmarks matching the tag within 2 seconds. Requirement 8.4
func (h *Handler) SearchByTag(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "missing user identity",
			"details": []any{},
		})
		return
	}

	tag := c.Query("tag")
	if tag == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation_failed",
			"message": "tag query parameter is required",
			"details": []any{},
		})
		return
	}

	result, err := h.svc.SearchByTag(c.Request.Context(), userID, tag)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": err.Error(),
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, result)
}
