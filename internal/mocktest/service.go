// Package mocktest implements the mock test feature.
package mocktest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	aiengine "ai-education-platform/internal/ai"
	"ai-education-platform/internal/db/models"

	"gorm.io/gorm"
)

var (
	ErrTestNotFound     = errors.New("mocktest: test not found")
	ErrSessionNotFound  = errors.New("mocktest: session not found")
	ErrAlreadySubmitted = errors.New("mocktest: session already submitted")
)

type CreateTestRequest struct {
	Title        string
	Type         string
	SubjectID    string
	TimeLimitSec int
	QuestionIDs  []uint
}

type Answer struct {
	QuestionID uint   `json:"question_id"`
	Answer     string `json:"answer"`
}

// TestWithQuestions is the runtime representation of a test with its questions loaded.
type TestWithQuestions struct {
	models.Test
	Questions []models.Question
}

type MockTestService interface {
	CreateTest(ctx context.Context, req CreateTestRequest) (*models.Test, error)
	GetTest(ctx context.Context, testID uint) (*TestWithQuestions, error)
	ListTests(ctx context.Context) ([]models.Test, error)
	StartTest(ctx context.Context, userID, testID uint) (*models.TestSession, error)
	SubmitTest(ctx context.Context, sessionID uint, answers []Answer) (*models.TestResult, error)
	GetResult(ctx context.Context, resultID uint) (*models.TestResult, error)
	AutoSubmit(ctx context.Context, sessionID uint) error
}

type mockTestService struct {
	db        *gorm.DB
	ai        *aiengine.AIEngine
	career    careerRecorder
	analytics analyticsRecorder
}

type careerRecorder interface {
	RecordCareerProgress(ctx context.Context, userID uint, testResult *models.TestResult) error
}

type analyticsRecorder interface {
	RecordActivity(ctx context.Context, event AnalyticsEvent) error
}

type AnalyticsEvent struct {
	UserID       uint
	ActivityType string
	SubjectID    string
	TopicID      string
	Correct      bool
	DurationSec  int
}

func NewMockTestService(db *gorm.DB, ai *aiengine.AIEngine) MockTestService {
	return &mockTestService{db: db, ai: ai}
}

func NewMockTestServiceWithDeps(db *gorm.DB, ai *aiengine.AIEngine, career careerRecorder, analytics analyticsRecorder) MockTestService {
	return &mockTestService{db: db, ai: ai, career: career, analytics: analytics}
}

func NewMockTestServiceWithCareer(db *gorm.DB, ai *aiengine.AIEngine, career careerRecorder) MockTestService {
	return &mockTestService{db: db, ai: ai, career: career}
}

func (s *mockTestService) ListTests(ctx context.Context) ([]models.Test, error) {
	var tests []models.Test
	if err := s.db.WithContext(ctx).Order("created_at DESC").Find(&tests).Error; err != nil {
		return nil, err
	}
	return tests, nil
}

// loadQuestions fetches the Question rows for a Test by decoding its QuestionIDs JSON.
func (s *mockTestService) loadQuestions(ctx context.Context, test *models.Test) ([]models.Question, error) {
	if test.QuestionIDs == "" || test.QuestionIDs == "null" || test.QuestionIDs == "[]" {
		return []models.Question{}, nil
	}
	var ids []uint
	if err := json.Unmarshal([]byte(test.QuestionIDs), &ids); err != nil || len(ids) == 0 {
		return []models.Question{}, nil
	}
	var questions []models.Question
	if err := s.db.WithContext(ctx).Where("id IN ?", ids).Find(&questions).Error; err != nil {
		return nil, err
	}
	return questions, nil
}

func (s *mockTestService) GetTest(ctx context.Context, testID uint) (*TestWithQuestions, error) {
	var test models.Test
	if err := s.db.WithContext(ctx).First(&test, testID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTestNotFound
		}
		return nil, err
	}
	questions, err := s.loadQuestions(ctx, &test)
	if err != nil {
		return nil, err
	}
	return &TestWithQuestions{Test: test, Questions: questions}, nil
}

func (s *mockTestService) CreateTest(ctx context.Context, req CreateTestRequest) (*models.Test, error) {
	var questionIDs []uint

	if len(req.QuestionIDs) > 0 {
		questionIDs = req.QuestionIDs
	} else {
		// Auto-select up to 10 questions
		q := s.db.WithContext(ctx).Model(&models.Question{})
		if req.SubjectID != "" {
			q = q.Joins("JOIN chapters ON chapters.id = questions.chapter_id").
				Where("chapters.subject = ?", req.SubjectID)
		}
		var questions []models.Question
		if err := q.Order("RAND()").Limit(10).Find(&questions).Error; err != nil {
			return nil, err
		}
		for _, qq := range questions {
			questionIDs = append(questionIDs, qq.ID)
		}
	}

	idsJSON, _ := json.Marshal(questionIDs)

	test := models.Test{
		Title:        req.Title,
		Type:         req.Type,
		SubjectID:    req.SubjectID,
		TimeLimitSec: req.TimeLimitSec,
		QuestionIDs:  string(idsJSON),
		CreatedAt:    time.Now(),
	}
	if err := s.db.WithContext(ctx).Create(&test).Error; err != nil {
		return nil, err
	}
	return &test, nil
}

