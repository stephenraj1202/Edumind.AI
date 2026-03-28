package curriculum

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"ai-education-platform/internal/ai"
	"ai-education-platform/internal/db/models"

	"gorm.io/gorm"
)

// analyticsRecorder is a minimal interface so curriculum doesn't import the full analytics package.
// Requirement 3.3
type analyticsRecorder interface {
	RecordActivity(ctx context.Context, event AnalyticsEvent) error
}

// AnalyticsEvent mirrors analytics.ActivityEvent to avoid a direct import.
type AnalyticsEvent struct {
	UserID       uint
	ActivityType string
	SubjectID    string
	TopicID      string
	Correct      bool
	DurationSec  int
}

// gamificationRecorder is a minimal interface so curriculum doesn't import the full gamification package.
// Requirement 9.1
type gamificationRecorder interface {
	AwardXP(ctx context.Context, userID uint, activity string) error
}

// Difficulty represents the question difficulty level.
type Difficulty string

const (
	DifficultyEasy   Difficulty = "easy"
	DifficultyMedium Difficulty = "medium"
	DifficultyHard   Difficulty = "hard"
)

// RevisionNotes wraps the revision notes text for a chapter.
type RevisionNotes struct {
	ChapterID string
	Content   string
}

// NextQuestionResponse is returned by GetNextQuestion.
type NextQuestionResponse struct {
	Question      *models.Question `json:"question"`
	ReExplanation string           `json:"re_explanation,omitempty"`
	Difficulty    Difficulty       `json:"difficulty"`
}

// CurriculumService defines the curriculum engine interface.
type CurriculumService interface {
	GetChapter(ctx context.Context, board, class, subject, chapterID string) (*models.Chapter, error)
	GetPracticeQuestions(ctx context.Context, chapterID string, difficulty Difficulty) ([]models.Question, error)
	RecordCompletion(ctx context.Context, userID uint, chapterID string, accuracy float64) error
	GetRevisionNotes(ctx context.Context, chapterID string) (*RevisionNotes, error)
	AdaptDifficulty(sessionAccuracy float64) Difficulty
	GetNextQuestion(ctx context.Context, chapterID string, sessionAccuracy float64, answeredIDs []uint) (*NextQuestionResponse, error)
	ListChapters(ctx context.Context, board, class, subject string) ([]models.Chapter, error)
}

type curriculumService struct {
	db              *gorm.DB
	ai              *ai.AIEngine
	analyticsRec    analyticsRecorder
	gamificationRec gamificationRecorder
}

// NewCurriculumService returns a CurriculumService backed by the given DB and AI engine.
func NewCurriculumService(db *gorm.DB, aiEngine *ai.AIEngine) CurriculumService {
	return &curriculumService{db: db, ai: aiEngine}
}

// NewCurriculumServiceWithDeps returns a CurriculumService wired to analytics and gamification.
// Requirements: 3.3, 9.1
func NewCurriculumServiceWithDeps(db *gorm.DB, aiEngine *ai.AIEngine, analytics analyticsRecorder, gamification gamificationRecorder) CurriculumService {
	return &curriculumService{db: db, ai: aiEngine, analyticsRec: analytics, gamificationRec: gamification}
}

// GetChapter fetches a chapter by ID. If Content is empty, it calls the AI engine
// to generate an explanation and stores it back to the DB.
func (s *curriculumService) GetChapter(ctx context.Context, board, class, subject, chapterID string) (*models.Chapter, error) {
	var chapter models.Chapter
	if err := s.db.WithContext(ctx).First(&chapter, "id = ?", chapterID).Error; err != nil {
		return nil, fmt.Errorf("curriculum: chapter %q not found: %w", chapterID, err)
	}

	if chapter.Content == "" && s.ai != nil {
		prompt := fmt.Sprintf(
			"You are an expert teacher. Provide a clear, engaging lesson explanation for the chapter titled %q (Board: %s, Subject: %s). Keep it concise and suitable for students.",
			chapter.Title, chapter.Board, chapter.Subject,
		)
		resp, err := s.ai.Ask(ctx, ai.CompletionRequest{
			SystemPrompt: "You are a helpful AI tutor for school students.",
			Messages: []ai.Message{
				{Role: "user", Content: prompt},
			},
			MaxTokens: 512,
		})
		if err != nil {
			log.Printf("curriculum: AI explanation failed for chapter %s: %v", chapterID, err)
			// Provide a static fallback so the chapter is still usable
			chapter.Content = fmt.Sprintf(
				"Welcome to %s!\n\nThis chapter covers key concepts in %s for %s students. "+
					"Work through the practice questions below to test your understanding. "+
					"Use the AI Tutor (🧠) to ask specific questions about any topic in this chapter.",
				chapter.Title, chapter.Subject, chapter.Board,
			)
		} else {
			chapter.Content = resp.Content
			s.db.WithContext(ctx).Model(&chapter).Update("content", resp.Content)
		}
	} else if chapter.Content == "" {
		chapter.Content = fmt.Sprintf(
			"Welcome to %s!\n\nWork through the practice questions below to test your understanding. "+
				"Use the AI Tutor (🧠) to ask specific questions about any topic in this chapter.",
			chapter.Title,
		)
	}

	return &chapter, nil
}

