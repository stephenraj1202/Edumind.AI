package analytics

import (
	"net/http"
	"strconv"

	"ai-education-platform/internal/middleware"

	"github.com/gin-gonic/gin"
)

// Handler holds HTTP handlers for analytics endpoints.
type Handler struct {
	svc AnalyticsService
}

// NewHandler constructs an analytics Handler.
func NewHandler(svc AnalyticsService) *Handler {
	return &Handler{svc: svc}
}

// RecordActivity handles POST /analytics/activity.
// Body: {"activity_type":"...","subject_id":"...","topic_id":"...","correct":true,"duration_sec":60}
// Requirements 10.1, 10.4
func (h *Handler) RecordActivity(c *gin.Context) {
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
		ActivityType string `json:"activity_type" binding:"required"`
		SubjectID    string `json:"subject_id"`
		TopicID      string `json:"topic_id"`
		Correct      bool   `json:"correct"`
		DurationSec  int    `json:"duration_sec"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation_failed",
			"message": "activity_type is required",
			"details": []any{},
		})
		return
	}

	event := ActivityEvent{
		UserID:       userID,
		ActivityType: body.ActivityType,
		SubjectID:    body.SubjectID,
		TopicID:      body.TopicID,
		Correct:      body.Correct,
		DurationSec:  body.DurationSec,
	}

	if err := h.svc.RecordActivity(c.Request.Context(), event); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": err.Error(),
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "recorded"})
}

// GetDashboard handles GET /analytics/dashboard.
// Returns summary analytics for the authenticated user. Requirements 10.1, 10.2
func (h *Handler) GetDashboard(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "missing user identity",
			"details": []any{},
		})
		return
	}

	dashboard, err := h.svc.GetDashboard(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": err.Error(),
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, dashboard)
}

// GetWeakAreas handles GET /analytics/weak-areas.
// Returns topics where accuracy < 60% over the last 10 attempts. Requirement 10.3
func (h *Handler) GetWeakAreas(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "missing user identity",
			"details": []any{},
		})
		return
	}

	weakAreas, err := h.svc.GetWeakAreas(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": err.Error(),
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"weak_areas": weakAreas})
}

// GetTrends handles GET /analytics/trends.
// Query param: days (default 7). Returns daily study totals and accuracy. Requirement 10.2
func (h *Handler) GetTrends(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "missing user identity",
			"details": []any{},
		})
		return
	}

	days := 7
	if daysStr := c.Query("days"); daysStr != "" {
		if parsed, err := strconv.Atoi(daysStr); err == nil && parsed > 0 {
			days = parsed
		}
	}

	trends, err := h.svc.GetTrends(c.Request.Context(), userID, days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": err.Error(),
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, trends)
}
