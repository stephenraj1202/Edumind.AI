package db

import (
	"fmt"
	"log"

	"ai-education-platform/internal/db/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Connect opens a GORM connection to MySQL using the provided DSN.
func Connect(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("db: failed to open connection: %w", err)
	}
	return db, nil
}

// Migrate runs auto-migrations for all core entities.
func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		// Auth
		&models.User{},
		&models.RefreshToken{},
		// Curriculum
		&models.Chapter{},
		&models.Question{},
		&models.ChapterProgress{},
		// Chat
		&models.ChatSession{},
		&models.ChatMessage{},
		// Mock Tests
		&models.Test{},
		&models.TestSession{},
		&models.TestResult{},
		// Spoken English
		&models.SpokenSession{},
		// Career
		&models.CareerProfile{},
		&models.InterviewQuestion{},
		&models.CareerCodingResult{},
		// Bookmarks & Notes
		&models.Bookmark{},
		&models.Note{},
		// Gamification
		&models.UserXP{},
		&models.Badge{},
		&models.UserBadge{},
		&models.DailyGoalProgress{},
		// Analytics
		&models.ActivityLog{},
		&models.DailyStudySummary{},
		// Notifications
		&models.Notification{},
	); err != nil {
		return err
	}

	// Ensure question_ids column exists on tests table (migration from many2many to JSON).
	// AutoMigrate won't add it if the table already existed with the old schema.
	if !db.Migrator().HasColumn(&models.Test{}, "QuestionIDs") {
		if err := db.Exec("ALTER TABLE tests ADD COLUMN IF NOT EXISTS question_ids TEXT").Error; err != nil {
			// MySQL < 8.0 doesn't support IF NOT EXISTS on ALTER TABLE — ignore duplicate column error
			log.Printf("db: question_ids column migration: %v (may already exist)", err)
		}
	}

	return nil
}
