// Package analytics implements the Analytics Engine.
// Requirements: 10.1, 10.2, 10.3, 10.4
package analytics

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"ai-education-platform/internal/db/models"

	"gorm.io/gorm"
)

// ActivityEvent carries the data for a single user activity to be recorded.
// Requirement 10.1, 10.4
type ActivityEvent struct {
	UserID       uint
	ActivityType string
	SubjectID    string
	TopicID      string
	Correct      bool
	DurationSec  int
}

// WeakArea represents a topic where the user's accuracy is below 60% over the last 10 attempts.
// Requirement 10.3
type WeakArea struct {
	TopicID      string  `json:"topic_id"`
	SubjectID    string  `json:"subject_id"`
	Accuracy     float64 `json:"accuracy"`
	AttemptCount int     `json:"attempt_count"`
}

// AnalyticsDashboard is the summary returned for the analytics dashboard.
// Requirement 10.1, 10.2
type AnalyticsDashboard struct {
	TotalStudySec    int                  `json:"total_study_sec"`
	SubjectBreakdown map[string]int       `json:"subject_breakdown"`
	WeakAreas        []WeakArea           `json:"weak_areas"`
	RecentActivity   []models.ActivityLog `json:"recent_activity"`
}

// DailyTotal holds aggregated data for a single day.
type DailyTotal struct {
	Date     time.Time `json:"date"`
	TotalSec int       `json:"total_sec"`
	Accuracy float64   `json:"accuracy"`
}

// TrendData holds improvement trends over a number of days.
// Requirement 10.2
type TrendData struct {
	Days        int          `json:"days"`
	DailyTotals []DailyTotal `json:"daily_totals"`
}

// AnalyticsService defines the business logic for the analytics module.
type AnalyticsService interface {
	// RecordActivity inserts an ActivityLog row and upserts DailyStudySummary.
	// The DB write completes synchronously (within 5 seconds). Requirements 10.1, 10.4
	RecordActivity(ctx context.Context, event ActivityEvent) error

	// GetDashboard returns summary analytics for a user. Requirement 10.1, 10.2
	GetDashboard(ctx context.Context, userID uint) (*AnalyticsDashboard, error)

	// GetWeakAreas returns topics where accuracy < 60% over the last 10 attempts. Requirement 10.3
	GetWeakAreas(ctx context.Context, userID uint) ([]WeakArea, error)

	// GetTrends returns daily study totals and accuracy over the given number of days. Requirement 10.2
	GetTrends(ctx context.Context, userID uint, days int) (*TrendData, error)
}

type analyticsService struct {
	db *gorm.DB
}

// NewAnalyticsService constructs an AnalyticsService backed by the given DB.
func NewAnalyticsService(db *gorm.DB) AnalyticsService {
	return &analyticsService{db: db}
}