// GetPracticeQuestions returns questions for a chapter.
// Tries the requested difficulty first, falls back to all difficulties if none found.
func (s *curriculumService) GetPracticeQuestions(ctx context.Context, chapterID string, difficulty Difficulty) ([]models.Question, error) {
	var questions []models.Question
	// Try exact difficulty first
	if err := s.db.WithContext(ctx).
		Where("chapter_id = ? AND difficulty = ?", chapterID, string(difficulty)).
		Find(&questions).Error; err != nil {
		return nil, fmt.Errorf("curriculum: fetch questions for chapter %q: %w", chapterID, err)
	}
	// Fall back to any difficulty if none found at the requested level
	if len(questions) == 0 {
		if err := s.db.WithContext(ctx).
			Where("chapter_id = ?", chapterID).
			Find(&questions).Error; err != nil {
			return nil, fmt.Errorf("curriculum: fetch questions for chapter %q: %w", chapterID, err)
		}
	}
	return questions, nil
}

// RecordCompletion upserts a ChapterProgress record and logs an analytics event stub.
func (s *curriculumService) RecordCompletion(ctx context.Context, userID uint, chapterID string, accuracy float64) error {
	now := time.Now()

	// Try to update an existing record first.
	tx := s.db.WithContext(ctx).Model(&models.ChapterProgress{}).
		Where("user_id = ? AND chapter_id = ?", userID, chapterID).
		Updates(map[string]any{
			"accuracy":     accuracy,
			"completed":    true,
			"completed_at": now,
		})
	if tx.Error != nil {
		return fmt.Errorf("curriculum: record completion for user %d chapter %s: %w", userID, chapterID, tx.Error)
	}

	// No existing row — insert a new one.
	if tx.RowsAffected == 0 {
		progress := models.ChapterProgress{
			UserID:      userID,
			ChapterID:   chapterID,
			Accuracy:    accuracy,
			Completed:   true,
			CompletedAt: now,
		}
		if err := s.db.WithContext(ctx).Create(&progress).Error; err != nil {
			return fmt.Errorf("curriculum: create completion for user %d chapter %s: %w", userID, chapterID, err)
		}
	}

	// Notify Analytics_Engine about the chapter completion. Requirement 3.3
	if s.analyticsRec != nil {
		if err := s.analyticsRec.RecordActivity(ctx, AnalyticsEvent{
			UserID:       userID,
			ActivityType: "chapter_completed",
			TopicID:      chapterID,
			Correct:      accuracy >= 0.5,
		}); err != nil {
			log.Printf("[analytics] RecordActivity failed for user %d chapter %s: %v", userID, chapterID, err)
		}
	} else {
		log.Printf("[analytics] chapter_completed user_id=%d chapter_id=%s accuracy=%.2f", userID, chapterID, accuracy)
	}

	// Award XP via Gamification_Service. Requirement 9.1
	if s.gamificationRec != nil {
		if err := s.gamificationRec.AwardXP(ctx, userID, "chapter"); err != nil {
			log.Printf("[gamification] AwardXP failed for user %d chapter %s: %v", userID, chapterID, err)
		}
	}

	return nil
}

