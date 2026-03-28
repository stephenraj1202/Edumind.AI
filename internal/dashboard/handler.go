package dashboard

import (
	"encoding/json"
	"net/http"
	"time"

	"ai-education-platform/internal/db/models"
	"ai-education-platform/internal/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Handler holds dependencies for dashboard endpoints.
type Handler struct {
	db *gorm.DB
}

// NewHandler creates a new dashboard Handler.
func NewHandler(db *gorm.DB) *Handler {
	return &Handler{db: db}
}

// StudentDashboard handles GET /dashboard/student.
// Aggregates real data from analytics, gamification, and curriculum modules.
func (h *Handler) StudentDashboard(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	today := time.Now().UTC().Truncate(24 * time.Hour)

	// ── Streak & XP ──────────────────────────────────────────────────────────
	streak := 0
	var xp models.UserXP
	if err := h.db.Where("user_id = ?", userID).First(&xp).Error; err == nil {
		streak = xp.Streak
	}

	// ── Daily progress from DailyGoalProgress ────────────────────────────────
	completedToday := 0
	var goalProgress models.DailyGoalProgress
	if err := h.db.Where("user_id = ? AND date = ?", userID, today).First(&goalProgress).Error; err == nil {
		completedToday = goalProgress.Count
	}

	// ── Subject performance from ActivityLog ─────────────────────────────────
	type subjectRow struct {
		SubjectID    string
		TotalCount   int
		CorrectCount int
	}
	var subjectRows []subjectRow
	h.db.Model(&models.ActivityLog{}).
		Select("subject_id, COUNT(*) as total_count, SUM(CASE WHEN correct = 1 THEN 1 ELSE 0 END) as correct_count").
		Where("user_id = ? AND subject_id != ''", userID).
		Group("subject_id").
		Scan(&subjectRows)

	subjectPerf := make([]gin.H, 0, len(subjectRows))
	for _, row := range subjectRows {
		accuracy := 0.0
		if row.TotalCount > 0 {
			accuracy = float64(row.CorrectCount) / float64(row.TotalCount) * 100
		}
		subjectPerf = append(subjectPerf, gin.H{
			"subject":  row.SubjectID,
			"accuracy": int(accuracy),
		})
	}

	// ── AI recommendations from weak areas ───────────────────────────────────
	type topicRow struct {
		TopicID      string
		TotalCount   int
		CorrectCount int
	}
	var topicRows []topicRow
	h.db.Model(&models.ActivityLog{}).
		Select("topic_id, COUNT(*) as total_count, SUM(CASE WHEN correct = 1 THEN 1 ELSE 0 END) as correct_count").
		Where("user_id = ? AND topic_id != ''", userID).
		Group("topic_id").
		Having("COUNT(*) >= 3").
		Scan(&topicRows)

	recommendations := make([]string, 0)
	for _, t := range topicRows {
		if t.TotalCount > 0 {
			acc := float64(t.CorrectCount) / float64(t.TotalCount)
			if acc < 0.6 {
				recommendations = append(recommendations,
					"Revise "+t.TopicID+" — your accuracy is below 60%. Try easier questions first.")
			}
		}
		if len(recommendations) >= 5 {
			break
		}
	}
	if len(recommendations) == 0 {
		// Generic motivational recommendations for new users
		recommendations = []string{
			"Start with Curriculum to build your foundation.",
			"Take a Mock Test to benchmark your current level.",
			"Practice Spoken English for 10 minutes daily.",
			"Check Analytics to track your study time.",
		}
	}

	// ── Study time today ─────────────────────────────────────────────────────
	var todaySummary models.DailyStudySummary
	studyTimeSec := 0
	if err := h.db.Where("user_id = ? AND DATE(date) = DATE(?)", userID, today).
		First(&todaySummary).Error; err == nil {
		studyTimeSec = todaySummary.TotalSec
	}

	// ── Subject breakdown from today's summary ───────────────────────────────
	subjectBreakdown := map[string]int{}
	if todaySummary.SubjectBreakdown != "" {
		_ = json.Unmarshal([]byte(todaySummary.SubjectBreakdown), &subjectBreakdown)
	}

	c.JSON(http.StatusOK, gin.H{
		"daily_progress": gin.H{
			"completed_today": completedToday,
			"goal":            5,
		},
		"subject_performance": subjectPerf,
		"ai_recommendations":  recommendations,
		"streak":              streak,
		"study_time_sec":      studyTimeSec,
		"subject_breakdown":   subjectBreakdown,
		"total_xp":            xp.TotalXP,
	})
}

// ProfessionalDashboard handles GET /dashboard/professional.
// Returns real question bank stats and career tool shortcuts.
func (h *Handler) ProfessionalDashboard(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)

	// Count interview questions available
	var totalQuestions int64
	h.db.Model(&models.InterviewQuestion{}).Count(&totalQuestions)

	// Distinct categories (roles)
	var roles []string
	h.db.Model(&models.InterviewQuestion{}).
		Distinct("role").
		Pluck("role", &roles)

	// Career coding results for this user
	var codingResults []models.CareerCodingResult
	h.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(5).
		Find(&codingResults)

	avgScore := 0.0
	if len(codingResults) > 0 {
		total := 0.0
		for _, r := range codingResults {
			total += r.Score
		}
		avgScore = total / float64(len(codingResults)) * 100
	}

	c.JSON(http.StatusOK, gin.H{
		"question_bank": gin.H{
			"total_questions": totalQuestions,
			"categories":      roles,
		},
		"evaluation_tools": []string{"resume_analyzer", "skill_gap", "roadmap"},
		"career_shortcuts": []string{"daily_questions", "company_prep", "salary_insights"},
		"coding_progress": gin.H{
			"tests_taken": len(codingResults),
			"avg_score":   int(avgScore),
		},
	})
}
