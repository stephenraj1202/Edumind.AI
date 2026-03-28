// Package gamification implements the Gamification Service.
// Requirements: 9.1, 9.2, 9.3, 9.4, 9.5, 9.6
package gamification

import (
	"context"
	"fmt"
	"time"

	"ai-education-platform/internal/db/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ActivityType identifies the kind of learning activity completed.
type ActivityType string

const (
	ActivityChapter  ActivityType = "chapter"
	ActivityPractice ActivityType = "practice"
	ActivityMockTest ActivityType = "mock_test"
)

// dailyGoalThreshold is the number of activities required to complete the daily goal.
// Requirement 9.4
const dailyGoalThreshold = 3

var xpMapping = map[ActivityType]int{
	ActivityChapter:  50,
	ActivityPractice: 20,
	ActivityMockTest: 100,
}

// badgeThresholds defines XP thresholds and their badge codes. Requirement 9.2
var badgeThresholds = []struct {
	XP   int
	Code string
	Name string
	Desc string
}{
	{100, "beginner", "Beginner", "Awarded for reaching 100 XP"},
	{500, "intermediate", "Intermediate", "Awarded for reaching 500 XP"},
	{1000, "advanced", "Advanced", "Awarded for reaching 1000 XP"},
	{5000, "expert", "Expert", "Awarded for reaching 5000 XP"},
}

// XPAward is returned by AwardXP and describes the result of an XP award.
type XPAward struct {
	UserID    uint
	Activity  ActivityType
	XPAwarded int
	TotalXP   int
	NewBadges []models.Badge
}

// LeaderboardEntry represents a single entry in the XP leaderboard.
type LeaderboardEntry struct {
	UserID  uint
	Name    string
	TotalXP int
	Rank    int
}

// Badge is a local alias for the model badge (for convenience in return types).
type Badge = models.Badge

// DailyGoalStatus is returned by GetDailyGoalStatus.
type DailyGoalStatus struct {
	UserID    uint      `json:"user_id"`
	Date      time.Time `json:"date"`
	Count     int       `json:"count"`
	Threshold int       `json:"threshold"`
	GoalMet   bool      `json:"goal_met"`
	Streak    int       `json:"streak"`
}

// GamificationService defines the business logic for the gamification module.
type GamificationService interface {
	// AwardXP awards XP for a completed activity, checks badge thresholds,
	// creates badge notifications, and returns the award summary. Requirements 9.1, 9.2
	AwardXP(ctx context.Context, userID uint, activity ActivityType) (*XPAward, error)

	// CheckAndAwardBadges checks all badge thresholds for the user and awards
	// any badges not yet earned. Returns newly awarded badges. Requirement 9.2
	CheckAndAwardBadges(ctx context.Context, userID uint) ([]Badge, error)

	// GetLeaderboard returns the top N users ranked by total XP descending. Requirement 9.3
	GetLeaderboard(ctx context.Context, limit int) ([]LeaderboardEntry, error)

	// UpdateDailyGoal marks the daily goal as complete when the threshold is met. Requirement 9.4
	UpdateDailyGoal(ctx context.Context, userID uint) error

	// UpdateStreak increments or resets the study streak. Requirement 9.6
	UpdateStreak(ctx context.Context, userID uint) error

	// GetDailyGoalStatus returns the user's daily goal progress and streak for today.
	// Requirements 9.4, 9.6
	GetDailyGoalStatus(ctx context.Context, userID uint) (*DailyGoalStatus, error)
}

type gamificationService struct {
	db *gorm.DB
}

// NewGamificationService constructs a GamificationService backed by the given DB.
func NewGamificationService(db *gorm.DB) GamificationService {
	return &gamificationService{db: db}
}

// AwardXP awards XP for the given activity, upserts the UserXP record,
// checks badge thresholds, creates notifications for new badges, and returns
// the award summary. Requirements 9.1, 9.2
func (s *gamificationService) AwardXP(ctx context.Context, userID uint, activity ActivityType) (*XPAward, error) {
	xp, ok := xpMapping[activity]
	if !ok {
		return nil, fmt.Errorf("gamification: unknown activity type %q", activity)
	}

	// Upsert UserXP — increment TotalXP atomically using GORM parameterized query.
	// ON DUPLICATE KEY UPDATE handles the uniqueIndex on UserID.
	err := s.db.WithContext(ctx).Exec(
		`INSERT INTO user_xps (user_id, total_xp, streak, last_goal_date, updated_at)
		 VALUES (?, ?, 0, ?, ?)
		 ON DUPLICATE KEY UPDATE total_xp = total_xp + ?, updated_at = ?`,
		userID, xp, time.Time{}, time.Now(), xp, time.Now(),
	).Error
	if err != nil {
		return nil, fmt.Errorf("gamification: failed to upsert xp: %w", err)
	}

	// Fetch updated record.
	var userXP models.UserXP
	if err := s.db.WithContext(ctx).Where("user_id = ?", userID).First(&userXP).Error; err != nil {
		return nil, fmt.Errorf("gamification: failed to fetch xp record: %w", err)
	}

	// Check and award badges.
	newBadges, err := s.CheckAndAwardBadges(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Update daily goal progress after awarding XP. Requirement 9.4
	if goalErr := s.UpdateDailyGoal(ctx, userID); goalErr != nil {
		// Non-fatal: don't fail the XP award if goal tracking fails.
		_ = goalErr
	}

	return &XPAward{
		UserID:    userID,
		Activity:  activity,
		XPAwarded: xp,
		TotalXP:   userXP.TotalXP,
		NewBadges: newBadges,
	}, nil
}

// CheckAndAwardBadges checks all badge thresholds against the user's current XP,
// awards any badges not yet earned, and creates a notification for each new badge.
// Requirement 9.2
func (s *gamificationService) CheckAndAwardBadges(ctx context.Context, userID uint) ([]Badge, error) {
	var userXP models.UserXP
	if err := s.db.WithContext(ctx).Where("user_id = ?", userID).First(&userXP).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return []Badge{}, nil
		}
		return nil, fmt.Errorf("gamification: failed to fetch xp: %w", err)
	}

	// Fetch already-earned badge IDs for this user.
	var earned []models.UserBadge
	if err := s.db.WithContext(ctx).Where("user_id = ?", userID).Find(&earned).Error; err != nil {
		return nil, fmt.Errorf("gamification: failed to fetch user badges: %w", err)
	}
	earnedSet := make(map[uint]struct{}, len(earned))
	for _, ub := range earned {
		earnedSet[ub.BadgeID] = struct{}{}
	}

	var newBadges []Badge
	now := time.Now()

	for _, threshold := range badgeThresholds {
		if userXP.TotalXP < threshold.XP {
			continue
		}

		// Ensure the badge row exists (upsert by code).
		var badge models.Badge
		err := s.db.WithContext(ctx).
			Where(models.Badge{Code: threshold.Code}).
			Attrs(models.Badge{
				Name:        threshold.Name,
				Description: threshold.Desc,
				XPThreshold: threshold.XP,
			}).
			FirstOrCreate(&badge).Error
		if err != nil {
			return nil, fmt.Errorf("gamification: failed to upsert badge %q: %w", threshold.Code, err)
		}

		// Skip if already earned.
		if _, alreadyEarned := earnedSet[badge.ID]; alreadyEarned {
			continue
		}

		// Award the badge.
		userBadge := models.UserBadge{
			UserID:    userID,
			BadgeID:   badge.ID,
			AwardedAt: now,
		}
		if err := s.db.WithContext(ctx).
			Clauses(clause.OnConflict{DoNothing: true}).
			Create(&userBadge).Error; err != nil {
			return nil, fmt.Errorf("gamification: failed to award badge %q: %w", threshold.Code, err)
		}

		// Create a notification for the new badge. Requirement 9.2
		notification := models.Notification{
			UserID:    userID,
			Type:      "badge",
			Message:   fmt.Sprintf("Congratulations! You earned the %s badge.", badge.Name),
			Read:      false,
			CreatedAt: now,
		}
		if err := s.db.WithContext(ctx).Create(&notification).Error; err != nil {
			// Non-fatal: log but don't fail the badge award.
			_ = err
		}

		newBadges = append(newBadges, badge)
		earnedSet[badge.ID] = struct{}{} // prevent double-award within same call
	}

	if newBadges == nil {
		newBadges = []Badge{}
	}
	return newBadges, nil
}

