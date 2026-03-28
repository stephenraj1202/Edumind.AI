// Package models defines all GORM data models for the AI Education Platform.
// All database interactions use GORM parameterized queries (Requirement 12.4).
package models

import "time"

// ─── Auth ────────────────────────────────────────────────────────────────────

type User struct {
	ID           uint   `gorm:"primaryKey"`
	Email        string `gorm:"type:varchar(191);uniqueIndex;not null"`
	PasswordHash string
	GoogleID     string `gorm:"type:varchar(191);index"`
	Role         string `gorm:"not null"` // "student" | "professional"
	Name         string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type RefreshToken struct {
	ID        uint   `gorm:"primaryKey"`
	UserID    uint   `gorm:"index;not null"`
	Token     string `gorm:"type:varchar(191);uniqueIndex;not null"`
	ExpiresAt time.Time
	CreatedAt time.Time
}

// ─── Curriculum ───────────────────────────────────────────────────────────────

type Chapter struct {
	ID            string `gorm:"primaryKey" json:"id"` // e.g. "cbse-8-math-ch3"
	Board         string `json:"board"`                // "cbse" | "matriculation"
	Class         int    `json:"class"`
	Subject       string `json:"subject"`
	Title         string `json:"title"`
	Content       string `gorm:"type:text" json:"content"`
	RevisionNotes string `gorm:"type:text" json:"revision_notes"`
	OrderIndex    int    `json:"order_index"`
}

type Question struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	ChapterID  string `gorm:"index" json:"chapter_id"`
	Type       string `json:"type"`       // "mcq" | "written"
	Difficulty string `json:"difficulty"` // "easy" | "medium" | "hard"
	Body       string `gorm:"type:text" json:"body"`
	Options    string `gorm:"type:json" json:"options"` // JSON array for MCQ
	Answer     string `gorm:"type:text" json:"answer"`
}

type ChapterProgress struct {
	ID          uint   `gorm:"primaryKey"`
	UserID      uint   `gorm:"index"`
	ChapterID   string `gorm:"index"`
	Accuracy    float64
	Completed   bool
	CompletedAt time.Time
}

// ─── Chat Tutor ───────────────────────────────────────────────────────────────

type ChatSession struct {
	ID        uint `gorm:"primaryKey"`
	UserID    uint `gorm:"index"`
	CreatedAt time.Time
	EndedAt   *time.Time
}

type ChatMessage struct {
	ID        uint   `gorm:"primaryKey"`
	SessionID uint   `gorm:"index"`
	Role      string // "user" | "assistant"
	Content   string `gorm:"type:text"`
	CreatedAt time.Time
}

// ─── Mock Tests ───────────────────────────────────────────────────────────────

type Test struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Title        string    `json:"title"`
	Type         string    `json:"type"` // "mcq" | "written" | "coding"
	SubjectID    string    `json:"subject_id"`
	TimeLimitSec int       `json:"time_limit_sec"`
	QuestionIDs  string    `gorm:"type:json" json:"-"` // JSON array of question IDs — not exposed directly
	CreatedAt    time.Time `json:"created_at"`
}

type TestSession struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	UserID      uint       `gorm:"index" json:"user_id"`
	TestID      uint       `gorm:"index" json:"test_id"`
	StartedAt   time.Time  `json:"started_at"`
	SubmittedAt *time.Time `json:"submitted_at"`
	Answers     string     `gorm:"type:json" json:"-"` // map[questionID]answer
	Status      string     `json:"status"`             // "active" | "submitted" | "auto_submitted"
}

type TestResult struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	SessionID    uint      `gorm:"uniqueIndex" json:"session_id"`
	UserID       uint      `gorm:"index" json:"user_id"`
	Score        float64   `json:"score"`
	TimeTakenSec int       `json:"time_taken_sec"`
	Report       string    `gorm:"type:json" json:"report"`
	WeakAreas    string    `gorm:"type:json" json:"weak_areas"`
	CreatedAt    time.Time `json:"created_at"`
}

