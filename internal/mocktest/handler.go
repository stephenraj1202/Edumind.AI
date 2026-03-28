package mocktest

import (
	"errors"
	"net/http"
	"strconv"

	"ai-education-platform/internal/middleware"

	"github.com/gin-gonic/gin"
)

// Handler holds HTTP handlers for mock test endpoints.
type Handler struct {
	svc MockTestService
}

// NewHandler constructs a mocktest Handler.
func NewHandler(svc MockTestService) *Handler {
	return &Handler{svc: svc}
}

// CreateTest handles POST /tests.
// Body: {"title":"...","type":"mcq","subject_id":"...","time_limit_sec":1800,"question_ids":[]}
func (h *Handler) CreateTest(c *gin.Context) {
	var body struct {
		Title        string `json:"title"          binding:"required"`
		Type         string `json:"type"           binding:"required"`
		SubjectID    string `json:"subject_id"`
		TimeLimitSec int    `json:"time_limit_sec" binding:"required,min=60"`
		QuestionIDs  []uint `json:"question_ids"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "validation_failed", "message": err.Error(), "details": []any{},
		})
		return
	}

	test, err := h.svc.CreateTest(c.Request.Context(), CreateTestRequest{
		Title:        body.Title,
		Type:         body.Type,
		SubjectID:    body.SubjectID,
		TimeLimitSec: body.TimeLimitSec,
		QuestionIDs:  body.QuestionIDs,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal_error", "message": err.Error(), "details": []any{},
		})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": test.ID, "title": test.Title, "type": test.Type})
}

// ListTests handles GET /tests.
// Returns all available tests (paginated via ?limit=&offset=).
func (h *Handler) ListTests(c *gin.Context) {
	tests, err := h.svc.ListTests(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal_error", "message": err.Error(), "details": []any{},
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{"tests": tests})
}

// StartTest handles POST /tests/start.
// Body:    {"test_id": 1}
// Returns: {"session_id": 123, "questions": [...], "time_limit_sec": 1800, "started_at": "..."}
// Requirements: 5.1, 5.2
func (h *Handler) StartTest(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized", "message": "missing user identity", "details": []any{},
		})
		return
	}

	var body struct {
		TestID uint `json:"test_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "validation_failed", "message": "test_id is required", "details": []any{},
		})
		return
	}

	// Fetch test first to validate it exists and get questions
	test, err := h.svc.GetTest(c.Request.Context(), body.TestID)
	if err != nil {
		switch {
		case errors.Is(err, ErrTestNotFound):
			c.JSON(http.StatusNotFound, gin.H{
				"error": "not_found", "message": "test not found", "details": []any{},
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal_error", "message": err.Error(), "details": []any{},
			})
		}
		return
	}

	session, err := h.svc.StartTest(c.Request.Context(), userID, body.TestID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal_error", "message": err.Error(), "details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"session_id":     session.ID,
		"questions":      test.Questions,
		"time_limit_sec": test.TimeLimitSec,
		"started_at":     session.StartedAt,
	})
}

// SubmitTest handles POST /tests/submit.
// Body:    {"session_id": 123, "answers": [{"question_id": 1, "answer": "A"}]}
// Returns: the TestResult record
// Requirements: 5.3, 5.4, 5.5
func (h *Handler) SubmitTest(c *gin.Context) {
	_, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized", "message": "missing user identity", "details": []any{},
		})
		return
	}

	var body struct {
		SessionID uint     `json:"session_id" binding:"required"`
		Answers   []Answer `json:"answers"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "validation_failed", "message": err.Error(), "details": []any{},
		})
		return
	}

	result, err := h.svc.SubmitTest(c.Request.Context(), body.SessionID, body.Answers)
	if err != nil {
		switch {
		case errors.Is(err, ErrSessionNotFound):
			c.JSON(http.StatusNotFound, gin.H{
				"error": "not_found", "message": "session not found", "details": []any{},
			})
		case errors.Is(err, ErrAlreadySubmitted):
			c.JSON(http.StatusConflict, gin.H{
				"error": "already_submitted", "message": "test already submitted", "details": []any{},
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal_error", "message": err.Error(), "details": []any{},
			})
		}
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetResult handles GET /tests/result/:id.
// Returns the TestResult for the given result ID.
// Requirements: 5.5
func (h *Handler) GetResult(c *gin.Context) {
	_, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized", "message": "missing user identity", "details": []any{},
		})
		return
	}

	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "validation_failed", "message": "invalid result id", "details": []any{},
		})
		return
	}

	result, err := h.svc.GetResult(c.Request.Context(), uint(id))
	if err != nil {
		switch {
		case errors.Is(err, ErrSessionNotFound):
			c.JSON(http.StatusNotFound, gin.H{
				"error": "not_found", "message": "result not found", "details": []any{},
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal_error", "message": err.Error(), "details": []any{},
			})
		}
		return
	}

	c.JSON(http.StatusOK, result)
}