// GetRevisionNotes returns the revision notes for a chapter.
func (s *curriculumService) GetRevisionNotes(ctx context.Context, chapterID string) (*RevisionNotes, error) {
	var chapter models.Chapter
	if err := s.db.WithContext(ctx).Select("id, revision_notes").First(&chapter, "id = ?", chapterID).Error; err != nil {
		return nil, fmt.Errorf("curriculum: revision notes for chapter %q not found: %w", chapterID, err)
	}
	return &RevisionNotes{ChapterID: chapter.ID, Content: chapter.RevisionNotes}, nil
}

// AdaptDifficulty returns "hard" if accuracy > 0.7, "easy" if < 0.5, else "medium".
func (s *curriculumService) AdaptDifficulty(sessionAccuracy float64) Difficulty {
	switch {
	case sessionAccuracy > 0.7:
		return DifficultyHard
	case sessionAccuracy < 0.5:
		return DifficultyEasy
	default:
		return DifficultyMedium
	}
}

// GetNextQuestion picks the next unanswered question at the adapted difficulty.
// If none exist at that difficulty, it falls back to any unanswered question.
// When sessionAccuracy < 0.5 it also asks the AI engine for a re-explanation.
func (s *curriculumService) GetNextQuestion(ctx context.Context, chapterID string, sessionAccuracy float64, answeredIDs []uint) (*NextQuestionResponse, error) {
	difficulty := s.AdaptDifficulty(sessionAccuracy)

	question, err := s.nextUnanswered(ctx, chapterID, string(difficulty), answeredIDs)
	if err != nil {
		return nil, err
	}

	// Fall back to any difficulty if nothing found at the adapted level.
	if question == nil {
		question, err = s.nextUnanswered(ctx, chapterID, "", answeredIDs)
		if err != nil {
			return nil, err
		}
	}

	resp := &NextQuestionResponse{
		Question:   question,
		Difficulty: difficulty,
	}

	// Generate re-explanation when accuracy is low.
	if sessionAccuracy < 0.5 && s.ai != nil {
		var chapter models.Chapter
		if dbErr := s.db.WithContext(ctx).Select("id, title, board, subject, content").First(&chapter, "id = ?", chapterID).Error; dbErr == nil {
			prompt := fmt.Sprintf(
				"The student is struggling with the chapter %q (Board: %s, Subject: %s). Re-explain the core concept in a simpler, clearer way to help them improve.",
				chapter.Title, chapter.Board, chapter.Subject,
			)
			aiResp, aiErr := s.ai.Ask(ctx, ai.CompletionRequest{
				SystemPrompt: "You are a patient AI tutor helping a struggling student.",
				Messages:     []ai.Message{{Role: "user", Content: prompt}},
				MaxTokens:    512,
			})
			if aiErr != nil {
				log.Printf("curriculum: re-explanation AI call failed for chapter %s: %v", chapterID, aiErr)
			} else {
				resp.ReExplanation = aiResp.Content
			}
		}
	}

	return resp, nil
}

// nextUnanswered fetches the first question for a chapter not in answeredIDs.
func (s *curriculumService) nextUnanswered(ctx context.Context, chapterID, difficulty string, answeredIDs []uint) (*models.Question, error) {
	q := s.db.WithContext(ctx).Where("chapter_id = ?", chapterID)
	if difficulty != "" {
		q = q.Where("difficulty = ?", difficulty)
	}
	if len(answeredIDs) > 0 {
		q = q.Where("id NOT IN ?", answeredIDs)
	}
	var question models.Question
	if err := q.First(&question).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("curriculum: fetch next question for chapter %q: %w", chapterID, err)
	}
	return &question, nil
}

// ListChapters returns chapters filtered by optional board, class (as string), and subject.
func (s *curriculumService) ListChapters(ctx context.Context, board, classStr, subject string) ([]models.Chapter, error) {
	q := s.db.WithContext(ctx).Model(&models.Chapter{})
	if board != "" {
		q = q.Where("board = ?", board)
	}
	if classStr != "" {
		q = q.Where("class = ?", classStr)
	}
	if subject != "" {
		q = q.Where("subject = ?", subject)
	}
	var chapters []models.Chapter
	if err := q.Order("board, class, subject, order_index").Find(&chapters).Error; err != nil {
		return nil, fmt.Errorf("curriculum: list chapters: %w", err)
	}
	return chapters, nil
}