// GetLeaderboard returns the top N users ranked by total XP descending.
// Joins with the users table to include the user's name. Requirement 9.3
func (s *gamificationService) GetLeaderboard(ctx context.Context, limit int) ([]LeaderboardEntry, error) {
	if limit <= 0 {
		limit = 10
	}

	type row struct {
		UserID  uint
		Name    string
		TotalXP int
	}

	var rows []row
	err := s.db.WithContext(ctx).
		Table("user_xps").
		Select("user_xps.user_id, users.name, user_xps.total_xp").
		Joins("JOIN users ON users.id = user_xps.user_id").
		Order("user_xps.total_xp DESC").
		Limit(limit).
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("gamification: failed to fetch leaderboard: %w", err)
	}

	entries := make([]LeaderboardEntry, len(rows))
	for i, r := range rows {
		entries[i] = LeaderboardEntry{
			UserID:  r.UserID,
			Name:    r.Name,
			TotalXP: r.TotalXP,
			Rank:    i + 1,
		}
	}
	return entries, nil
}

// UpdateDailyGoal upserts the DailyGoalProgress record for today, increments
// the activity count, and marks the goal as met when the count reaches the
// threshold. If the goal is newly met, UpdateStreak is called. Requirement 9.4
func (s *gamificationService) UpdateDailyGoal(ctx context.Context, userID uint) error {
	today := time.Now().UTC().Truncate(24 * time.Hour)

	// Upsert: increment count for today's record.
	err := s.db.WithContext(ctx).Exec(
		`INSERT INTO daily_goal_progresses (user_id, date, count, goal_met)
		 VALUES (?, ?, 1, false)
		 ON DUPLICATE KEY UPDATE count = count + 1`,
		userID, today,
	).Error
	if err != nil {
		return fmt.Errorf("gamification: failed to upsert daily goal: %w", err)
	}

	// Fetch the updated record.
	var progress models.DailyGoalProgress
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND date = ?", userID, today).
		First(&progress).Error; err != nil {
		return fmt.Errorf("gamification: failed to fetch daily goal: %w", err)
	}

	// Mark goal met and trigger streak update when threshold is first reached.
	if !progress.GoalMet && progress.Count >= dailyGoalThreshold {
		if err := s.db.WithContext(ctx).
			Model(&progress).
			Update("goal_met", true).Error; err != nil {
			return fmt.Errorf("gamification: failed to mark goal met: %w", err)
		}
		return s.UpdateStreak(ctx, userID)
	}

	return nil
}

