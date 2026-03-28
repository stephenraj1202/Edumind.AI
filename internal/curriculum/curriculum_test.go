package curriculum

import (
	"context"
	"testing"

	"ai-education-platform/internal/ai"
	"ai-education-platform/internal/db/models"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// mockAIProvider always returns a fixed re-explanation string.
type mockAIProvider struct{}

func (m *mockAIProvider) Complete(_ context.Context, _ ai.CompletionRequest) (*ai.CompletionResponse, error) {
	return &ai.CompletionResponse{Content: "Here is a simpler re-explanation of the concept."}, nil
}

// setupTestDB creates an in-memory SQLite DB with the required tables and a seed chapter + question.
func setupTestDB(t *testing.T) (*gorm.DB, string) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}

	if err := db.AutoMigrate(&models.Chapter{}, &models.Question{}, &models.ChapterProgress{}); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	chapterID := "test-chapter-1"
	chapter := models.Chapter{
		ID:      chapterID,
		Board:   "cbse",
		Class:   8,
		Subject: "math",
		Title:   "Algebra Basics",
		Content: "Introduction to algebra.",
	}
	db.Create(&chapter)

	question := models.Question{
		ChapterID:  chapterID,
		Type:       "mcq",
		Difficulty: "easy",
		Body:       "What is x if x + 2 = 5?",
		Options:    `["1","2","3","4"]`,
		Answer:     "3",
	}
	db.Create(&question)

	return db, chapterID
}

// Feature: ai-education-platform, Property 3: For any session where accuracy falls below 50%, a re-explanation is always surfaced before the next question
func TestProperty3_AdaptiveDifficultyReExplanation(t *testing.T) {
	db, chapterID := setupTestDB(t)

	aiEngine := ai.NewAIEngine(&mockAIProvider{})
	svc := NewCurriculumService(db, aiEngine)

	properties := gopter.NewProperties(gopter.DefaultTestParametersWithSeed(42))
	properties.Property(
		"GetNextQuestion always returns non-empty ReExplanation when sessionAccuracy < 0.5",
		prop.ForAll(
			func(accuracy float64) bool {
				resp, err := svc.GetNextQuestion(context.Background(), chapterID, accuracy, nil)
				if err != nil {
					return false
				}
				// A question must exist and re-explanation must be non-empty
				return resp != nil && resp.ReExplanation != ""
			},
			// Generate accuracy values in [0, 0.49]
			gen.Float64Range(0.0, 0.49),
		),
	)
	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// TestProperty_AdaptDifficulty_Easy validates: for any accuracy in [0, 0.499], AdaptDifficulty returns "easy"
// Validates: Requirements 3.6
func TestProperty_AdaptDifficulty_Easy(t *testing.T) {
	svc := &curriculumService{}

	properties := gopter.NewProperties(gopter.DefaultTestParametersWithSeed(1))
	properties.Property(
		"AdaptDifficulty returns easy for accuracy in [0, 0.499]",
		prop.ForAll(
			func(accuracy float64) bool {
				return svc.AdaptDifficulty(accuracy) == DifficultyEasy
			},
			gen.Float64Range(0.0, 0.499),
		),
	)
	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// TestProperty_AdaptDifficulty_Medium validates: for any accuracy in [0.5, 0.7], AdaptDifficulty returns "medium"
// Validates: Requirements 3.6
func TestProperty_AdaptDifficulty_Medium(t *testing.T) {
	svc := &curriculumService{}

	properties := gopter.NewProperties(gopter.DefaultTestParametersWithSeed(2))
	properties.Property(
		"AdaptDifficulty returns medium for accuracy in [0.5, 0.7]",
		prop.ForAll(
			func(accuracy float64) bool {
				return svc.AdaptDifficulty(accuracy) == DifficultyMedium
			},
			gen.Float64Range(0.5, 0.7),
		),
	)
	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// TestProperty_AdaptDifficulty_Hard validates: for any accuracy in (0.7, 1.0], AdaptDifficulty returns "hard"
// Validates: Requirements 3.6
func TestProperty_AdaptDifficulty_Hard(t *testing.T) {
	svc := &curriculumService{}

	properties := gopter.NewProperties(gopter.DefaultTestParametersWithSeed(3))
	properties.Property(
		"AdaptDifficulty returns hard for accuracy in (0.7, 1.0]",
		prop.ForAll(
			func(accuracy float64) bool {
				return svc.AdaptDifficulty(accuracy) == DifficultyHard
			},
			gen.Float64Range(0.700001, 1.0),
		),
	)
	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
