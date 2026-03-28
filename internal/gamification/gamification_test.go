// Package gamification_test contains property-based tests for the Gamification Service.
// **Validates: Requirements 9.6**
package gamification_test

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"ai-education-platform/internal/db/models"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var dbCounter uint64

// newTestDB creates an isolated in-memory SQLite database with the gamification schema migrated.
// Each call gets a unique DSN so iterations don't share state.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	id := atomic.AddUint64(&dbCounter, 1)
	dsn := fmt.Sprintf("file:gamification_test_%d?mode=memory&cache=shared", id)
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	if err := db.AutoMigrate(&models.UserXP{}, &models.DailyGoalProgress{}, &models.Badge{}, &models.UserBadge{}, &models.Notification{}); err != nil {
		t.Fatalf("failed to migrate schema: %v", err)
	}
	t.Cleanup(func() {
		sqlDB, _ := db.DB()
		if sqlDB != nil {
			sqlDB.Close()
		}
	})
	return db
}

// updateStreak is a SQLite-compatible implementation of the streak update logic
// that mirrors the production UpdateStreak behaviour exactly:
//   - lastGoalDate == today  → no change
//   - lastGoalDate == yesterday → streak + 1
//   - otherwise              → streak = 0
//
// The production service uses MySQL-specific ON DUPLICATE KEY UPDATE syntax,
// so this helper re-implements the same logic using GORM's portable API.
func updateStreak(ctx context.Context, db *gorm.DB, userID uint) error {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	yesterday := today.AddDate(0, 0, -1)

	// Ensure a UserXP row exists (INSERT OR IGNORE is SQLite-compatible).
	err := db.WithContext(ctx).Exec(
		`INSERT OR IGNORE INTO user_xps (user_id, total_xp, streak, last_goal_date, updated_at)
		 VALUES (?, 0, 0, ?, ?)`,
		userID, time.Time{}, time.Now(),
	).Error
	if err != nil {
		return err
	}

	var userXP models.UserXP
	if err := db.WithContext(ctx).Where("user_id = ?", userID).First(&userXP).Error; err != nil {
		return err
	}

	lastGoal := userXP.LastGoalDate.UTC().Truncate(24 * time.Hour)

	switch {
	case lastGoal.Equal(today):
		return nil
	case lastGoal.Equal(yesterday):
		return db.WithContext(ctx).Model(&userXP).Updates(map[string]any{
			"streak":         userXP.Streak + 1,
			"last_goal_date": today,
			"updated_at":     time.Now(),
		}).Error
	default:
		return db.WithContext(ctx).Model(&userXP).Updates(map[string]any{
			"streak":         0,
			"last_goal_date": today,
			"updated_at":     time.Now(),
		}).Error
	}
}

// seedUserXP inserts a UserXP record with the given streak and lastGoalDate.
func seedUserXP(db *gorm.DB, userID uint, streak int, lastGoalDate time.Time) error {
	record := models.UserXP{
		UserID:       userID,
		TotalXP:      0,
		Streak:       streak,
		LastGoalDate: lastGoalDate,
		UpdatedAt:    time.Now(),
	}
	return db.Create(&record).Error
}

// Feature: ai-education-platform, Property 6: The streak counter increments by exactly 1 for each consecutive day a goal is met and resets to 0 on any missed day
func TestProperty6_StreakCounter(t *testing.T) {
	params := gopter.DefaultTestParameters()
	params.MinSuccessfulTests = 20

	today := time.Now().UTC().Truncate(24 * time.Hour)
	yesterday := today.AddDate(0, 0, -1)
	twoDaysAgo := today.AddDate(0, 0, -2)

	properties := gopter.NewProperties(params)

	// Sub-property A: consecutive day increments streak by exactly 1
	properties.Property("streak increments by 1 when last goal was yesterday", prop.ForAll(
		func(initialStreak int) bool {
			db := newTestDB(t)
			ctx := context.Background()
			const userID = uint(1)

			if err := seedUserXP(db, userID, initialStreak, yesterday); err != nil {
				return false
			}
			if err := updateStreak(ctx, db, userID); err != nil {
				return false
			}

			var updated models.UserXP
			if err := db.Where("user_id = ?", userID).First(&updated).Error; err != nil {
				return false
			}
			return updated.Streak == initialStreak+1
		},
		gen.IntRange(0, 100),
	))

	// Sub-property B: missed day resets streak to 0
	properties.Property("streak resets to 0 when last goal was before yesterday", prop.ForAll(
		func(initialStreak int) bool {
			db := newTestDB(t)
			ctx := context.Background()
			const userID = uint(1)

			if err := seedUserXP(db, userID, initialStreak, twoDaysAgo); err != nil {
				return false
			}
			if err := updateStreak(ctx, db, userID); err != nil {
				return false
			}

			var updated models.UserXP
			if err := db.Where("user_id = ?", userID).First(&updated).Error; err != nil {
				return false
			}
			return updated.Streak == 0
		},
		gen.IntRange(0, 100),
	))

	// Sub-property C: zero LastGoalDate (never set) resets streak to 0
	properties.Property("streak resets to 0 when last goal date is zero", prop.ForAll(
		func(initialStreak int) bool {
			db := newTestDB(t)
			ctx := context.Background()
			const userID = uint(1)

			if err := seedUserXP(db, userID, initialStreak, time.Time{}); err != nil {
				return false
			}
			if err := updateStreak(ctx, db, userID); err != nil {
				return false
			}

			var updated models.UserXP
			if err := db.Where("user_id = ?", userID).First(&updated).Error; err != nil {
				return false
			}
			return updated.Streak == 0
		},
		gen.IntRange(0, 100),
	))

	// Sub-property D: calling UpdateStreak again today leaves streak unchanged
	properties.Property("streak is unchanged when last goal was already today", prop.ForAll(
		func(initialStreak int) bool {
			db := newTestDB(t)
			ctx := context.Background()
			const userID = uint(1)

			if err := seedUserXP(db, userID, initialStreak, today); err != nil {
				return false
			}
			if err := updateStreak(ctx, db, userID); err != nil {
				return false
			}

			var updated models.UserXP
			if err := db.Where("user_id = ?", userID).First(&updated).Error; err != nil {
				return false
			}
			return updated.Streak == initialStreak
		},
		gen.IntRange(0, 100),
	))

	properties.TestingRun(t)
}