// UpdateStreak increments the streak when the last goal date was yesterday,
// leaves it unchanged when it was today, and resets it to 0 otherwise.
// Requirement 9.6
func (s *gamificationService) UpdateStreak(ctx context.Context, userID uint) error {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	yesterday := today.AddDate(0, 0, -1)

	// Ensure a UserXP row exists for the user.
	err := s.db.WithContext(ctx).Exec(
		`INSERT INTO user_xps (user_id, total_xp, streak, last_goal_date, updated_at)
		 VALUES (?, 0, 0, ?, ?)
		 ON DUPLICATE KEY UPDATE user_id = user_id`,
		userID, time.Time{}, time.Now(),
	).Error
	if err != nil {
		return fmt.Errorf("gamification: failed to ensure xp row: %w", err)
	}

	var userXP models.UserXP
	if err := s.db.WithContext(ctx).Where("user_id = ?", userID).First(&userXP).Error; err != nil {
		return fmt.Errorf("gamification: failed to fetch xp for streak: %w", err)
	}

	lastGoal := userXP.LastGoalDate.UTC().Truncate(24 * time.Hour)

	switch {
	case lastGoal.Equal(today):
		// Already counted today — no change.
		return nil
	case lastGoal.Equal(yesterday):
		// Consecutive day — increment streak.
		return s.db.WithContext(ctx).
			Model(&userXP).
			Updates(map[string]any{
				"streak":         userXP.Streak + 1,
				"last_goal_date": today,
				"updated_at":     time.Now(),
			}).Error
	default:
		// Missed a day (or first time) — reset streak.
		return s.db.WithContext(ctx).
			Model(&userXP).
			Updates(map[string]any{
				"streak":         0,
				"last_goal_date": today,
				"updated_at":     time.Now(),
			}).Error
	}
}

// GetDailyGoalStatus returns the user's daily goal progress and current streak.
// Requirements 9.4, 9.6
func (s *gamificationService) GetDailyGoalStatus(ctx context.Context, userID uint) (*DailyGoalStatus, error) {
	today := time.Now().UTC().Truncate(24 * time.Hour)

	var progress models.DailyGoalProgress
	err := s.db.WithContext(ctx).
		Where("user_id = ? AND date = ?", userID, today).
		First(&progress).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("gamification: failed to fetch daily goal status: %w", err)
	}

	var streak int
	var userXP models.UserXP
	if xpErr := s.db.WithContext(ctx).Where("user_id = ?", userID).First(&userXP).Error; xpErr == nil {
		streak = userXP.Streak
	}

	return &DailyGoalStatus{
		UserID:    userID,
		Date:      today,
		Count:     progress.Count,
		Threshold: dailyGoalThreshold,
		GoalMet:   progress.GoalMet,
		Streak:    streak,
	}, nil
}