// ─── Spoken English ───────────────────────────────────────────────────────────

type SpokenSession struct {
	ID            uint   `gorm:"primaryKey"`
	UserID        uint   `gorm:"index"`
	Transcription string `gorm:"type:text"`
	Pronunciation float64
	Grammar       float64
	Fluency       float64
	Suggestions   string `gorm:"type:json"`
	CreatedAt     time.Time
}

// ─── Career ───────────────────────────────────────────────────────────────────

type CareerProfile struct {
	ID            uint `gorm:"primaryKey"`
	UserID        uint `gorm:"uniqueIndex"`
	TargetRole    string
	CurrentSkills string `gorm:"type:json"` // []string
	UpdatedAt     time.Time
}

type InterviewQuestion struct {
	ID         uint   `gorm:"primaryKey"`
	Industry   string `gorm:"index"`
	Role       string `gorm:"index"`
	Body       string `gorm:"type:text"`
	Answer     string `gorm:"type:text"`
	Difficulty string
}

// CareerCodingResult records a coding test result toward a professional's career progress.
// Requirement 7.7
type CareerCodingResult struct {
	ID           uint    `gorm:"primaryKey"`
	UserID       uint    `gorm:"index;not null"`
	TestResultID uint    `gorm:"index;not null"`
	Score        float64 // 0.0 – 1.0
	CreatedAt    time.Time
}

// ─── Bookmarks & Notes ────────────────────────────────────────────────────────

type Bookmark struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"index" json:"user_id"`
	ContentType string    `json:"content_type"` // "chapter" | "question" | "lesson"
	ContentID   string    `json:"content_id"`
	CreatedAt   time.Time `json:"created_at"`
}

type Note struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index" json:"user_id"`
	ChapterID string    `gorm:"index" json:"chapter_id"`
	Body      string    `gorm:"type:text" json:"body"`
	Tags      string    `gorm:"type:json" json:"tags"` // []string
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ─── Gamification ─────────────────────────────────────────────────────────────

type UserXP struct {
	ID           uint `gorm:"primaryKey"`
	UserID       uint `gorm:"uniqueIndex"`
	TotalXP      int
	Streak       int
	LastGoalDate time.Time
	UpdatedAt    time.Time
}

type Badge struct {
	ID          uint   `gorm:"primaryKey"`
	Code        string `gorm:"type:varchar(191);uniqueIndex"`
	Name        string
	Description string
	XPThreshold int
}

type UserBadge struct {
	ID        uint `gorm:"primaryKey"`
	UserID    uint `gorm:"index"`
	BadgeID   uint
	AwardedAt time.Time
}

// DailyGoalProgress tracks a user's daily activity count and goal completion.
// Requirements 9.4, 9.6
type DailyGoalProgress struct {
	ID      uint      `gorm:"primaryKey"`
	UserID  uint      `gorm:"uniqueIndex:idx_user_date"`
	Date    time.Time `gorm:"uniqueIndex:idx_user_date;type:date"`
	Count   int
	GoalMet bool
}

// ─── Analytics ────────────────────────────────────────────────────────────────

type ActivityLog struct {
	ID           uint `gorm:"primaryKey"`
	UserID       uint `gorm:"index"`
	ActivityType string
	SubjectID    string
	TopicID      string
	Correct      bool
	DurationSec  int
	CreatedAt    time.Time
}

type DailyStudySummary struct {
	ID               uint      `gorm:"primaryKey"`
	UserID           uint      `gorm:"index"`
	Date             time.Time `gorm:"index"`
	TotalSec         int
	SubjectBreakdown string `gorm:"type:json"`
}

// ─── Notifications ────────────────────────────────────────────────────────────

type Notification struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index" json:"user_id"`
	Type      string    `json:"type"` // "reminder" | "badge" | "streak"
	Message   string    `json:"message"`
	Read      bool      `json:"read"`
	CreatedAt time.Time `json:"created_at"`
}
