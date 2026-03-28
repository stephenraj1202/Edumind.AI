// Package analytics_test contains property-based tests for the Analytics Engine.
// **Validates: Requirements 10.3**
package analytics_test

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"ai-education-platform/internal/analytics"
	"ai-education-platform/internal/db/models"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var dbCounter uint64

// newTestDB creates an isolated in-memory SQLite database with the analytics schema migrated.
// Each call gets a unique DSN so iterations don't share state.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	id := atomic.AddUint64(&dbCounter, 1)
	dsn := fmt.Sprintf("file:analytics_test_%d?mode=memory&cache=shared", id)
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	if err := db.AutoMigrate(&models.ActivityLog{}, &models.DailyStudySummary{}); err != nil {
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

// seedActivityLogs inserts 10 ActivityLog rows for the given user and topic,
// with correctCount rows marked as correct and the rest as incorrect.
func seedActivityLogs(db *gorm.DB, userID uint, topicID, subjectID string, correctCount int) error {
	now := time.Now()
	for i := 0; i < 10; i++ {
		log := models.ActivityLog{
			UserID:       userID,
			ActivityType: "practice",
			SubjectID:    subjectID,
			TopicID:      topicID,
			Correct:      i < correctCount,
			DurationSec:  60,
			CreatedAt:    now.Add(time.Duration(i) * time.Second),
		}
		if err := db.Create(&log).Error; err != nil {
			return err
		}
	}
	return nil
}

// Feature: ai-education-platform, Property 7: Any topic with accuracy below 60% across the last 10 attempts is always included in weak areas; topics at or above 60% are never included
func TestProperty7_WeakAreaIdentification(t *testing.T) {
	params := gopter.DefaultTestParameters()
	params.MinSuccessfulTests = 20

	properties := gopter.NewProperties(params)

	// Property: topics below 60% accuracy must appear in weak areas;
	// topics at or above 60% must NOT appear.
	properties.Property("weak area threshold is exactly 60% over last 10 attempts", prop.ForAll(
		func(correctCount int) bool {
			db := newTestDB(t)
			ctx := context.Background()
			const userID = uint(1)
			const topicID = "test-topic"
			const subjectID = "math"

			if err := seedActivityLogs(db, userID, topicID, subjectID, correctCount); err != nil {
				return false
			}

			svc := analytics.NewAnalyticsService(db)
			weakAreas, err := svc.GetWeakAreas(ctx, userID)
			if err != nil {
				return false
			}

			// Determine if the topic appears in weak areas
			found := false
			for _, wa := range weakAreas {
				if wa.TopicID == topicID {
					found = true
					break
				}
			}

			accuracy := float64(correctCount) / 10.0

			if accuracy < 0.60 {
				// Must appear in weak areas
				return found
			}
			// Must NOT appear in weak areas
			return !found
		},
		gen.IntRange(0, 10),
	))

	properties.TestingRun(t)
}
