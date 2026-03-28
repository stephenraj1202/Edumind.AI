package gamification

import (
	"net/http"
	"strconv"

	"ai-education-platform/internal/middleware"

	"github.com/gin-gonic/gin"
)

// Handler holds HTTP handlers for gamification endpoints.
type Handler struct {
	svc GamificationService
}

// NewHandler constructs a gamification Handler.
func NewHandler(svc GamificationService) *Handler {
	return &Handler{svc: svc}
}

// AwardXP handles POST /gamification/xp/award.
// Body:    {"activity": "chapter"|"practice"|"mock_test"}
// Returns: XPAward summary including new badges.
// Requirements 9.1, 9.2
func (h *Handler) AwardXP(c *gin.Context) {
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
		Activity string `json:"activity" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation_failed",
			"message": "activity is required",
			"details": []any{},
		})
		return
	}

	award, err := h.svc.AwardXP(c.Request.Context(), userID, ActivityType(body.Activity))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "award_failed",
			"message": err.Error(),
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id":    award.UserID,
		"activity":   award.Activity,
		"xp_awarded": award.XPAwarded,
		"total_xp":   award.TotalXP,
		"new_badges": award.NewBadges,
	})
}

// GetLeaderboard handles GET /gamification/leaderboard.
// Query param: limit (default 10)
// Returns top N users by XP. Requirement 9.3
func (h *Handler) GetLeaderboard(c *gin.Context) {
	limit := 10
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	entries, err := h.svc.GetLeaderboard(c.Request.Context(), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": err.Error(),
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"leaderboard": entries})
}

// GetBadges handles GET /gamification/badges.
// Returns all badges the authenticated user has earned.
// Requirement 9.2
func (h *Handler) GetBadges(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "missing user identity",
			"details": []any{},
		})
		return
	}

	badges, err := h.svc.CheckAndAwardBadges(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": err.Error(),
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"badges": badges})
}

// GetDailyGoal handles GET /gamification/daily-goal.
// Returns the authenticated user's daily goal status for today.
// Requirements 9.4, 9.6
func (h *Handler) GetDailyGoal(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "missing user identity",
			"details": []any{},
		})
		return
	}

	status, err := h.svc.GetDailyGoalStatus(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": err.Error(),
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, status)
}
