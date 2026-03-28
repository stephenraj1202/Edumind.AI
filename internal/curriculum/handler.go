package curriculum

import (
	"fmt"
	"log"
	"net/http"

	"ai-education-platform/internal/ai"
	"ai-education-platform/internal/middleware"

	"github.com/gin-gonic/gin"
)

// Handler holds dependencies for curriculum HTTP endpoints.
type Handler struct {
	svc CurriculumService
	ai  *ai.AIEngine
}

// NewHandler creates a new curriculum Handler.
func NewHandler(svc CurriculumService, aiEngine *ai.AIEngine) *Handler {
	return &Handler{svc: svc, ai: aiEngine}
}

// GetChapter handles GET /curriculum/chapter/:id
// Returns lesson content, AI explanation, and practice questions.
// Accepts optional ?difficulty= query param (defaults to "medium").
func (h *Handler) GetChapter(c *gin.Context) {
	chapterID := c.Param("id")

	diffParam := c.DefaultQuery("difficulty", "medium")
	difficulty := Difficulty(diffParam)
	switch difficulty {
	case DifficultyEasy, DifficultyMedium, DifficultyHard:
		// valid
	default:
		difficulty = DifficultyMedium
	}

	chapter, err := h.svc.GetChapter(c.Request.Context(), "", "", "", chapterID)
	if err != nil {
		log.Printf("curriculum: GetChapter %s error: %v", chapterID, err)
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "not_found",
			"message": fmt.Sprintf("chapter %q not found — make sure the server has been restarted to seed curriculum data", chapterID),
			"details": []any{},
		})
		return
	}

	questions, err := h.svc.GetPracticeQuestions(c.Request.Context(), chapterID, difficulty)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": "failed to fetch practice questions",
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"chapter":        chapter,
		"ai_explanation": chapter.Content,
		"questions":      questions,
	})
}

// CompleteChapter handles POST /curriculum/chapter/:id/complete
// Body: {"accuracy": 0.85}
// Records completion and returns {"status": "ok"}.
func (h *Handler) CompleteChapter(c *gin.Context) {
	chapterID := c.Param("id")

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
		Accuracy float64 `json:"accuracy" binding:"required,min=0,max=1"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation_failed",
			"message": "accuracy must be a number between 0 and 1",
			"details": []any{},
		})
		return
	}

	if err := h.svc.RecordCompletion(c.Request.Context(), userID, chapterID, body.Accuracy); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": "failed to record completion",
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// NextQuestion handles POST /curriculum/chapter/:id/next-question
// Body: {"session_accuracy": 0.45, "answered_question_ids": [1, 2, 3]}
// Returns the next unanswered question at the adapted difficulty, plus an optional
// AI re-explanation when session accuracy is below 50%.
func (h *Handler) NextQuestion(c *gin.Context) {
	chapterID := c.Param("id")

	var body struct {
		SessionAccuracy     float64 `json:"session_accuracy" binding:"min=0,max=1"`
		AnsweredQuestionIDs []uint  `json:"answered_question_ids"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation_failed",
			"message": "session_accuracy must be a number between 0 and 1",
			"details": []any{},
		})
		return
	}

	result, err := h.svc.GetNextQuestion(c.Request.Context(), chapterID, body.SessionAccuracy, body.AnsweredQuestionIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": "failed to fetch next question",
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// ListChapters handles GET /curriculum/chapters
// Returns all chapters, optionally filtered by ?board=, ?class=, ?subject=
func (h *Handler) ListChapters(c *gin.Context) {
	board := c.Query("board")
	classStr := c.Query("class")
	subject := c.Query("subject")

	chapters, err := h.svc.ListChapters(c.Request.Context(), board, classStr, subject)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal_error", "message": "failed to list chapters", "details": []any{},
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{"chapters": chapters})
}

// Returns concise structured revision notes for the chapter.
// If no notes are stored and the AI engine is available, generates them on-the-fly.
// Returns: {"chapter_id": "...", "notes": "..."}
func (h *Handler) GetRevisionNotes(c *gin.Context) {
	chapterID := c.Param("id")

	notes, err := h.svc.GetRevisionNotes(c.Request.Context(), chapterID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "not_found",
			"message": "chapter not found",
			"details": []any{},
		})
		return
	}

	content := notes.Content
	if content == "" && h.ai != nil {
		prompt := fmt.Sprintf(
			"Generate concise, structured revision notes for the chapter with ID %q. Use bullet points and key headings. Keep it suitable for quick review before an exam.",
			chapterID,
		)
		resp, aiErr := h.ai.Ask(c.Request.Context(), ai.CompletionRequest{
			SystemPrompt: "You are an expert educator creating revision notes for students.",
			Messages:     []ai.Message{{Role: "user", Content: prompt}},
			MaxTokens:    512,
		})
		if aiErr != nil {
			log.Printf("curriculum: AI revision notes failed for chapter %s: %v", chapterID, aiErr)
		} else {
			content = resp.Content
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"chapter_id": notes.ChapterID,
		"notes":      content,
	})
}