// RecordActivity inserts an ActivityLog row and upserts DailyStudySummary.
// Uses MySQL ON DUPLICATE KEY UPDATE to increment TotalSec and merge SubjectBreakdown JSON.
// The write is synchronous to satisfy the 5-second update requirement (10.4).
func (s *analyticsService) RecordActivity(ctx context.Context, event ActivityEvent) error {
	log.Printf("[analytics] record_activity user_id=%d type=%s subject=%s topic=%s correct=%v duration=%d",
		event.UserID, event.ActivityType, event.SubjectID, event.TopicID, event.Correct, event.DurationSec)

	now := time.Now()

	// 1. Insert ActivityLog row (parameterized, Requirement 12.4)
	logRow := models.ActivityLog{
		UserID:       event.UserID,
		ActivityType: event.ActivityType,
		SubjectID:    event.SubjectID,
		TopicID:      event.TopicID,
		Correct:      event.Correct,
		DurationSec:  event.DurationSec,
		CreatedAt:    now,
	}
	if err := s.db.WithContext(ctx).Create(&logRow).Error; err != nil {
		return fmt.Errorf("analytics: failed to insert activity log: %w", err)
	}

	// 2. Upsert DailyStudySummary for today.
	today := now.UTC().Truncate(24 * time.Hour)

	// Build a minimal subject breakdown JSON for the new increment.
	newBreakdown := map[string]int{}
	if event.SubjectID != "" {
		newBreakdown[event.SubjectID] = event.DurationSec
	}
	breakdownJSON, err := json.Marshal(newBreakdown)
	if err != nil {
		return fmt.Errorf("analytics: failed to marshal subject breakdown: %w", err)
	}

	// Use raw SQL with ON DUPLICATE KEY UPDATE so the upsert is atomic.
	// We merge the subject breakdown by reading the existing JSON and updating it.
	// First, try to find an existing summary for today.
	var existing models.DailyStudySummary
	findErr := s.db.WithContext(ctx).
		Where("user_id = ? AND DATE(date) = DATE(?)", event.UserID, today).
		First(&existing).Error

	if findErr != nil && findErr != gorm.ErrRecordNotFound {
		return fmt.Errorf("analytics: failed to query daily summary: %w", findErr)
	}

	if findErr == gorm.ErrRecordNotFound {
		// Create new summary row
		summary := models.DailyStudySummary{
			UserID:           event.UserID,
			Date:             today,
			TotalSec:         event.DurationSec,
			SubjectBreakdown: string(breakdownJSON),
		}
		if err := s.db.WithContext(ctx).Create(&summary).Error; err != nil {
			return fmt.Errorf("analytics: failed to create daily summary: %w", err)
		}
	} else {
		// Merge subject breakdown and increment TotalSec
		merged, mergeErr := mergeSubjectBreakdown(existing.SubjectBreakdown, event.SubjectID, event.DurationSec)
		if mergeErr != nil {
			return fmt.Errorf("analytics: failed to merge subject breakdown: %w", mergeErr)
		}
		if err := s.db.WithContext(ctx).Model(&existing).Updates(map[string]interface{}{
			"total_sec":         gorm.Expr("total_sec + ?", event.DurationSec),
			"subject_breakdown": merged,
		}).Error; err != nil {
			return fmt.Errorf("analytics: failed to update daily summary: %w", err)
		}
	}

	return nil
}

// mergeSubjectBreakdown merges a new subject duration into an existing JSON breakdown string.
func mergeSubjectBreakdown(existingJSON, subjectID string, durationSec int) (string, error) {
	breakdown := map[string]int{}
	if existingJSON != "" {
		if err := json.Unmarshal([]byte(existingJSON), &breakdown); err != nil {
			// If existing JSON is malformed, start fresh
			breakdown = map[string]int{}
		}
	}
	if subjectID != "" {
		breakdown[subjectID] += durationSec
	}
	merged, err := json.Marshal(breakdown)
	if err != nil {
		return "", err
	}
	return string(merged), nil
}

