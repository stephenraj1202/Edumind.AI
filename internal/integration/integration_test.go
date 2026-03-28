// Package integration contains end-to-end integration tests for critical user flows.
// Requirements: 1.1, 3.3, 5.2, 9.1, 9.3
package integration_test

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"ai-education-platform/config"
	"ai-education-platform/internal/auth"
	"ai-education-platform/internal/curriculum"
	"ai-education-platform/internal/db/models"
	"ai-education-platform/internal/mocktest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var dbCounter uint64

// newIntegrationDB creates an isolated in-memory SQLite DB with all required tables.
func newIntegrationDB(t *testing.T) *gorm.DB {
	t.Helper()
	id := atomic.AddUint64(&dbCounter, 1)
	dsn := fmt.Sprintf("file:integration_test_%d?mode=memory&cache=shared", id)
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err, "open in-memory sqlite")

	err = db.AutoMigrate(
		&models.User{},
		&models.RefreshToken{},
		&models.Chapter{},
		&models.Question{},
		&models.ChapterProgress{},
		&models.Test{},
		&models.TestSession{},
		&models.TestResult{},
		&models.UserXP{},
		&models.Badge{},
		&models.UserBadge{},
		&models.DailyGoalProgress{},
		&models.Notification{},
		&models.ActivityLog{},
		&models.DailyStudySummary{},
	)
	require.NoError(t, err, "auto-migrate schema")

	t.Cleanup(func() {
		sqlDB, _ := db.DB()
		if sqlDB != nil {
			sqlDB.Close()
		}
	})
	return db
}

// testAuthConfig returns a minimal AuthConfig for tests.
func testAuthConfig() *config.AuthConfig {
	return &config.AuthConfig{
		JWTSecret:          "integration-test-secret",
		AccessTokenExpiry:  15 * time.Minute,
		RefreshTokenExpiry: 7 * 24 * time.Hour,
	}
}

// ─── SQLite-compatible gamification helpers ───────────────────────────────────
// The production GamificationService uses MySQL ON DUPLICATE KEY UPDATE syntax.
// These helpers replicate the same logic using SQLite-compatible INSERT OR IGNORE.

// awardXPSQLite upserts a UserXP row and increments TotalXP for the given user.
// Returns the updated TotalXP.
func awardXPSQLite(ctx context.Context, db *gorm.DB, userID uint, xp int) (int, error) {
	err := db.WithContext(ctx).Exec(
		`INSERT OR IGNORE INTO user_xps (user_id, total_xp, streak, last_goal_date, updated_at)
		 VALUES (?, 0, 0, ?, ?)`,
		userID, time.Time{}, time.Now(),
	).Error
	if err != nil {
		return 0, fmt.Errorf("awardXPSQLite: ensure row: %w", err)
	}

	err = db.WithContext(ctx).Exec(
		`UPDATE user_xps SET total_xp = total_xp + ?, updated_at = ? WHERE user_id = ?`,
		xp, time.Now(), userID,
	).Error
	if err != nil {
		return 0, fmt.Errorf("awardXPSQLite: update xp: %w", err)
	}

	var userXP models.UserXP
	if err := db.WithContext(ctx).Where("user_id = ?", userID).First(&userXP).Error; err != nil {
		return 0, fmt.Errorf("awardXPSQLite: fetch: %w", err)
	}
	return userXP.TotalXP, nil
}

// leaderboardEntry holds a single leaderboard row.
type leaderboardEntry struct {
	UserID  uint
	Name    string
	TotalXP int
}

// getLeaderboardSQLite returns the top N users ranked by total XP descending.
func getLeaderboardSQLite(ctx context.Context, db *gorm.DB, limit int) ([]leaderboardEntry, error) {
	var rows []leaderboardEntry
	err := db.WithContext(ctx).
		Table("user_xps").
		Select("user_xps.user_id, users.name, user_xps.total_xp").
		Joins("JOIN users ON users.id = user_xps.user_id").
		Order("user_xps.total_xp DESC").
		Limit(limit).
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("getLeaderboardSQLite: %w", err)
	}
	return rows, nil
}

// ─── analyticsAdapter bridges curriculum.analyticsRecorder ───────────────────

// analyticsAdapter is a no-op analytics recorder used to satisfy the
// curriculum service's dependency without importing the full analytics package.
type analyticsAdapter struct{}

func (a *analyticsAdapter) RecordActivity(_ context.Context, _ curriculum.AnalyticsEvent) error {
	return nil
}

// ─── gamificationAdapter bridges curriculum.gamificationRecorder ─────────────

// gamificationAdapter wires the curriculum service to the SQLite-compatible
// XP award helper so that RecordCompletion triggers XP awards.
type gamificationAdapter struct {
	db     *gorm.DB
	xpGain int // XP to award per chapter completion (mirrors production mapping)
}

func (g *gamificationAdapter) AwardXP(ctx context.Context, userID uint, _ string) error {
	_, err := awardXPSQLite(ctx, g.db, userID, g.xpGain)
	return err
}

// ─── Test 1: Register → Login → Complete Chapter → XP Awarded → Leaderboard ──

