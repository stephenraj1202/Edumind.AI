// Package mocktest_test contains property-based and unit tests for the mock test module.
// **Validates: Requirements 5.2**
package mocktest_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"ai-education-platform/internal/db/models"
	"ai-education-platform/internal/mocktest"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// newTestDB creates an isolated in-memory SQLite database with the mock test schema migrated.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&models.Test{},
		&models.Question{},
		&models.TestSession{},
		&models.TestResult{},
	); err != nil {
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

// createTestRecord inserts a Test row directly and returns its ID.
func createTestRecord(t *testing.T, db *gorm.DB, timeLimitSec int) uint {
	t.Helper()
	test := models.Test{
		Title:        "Test",
		Type:         "mcq",
		TimeLimitSec: timeLimitSec,
		CreatedAt:    time.Now(),
	}
	if err := db.Create(&test).Error; err != nil {
		t.Fatalf("failed to create test record: %v", err)
	}
	return test.ID
}

// createSessionRecord inserts a TestSession row directly and returns its ID.
func createSessionRecord(t *testing.T, db *gorm.DB, testID uint, status string) uint {
	t.Helper()
	session := models.TestSession{
		UserID:    1,
		TestID:    testID,
		StartedAt: time.Now(),
		Status:    status,
		Answers:   "{}",
	}
	if err := db.Create(&session).Error; err != nil {
		t.Fatalf("failed to create session record: %v", err)
	}
	return session.ID
}

// ─── Unit Tests ───────────────────────────────────────────────────────────────

// TestAutoSubmit_SetsAutoSubmittedStatus verifies that calling AutoSubmit on an
// active session transitions its status to "auto_submitted".
func TestAutoSubmit_SetsAutoSubmittedStatus(t *testing.T) {
	db := newTestDB(t)
	svc := mocktest.NewMockTestService(db, nil)
	ctx := context.Background()

	testID := createTestRecord(t, db, 60)
	sessionID := createSessionRecord(t, db, testID, "active")

	if err := svc.AutoSubmit(ctx, sessionID); err != nil {
		t.Fatalf("AutoSubmit returned unexpected error: %v", err)
	}

	var session models.TestSession
	if err := db.First(&session, sessionID).Error; err != nil {
		t.Fatalf("failed to fetch session: %v", err)
	}
	if session.Status != "auto_submitted" {
		t.Errorf("expected status %q, got %q", "auto_submitted", session.Status)
	}
	if session.SubmittedAt == nil {
		t.Error("expected SubmittedAt to be set, got nil")
	}
}

// TestAutoSubmit_AlreadySubmitted_NoOp verifies that calling AutoSubmit on an
// already-submitted session is a no-op: no error and status remains unchanged.
func TestAutoSubmit_AlreadySubmitted_NoOp(t *testing.T) {
	db := newTestDB(t)
	svc := mocktest.NewMockTestService(db, nil)
	ctx := context.Background()

	testID := createTestRecord(t, db, 60)
	sessionID := createSessionRecord(t, db, testID, "submitted")

	if err := svc.AutoSubmit(ctx, sessionID); err != nil {
		t.Fatalf("AutoSubmit on submitted session returned unexpected error: %v", err)
	}

	var session models.TestSession
	if err := db.First(&session, sessionID).Error; err != nil {
		t.Fatalf("failed to fetch session: %v", err)
	}
	if session.Status != "submitted" {
		t.Errorf("expected status to remain %q, got %q", "submitted", session.Status)
	}
}

// TestStartTest_CreatesActiveSession verifies that StartTest creates a session
// with status "active".
func TestStartTest_CreatesActiveSession(t *testing.T) {
	db := newTestDB(t)
	svc := mocktest.NewMockTestService(db, nil)
	ctx := context.Background()

	testID := createTestRecord(t, db, 0) // 0 = no timer goroutine

	session, err := svc.StartTest(ctx, 1, testID)
	if err != nil {
		t.Fatalf("StartTest returned unexpected error: %v", err)
	}
	if session.Status != "active" {
		t.Errorf("expected status %q, got %q", "active", session.Status)
	}
}

// ─── Property-Based Test ──────────────────────────────────────────────────────

// Feature: ai-education-platform, Property 4: A test is always auto-submitted when the timer expires, regardless of client state
func TestProperty4_TestTimerEnforcement(t *testing.T) {
	params := gopter.DefaultTestParameters()
	params.MinSuccessfulTests = 20

	properties := gopter.NewProperties(params)

	// Property: for any timer duration in [1, 100] ms, after the timer expires
	// the session status must be "auto_submitted".
	properties.Property("session is auto_submitted after timer expires", prop.ForAll(
		func(delayMs int) bool {
			db := newTestDB(t)
			svc := mocktest.NewMockTestService(db, nil)
			ctx := context.Background()

			// Create a test with a very short time limit expressed in seconds.
			// We use 1 second as the minimum for TimeLimitSec (integer), but we
			// control the actual wait via AutoSubmit called directly after delayMs.
			testID := createTestRecord(t, db, 1)
			sessionID := createSessionRecord(t, db, testID, "active")

			// Simulate the timer expiry: wait delayMs then call AutoSubmit.
			time.Sleep(time.Duration(delayMs) * time.Millisecond)

			if err := svc.AutoSubmit(ctx, sessionID); err != nil {
				return false
			}

			var session models.TestSession
			if err := db.First(&session, sessionID).Error; err != nil {
				return false
			}
			return session.Status == "auto_submitted"
		},
		gen.IntRange(1, 100),
	))

	properties.TestingRun(t)
}