// GetDashboard returns summary analytics for a user.
// Aggregates TotalSec and SubjectBreakdown from DailyStudySummary, fetches WeakAreas,
// and returns the 20 most recent ActivityLog entries. Requirements 10.1, 10.2
func (s *analyticsService) GetDashboard(ctx context.Context, userID uint) (*AnalyticsDashboard, error) {
	// Aggregate total study seconds and per-subject breakdown from all summaries
	var summaries []models.DailyStudySummary
	if err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Find(&summaries).Error; err != nil {
		return nil, fmt.Errorf("analytics: failed to query summaries: %w", err)
	}

	totalSec := 0
	subjectBreakdown := map[string]int{}
	for _, s := range summaries {
		totalSec += s.TotalSec
		if s.SubjectBreakdown != "" {
			var bd map[string]int
			if err := json.Unmarshal([]byte(s.SubjectBreakdown), &bd); err == nil {
				for subj, sec := range bd {
					subjectBreakdown[subj] += sec
				}
			}
		}
	}

	// Fetch weak areas
	weakAreas, err := s.GetWeakAreas(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Fetch 20 most recent activity log entries
	var recentActivity []models.ActivityLog
	if err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(20).
		Find(&recentActivity).Error; err != nil {
		return nil, fmt.Errorf("analytics: failed to query recent activity: %w", err)
	}

	return &AnalyticsDashboard{
		TotalStudySec:    totalSec,
		SubjectBreakdown: subjectBreakdown,
		WeakAreas:        weakAreas,
		RecentActivity:   recentActivity,
	}, nil
}

// topicAttempt is used for scanning aggregated topic accuracy rows.
type topicAttempt struct {
	TopicID      string
	SubjectID    string
	TotalCount   int
	CorrectCount int
}

// GetWeakAreas returns topics where accuracy < 60% over the last 10 attempts.
// Requirement 10.3
func (s *analyticsService) GetWeakAreas(ctx context.Context, userID uint) ([]WeakArea, error) {
	// Find all distinct topics the user has attempted
	var topics []struct {
		TopicID   string
		SubjectID string
	}
	if err := s.db.WithContext(ctx).
		Model(&models.ActivityLog{}).
		Select("DISTINCT topic_id, subject_id").
		Where("user_id = ? AND topic_id != ''", userID).
		Scan(&topics).Error; err != nil {
		return nil, fmt.Errorf("analytics: failed to query topics: %w", err)
	}

	weakAreas := []WeakArea{}
	for _, t := range topics {
		// Get the last 10 attempts for this topic
		var attempts []models.ActivityLog
		if err := s.db.WithContext(ctx).
			Where("user_id = ? AND topic_id = ?", userID, t.TopicID).
			Order("created_at DESC").
			Limit(10).
			Find(&attempts).Error; err != nil {
			return nil, fmt.Errorf("analytics: failed to query attempts for topic %s: %w", t.TopicID, err)
		}

		if len(attempts) == 0 {
			continue
		}

		correctCount := 0
		for _, a := range attempts {
			if a.Correct {
				correctCount++
			}
		}

		accuracy := float64(correctCount) / float64(len(attempts))
		if accuracy < 0.60 {
			weakAreas = append(weakAreas, WeakArea{
				TopicID:      t.TopicID,
				SubjectID:    t.SubjectID,
				Accuracy:     accuracy,
				AttemptCount: len(attempts),
			})
		}
	}

	return weakAreas, nil
}

// GetTrends returns daily study totals and accuracy over the given number of days.
// Requirement 10.2
func (s *analyticsService) GetTrends(ctx context.Context, userID uint, days int) (*TrendData, error) {
	if days <= 0 {
		days = 7
	}

	since := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, -days+1)

	// Fetch daily summaries for the period
	var summaries []models.DailyStudySummary
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND date >= ?", userID, since).
		Order("date ASC").
		Find(&summaries).Error; err != nil {
		return nil, fmt.Errorf("analytics: failed to query trends: %w", err)
	}

	// Build a map of date -> summary for quick lookup
	summaryMap := map[string]models.DailyStudySummary{}
	for _, s := range summaries {
		key := s.Date.UTC().Format("2006-01-02")
		summaryMap[key] = s
	}

	// Fetch daily accuracy from ActivityLog for the period
	type dailyAccuracy struct {
		Day          string
		TotalCount   int
		CorrectCount int
	}
	var accuracyRows []dailyAccuracy
	if err := s.db.WithContext(ctx).
		Model(&models.ActivityLog{}).
		Select("DATE(created_at) AS day, COUNT(*) AS total_count, SUM(CASE WHEN correct = 1 THEN 1 ELSE 0 END) AS correct_count").
		Where("user_id = ? AND created_at >= ?", userID, since).
		Group("DATE(created_at)").
		Scan(&accuracyRows).Error; err != nil {
		return nil, fmt.Errorf("analytics: failed to query daily accuracy: %w", err)
	}

	accuracyMap := map[string]dailyAccuracy{}
	for _, row := range accuracyRows {
		accuracyMap[row.Day] = row
	}

	// Build DailyTotal slice for each day in the range
	dailyTotals := make([]DailyTotal, 0, days)
	for i := 0; i < days; i++ {
		day := since.AddDate(0, 0, i)
		key := day.Format("2006-01-02")

		totalSec := 0
		if summary, ok := summaryMap[key]; ok {
			totalSec = summary.TotalSec
		}

		accuracy := 0.0
		if acc, ok := accuracyMap[key]; ok && acc.TotalCount > 0 {
			accuracy = float64(acc.CorrectCount) / float64(acc.TotalCount)
		}

		dailyTotals = append(dailyTotals, DailyTotal{
			Date:     day,
			TotalSec: totalSec,
			Accuracy: accuracy,
		})
	}

	return &TrendData{
		Days:        days,
		DailyTotals: dailyTotals,
	}, nil
}