// TestIntegration_RegisterLoginCompleteChapterXPLeaderboard exercises the full
// student engagement flow end-to-end:
//  1. Register a new user via the auth service.
//  2. Login and verify a JWT is returned.
//  3. Create a chapter in the DB.
//  4. Call curriculum.RecordCompletion (wired to analytics + gamification).
//  5. Verify XP was awarded (UserXP table).
//  6. Verify the leaderboard contains the user.
//
// Requirements: 1.1, 3.3, 9.1, 9.3
func TestIntegration_RegisterLoginCompleteChapterXPLeaderboard(t *testing.T) {
	db := newIntegrationDB(t)
	ctx := context.Background()

	// ── Step 1: Register ──────────────────────────────────────────────────────
	authSvc := auth.NewAuthService(db, testAuthConfig())
	pair, err := authSvc.Register(ctx, auth.RegisterRequest{
		Email:    "student@example.com",
		Password: "securepass1",
		Role:     "student",
		Name:     "Alice",
	})
	require.NoError(t, err, "Register should succeed")
	assert.NotEmpty(t, pair.AccessToken, "access token must be non-empty after register")
	assert.NotEmpty(t, pair.RefreshToken, "refresh token must be non-empty after register")

	// Fetch the created user's ID for later assertions.
	var user models.User
	require.NoError(t, db.Where("email = ?", "student@example.com").First(&user).Error)
	userID := user.ID

	// ── Step 2: Login ─────────────────────────────────────────────────────────
	loginPair, err := authSvc.Login(ctx, auth.LoginRequest{
		Email:    "student@example.com",
		Password: "securepass1",
	})
	require.NoError(t, err, "Login should succeed with correct credentials")
	assert.NotEmpty(t, loginPair.AccessToken, "access token must be non-empty after login")

	// ── Step 3: Create a chapter ──────────────────────────────────────────────
	chapter := models.Chapter{
		ID:      "cbse-8-math-ch1",
		Board:   "cbse",
		Class:   8,
		Subject: "math",
		Title:   "Algebra Basics",
		Content: "Introduction to algebra.",
	}
	require.NoError(t, db.Create(&chapter).Error, "chapter creation must succeed")

	// ── Step 4: Record chapter completion (wired to gamification) ─────────────
	const chapterXP = 50 // mirrors production xpMapping["chapter"]
	gamAdapter := &gamificationAdapter{db: db, xpGain: chapterXP}
	analyticsAdapter := &analyticsAdapter{}

	currSvc := curriculum.NewCurriculumServiceWithDeps(db, nil, analyticsAdapter, gamAdapter)
	err = currSvc.RecordCompletion(ctx, userID, chapter.ID, 0.85)
	require.NoError(t, err, "RecordCompletion should succeed")

	// ── Step 5: Verify XP was awarded ─────────────────────────────────────────
	var userXP models.UserXP
	require.NoError(t, db.Where("user_id = ?", userID).First(&userXP).Error,
		"UserXP row must exist after chapter completion")
	assert.Equal(t, chapterXP, userXP.TotalXP,
		"TotalXP must equal the chapter XP award (%d)", chapterXP)

	// ── Step 6: Verify leaderboard contains the user ──────────────────────────
	entries, err := getLeaderboardSQLite(ctx, db, 10)
	require.NoError(t, err, "leaderboard query must succeed")
	require.NotEmpty(t, entries, "leaderboard must have at least one entry")

	found := false
	for _, e := range entries {
		if e.UserID == userID {
			found = true
			assert.Equal(t, "Alice", e.Name, "leaderboard entry must have correct name")
			assert.Equal(t, chapterXP, e.TotalXP, "leaderboard entry must reflect awarded XP")
			break
		}
	}
	assert.True(t, found, "user must appear in the leaderboard after XP award")
}

// ─── Test 2: Start Mock Test → Timer Expires → Auto-Submit → Report ───────────

// TestIntegration_MockTestTimerAutoSubmit exercises the timed test flow:
//  1. Create a test with a 1-second time limit.
//  2. Start a test session.
//  3. Wait 2 seconds for the background timer goroutine to fire.
//  4. Verify the session status is "auto_submitted".
//
// Requirements: 5.2, 9.1
func TestIntegration_MockTestTimerAutoSubmit(t *testing.T) {
	db := newIntegrationDB(t)
	ctx := context.Background()

	// ── Step 1: Create a test with a 1-second time limit ──────────────────────
	svc := mocktest.NewMockTestService(db, nil)

	test, err := svc.CreateTest(ctx, mocktest.CreateTestRequest{
		Title:        "Quick Timer Test",
		Type:         "mcq",
		TimeLimitSec: 1,
	})
	require.NoError(t, err, "CreateTest should succeed")
	assert.NotZero(t, test.ID, "test ID must be assigned")

	// ── Step 2: Start the test session ────────────────────────────────────────
	// We need a user row so the foreign-key-like reference is valid.
	user := models.User{
		Email:        "timer-test@example.com",
		PasswordHash: "irrelevant",
		Role:         "student",
		Name:         "Bob",
	}
	require.NoError(t, db.Create(&user).Error)

	session, err := svc.StartTest(ctx, user.ID, test.ID)
	require.NoError(t, err, "StartTest should succeed")
	assert.Equal(t, "active", session.Status, "session must start as active")

	// ── Step 3: Wait for the background auto-submit goroutine ─────────────────
	// The timer is 1 second; we wait 2 seconds to give the goroutine time to run.
	time.Sleep(2 * time.Second)

	// ── Step 4: Verify the session was auto-submitted ─────────────────────────
	var updated models.TestSession
	require.NoError(t, db.First(&updated, session.ID).Error, "session must still exist")
	assert.Equal(t, "auto_submitted", updated.Status,
		"session status must be auto_submitted after timer expiry")
	assert.NotNil(t, updated.SubmittedAt,
		"SubmittedAt must be set when session is auto-submitted")
}