func (s *mockTestService) StartTest(ctx context.Context, userID, testID uint) (*models.TestSession, error) {
	var test models.Test
	if err := s.db.WithContext(ctx).First(&test, testID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTestNotFound
		}
		return nil, err
	}

	session := models.TestSession{
		UserID:    userID,
		TestID:    testID,
		StartedAt: time.Now(),
		Status:    "active",
		Answers:   "{}",
	}
	if err := s.db.WithContext(ctx).Create(&session).Error; err != nil {
		return nil, err
	}

	if test.TimeLimitSec > 0 {
		sessionID := session.ID
		duration := time.Duration(test.TimeLimitSec) * time.Second
		go func() {
			time.Sleep(duration)
			_ = s.AutoSubmit(context.Background(), sessionID)
		}()
	}
	return &session, nil
}

func (s *mockTestService) AutoSubmit(ctx context.Context, sessionID uint) error {
	var session models.TestSession
	if err := s.db.WithContext(ctx).First(&session, sessionID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrSessionNotFound
		}
		return err
	}
	if session.Status != "active" {
		return nil
	}
	now := time.Now()
	return s.db.WithContext(ctx).Model(&session).Updates(map[string]interface{}{
		"status": "auto_submitted", "submitted_at": now,
	}).Error
}

func (s *mockTestService) SubmitTest(ctx context.Context, sessionID uint, answers []Answer) (*models.TestResult, error) {
	var session models.TestSession
	if err := s.db.WithContext(ctx).First(&session, sessionID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}
	if session.Status != "active" {
		return nil, ErrAlreadySubmitted
	}

	var test models.Test
	if err := s.db.WithContext(ctx).First(&test, session.TestID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTestNotFound
		}
		return nil, err
	}

	questions, err := s.loadQuestions(ctx, &test)
	if err != nil {
		return nil, err
	}

	answerMap := make(map[uint]string, len(answers))
	for _, a := range answers {
		answerMap[a.QuestionID] = a.Answer
	}

	type questionReport struct {
		QuestionID uint    `json:"question_id"`
		Correct    bool    `json:"correct"`
		Score      float64 `json:"score"`
	}

	var report []questionReport
	var totalScore float64
	var weakAreas []string

	for _, q := range questions {
		userAnswer := answerMap[q.ID]
		var qScore float64

		switch test.Type {
		case "mcq":
			if userAnswer == q.Answer {
				qScore = 1.0
			}
		default:
			if s.ai != nil {
				aiCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
				prompt := fmt.Sprintf(
					"Question: %s\n\nExpected answer: %s\n\nStudent answer: %s\n\n"+
						"Score from 0 to 1. Return JSON only: {\"score\": <float>}",
					q.Body, q.Answer, userAnswer,
				)
				resp, aiErr := s.ai.Ask(aiCtx, aiengine.CompletionRequest{
					SystemPrompt: "You are an exam evaluator. Respond only with valid JSON.",
					Messages:     []aiengine.Message{{Role: "user", Content: prompt}},
					MaxTokens:    128,
				})
				cancel()
				if aiErr == nil {
					var aiResult struct {
						Score float64 `json:"score"`
					}
					if jsonErr := json.Unmarshal([]byte(resp.Content), &aiResult); jsonErr == nil {
						qScore = aiResult.Score
					}
				}
			}
		}

		report = append(report, questionReport{QuestionID: q.ID, Correct: qScore >= 0.5, Score: qScore})
		totalScore += qScore
		if qScore < 0.5 {
			weakAreas = append(weakAreas, q.Body)
		}
	}

	var finalScore float64
	if len(questions) > 0 {
		finalScore = totalScore / float64(len(questions))
	}

	timeTaken := int(time.Since(session.StartedAt).Seconds())
	reportJSON, _ := json.Marshal(report)
	weakJSON, _ := json.Marshal(weakAreas)

	result := models.TestResult{
		SessionID:    sessionID,
		UserID:       session.UserID,
		Score:        finalScore,
		TimeTakenSec: timeTaken,
		Report:       string(reportJSON),
		WeakAreas:    string(weakJSON),
		CreatedAt:    time.Now(),
	}
	if err := s.db.WithContext(ctx).Create(&result).Error; err != nil {
		return nil, err
	}

	now := time.Now()
	s.db.WithContext(ctx).Model(&session).Updates(map[string]any{
		"status": "submitted", "submitted_at": now,
	})

	if s.analytics != nil {
		_ = s.analytics.RecordActivity(ctx, AnalyticsEvent{
			UserID: session.UserID, ActivityType: "test_submitted",
			Correct: finalScore >= 0.5, DurationSec: timeTaken,
		})
	} else {
		log.Printf("[analytics] test_submitted user_id=%d score=%.4f", session.UserID, finalScore)
	}

	if test.Type == "coding" && s.career != nil {
		_ = s.career.RecordCareerProgress(ctx, session.UserID, &result)
	}

	return &result, nil
}

func (s *mockTestService) GetResult(ctx context.Context, resultID uint) (*models.TestResult, error) {
	var result models.TestResult
	if err := s.db.WithContext(ctx).First(&result, resultID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}
	return &result, nil
}
