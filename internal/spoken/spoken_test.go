// Package spoken_test contains unit tests for the Spoken English service.
// Requirements: 6.2, 6.3, 6.4
package spoken_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	aiengine "ai-education-platform/internal/ai"
	"ai-education-platform/internal/db/models"
	"ai-education-platform/internal/spoken"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ─── Test helpers ─────────────────────────────────────────────────────────────

func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open in-memory sqlite: %v", err)
	}
	if err := db.AutoMigrate(&models.SpokenSession{}); err != nil {
		t.Fatalf("migrate schema: %v", err)
	}
	t.Cleanup(func() {
		sqlDB, _ := db.DB()
		if sqlDB != nil {
			sqlDB.Close()
		}
	})
	return db
}

// mockProvider is a controllable AIProvider for tests.
type mockProvider struct {
	response string
	err      error
}

func (m *mockProvider) Complete(_ context.Context, req aiengine.CompletionRequest) (*aiengine.CompletionResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &aiengine.CompletionResponse{Content: m.response}, nil
}

func newService(t *testing.T, db *gorm.DB, provider *mockProvider) spoken.SpokenEnglishService {
	t.Helper()
	engine := aiengine.NewAIEngine(provider)
	return spoken.NewSpokenEnglishService(db, engine)
}

// ─── TranscribeAudio tests ────────────────────────────────────────────────────

// TestTranscribeAudio_EmptyData_ReturnsError verifies that passing empty audio
// data returns ErrEmptyTranscription (Requirement 6.1).
func TestTranscribeAudio_EmptyData_ReturnsError(t *testing.T) {
	db := newTestDB(t)
	svc := newService(t, db, &mockProvider{response: ""})

	_, err := svc.TranscribeAudio(context.Background(), []byte{}, "audio/wav")
	if err == nil {
		t.Fatal("expected error for empty audio data, got nil")
	}
	if !errors.Is(err, spoken.ErrEmptyTranscription) {
		t.Errorf("want ErrEmptyTranscription, got %v", err)
	}
}

// TestTranscribeAudio_NonEmpty_ReturnsTranscription verifies that non-empty audio
// bytes return a non-empty transcription string (Requirement 6.1).
func TestTranscribeAudio_NonEmpty_ReturnsTranscription(t *testing.T) {
	db := newTestDB(t)
	svc := newService(t, db, &mockProvider{response: ""})

	transcription, err := svc.TranscribeAudio(context.Background(), []byte("fake audio data"), "audio/wav")
	if err != nil {
		t.Fatalf("TranscribeAudio: %v", err)
	}
	if transcription == "" {
		t.Error("expected non-empty transcription, got empty string")
	}
}

// ─── AnalyzeFluency tests ─────────────────────────────────────────────────────

// TestAnalyzeFluency_ParsesScoresFromAIResponse verifies that valid JSON from the
// AI engine is parsed into structured scores (Requirement 6.2).
func TestAnalyzeFluency_ParsesScoresFromAIResponse(t *testing.T) {
	db := newTestDB(t)
	aiResp := `{"pronunciation": 75, "grammar": 80, "fluency": 70, "suggestions": ["Work on vowel sounds.", "Use more complex sentences."]}`
	svc := newService(t, db, &mockProvider{response: aiResp})

	score, err := svc.AnalyzeFluency(context.Background(), "I goes to the market yesterday.")
	if err != nil {
		t.Fatalf("AnalyzeFluency: %v", err)
	}

	if score.Pronunciation != 75 {
		t.Errorf("Pronunciation: want 75, got %v", score.Pronunciation)
	}
	if score.Grammar != 80 {
		t.Errorf("Grammar: want 80, got %v", score.Grammar)
	}
	if score.Fluency != 70 {
		t.Errorf("Fluency: want 70, got %v", score.Fluency)
	}
}

// TestAnalyzeFluency_SuggestionsNonEmpty verifies that suggestions are always
// returned (Requirement 6.3).
func TestAnalyzeFluency_SuggestionsNonEmpty(t *testing.T) {
	db := newTestDB(t)
	aiResp := `{"pronunciation": 60, "grammar": 65, "fluency": 55, "suggestions": ["Slow down your speech."]}`
	svc := newService(t, db, &mockProvider{response: aiResp})

	score, err := svc.AnalyzeFluency(context.Background(), "Hello world.")
	if err != nil {
		t.Fatalf("AnalyzeFluency: %v", err)
	}
	if len(score.Suggestions) == 0 {
		t.Error("expected non-empty suggestions, got none")
	}
}

// TestAnalyzeFluency_EmptySuggestionsFromAI_FallsBackToDefault verifies that
// when the AI returns an empty suggestions array, a default suggestion is used
// (Requirement 6.3).
func TestAnalyzeFluency_EmptySuggestionsFromAI_FallsBackToDefault(t *testing.T) {
	db := newTestDB(t)
	aiResp := `{"pronunciation": 60, "grammar": 65, "fluency": 55, "suggestions": []}`
	svc := newService(t, db, &mockProvider{response: aiResp})

	score, err := svc.AnalyzeFluency(context.Background(), "Hello world.")
	if err != nil {
		t.Fatalf("AnalyzeFluency: %v", err)
	}
	if len(score.Suggestions) == 0 {
		t.Error("expected fallback suggestion when AI returns empty array")
	}
}

// TestAnalyzeFluency_ScoresClamped verifies that out-of-range scores are clamped
// to [0, 100] (Requirement 6.2).
func TestAnalyzeFluency_ScoresClamped(t *testing.T) {
	db := newTestDB(t)
	aiResp := `{"pronunciation": 150, "grammar": -10, "fluency": 200, "suggestions": ["Try again."]}`
	svc := newService(t, db, &mockProvider{response: aiResp})

	score, err := svc.AnalyzeFluency(context.Background(), "Some text.")
	if err != nil {
		t.Fatalf("AnalyzeFluency: %v", err)
	}
	if score.Pronunciation != 100 {
		t.Errorf("Pronunciation should be clamped to 100, got %v", score.Pronunciation)
	}
	if score.Grammar != 0 {
		t.Errorf("Grammar should be clamped to 0, got %v", score.Grammar)
	}
	if score.Fluency != 100 {
		t.Errorf("Fluency should be clamped to 100, got %v", score.Fluency)
	}
}

// TestAnalyzeFluency_AIError_ReturnsDefaultScore verifies that an AI engine
// error results in a default score with a generic suggestion (Requirement 6.2).
func TestAnalyzeFluency_AIError_ReturnsDefaultScore(t *testing.T) {
	db := newTestDB(t)
	svc := newService(t, db, &mockProvider{err: fmt.Errorf("provider unavailable")})

	score, err := svc.AnalyzeFluency(context.Background(), "Some text.")
	if err != nil {
		t.Fatalf("expected no error on AI failure, got %v", err)
	}
	if len(score.Suggestions) == 0 {
		t.Error("expected a generic suggestion on AI error")
	}
	// Default scores should be non-zero (50 each)
	if score.Pronunciation == 0 && score.Grammar == 0 && score.Fluency == 0 {
		t.Error("expected non-zero default scores on AI error")
	}
}

// TestAnalyzeFluency_InvalidJSON_ReturnsDefaultScore verifies that unparseable
// AI responses fall back to the default score.
func TestAnalyzeFluency_InvalidJSON_ReturnsDefaultScore(t *testing.T) {
	db := newTestDB(t)
	svc := newService(t, db, &mockProvider{response: "not valid json at all"})

	score, err := svc.AnalyzeFluency(context.Background(), "Some text.")
	if err != nil {
		t.Fatalf("expected no error on bad JSON, got %v", err)
	}
	if len(score.Suggestions) == 0 {
		t.Error("expected a generic suggestion on parse failure")
	}
}

// TestAnalyzeFluency_JSONInMarkdownFence verifies that JSON wrapped in markdown
// code fences is correctly extracted and parsed.
func TestAnalyzeFluency_JSONInMarkdownFence(t *testing.T) {
	db := newTestDB(t)
	aiResp := "```json\n{\"pronunciation\": 85, \"grammar\": 90, \"fluency\": 88, \"suggestions\": [\"Great job!\"]}\n```"
	svc := newService(t, db, &mockProvider{response: aiResp})

	score, err := svc.AnalyzeFluency(context.Background(), "I am speaking clearly.")
	if err != nil {
		t.Fatalf("AnalyzeFluency: %v", err)
	}
	if score.Pronunciation != 85 {
		t.Errorf("Pronunciation: want 85, got %v", score.Pronunciation)
	}
}

// ─── SaveSession tests ────────────────────────────────────────────────────────

// TestSaveSession_PersistsToDatabase verifies that SaveSession stores the session
// with the correct user ID and scores (Requirement 6.4).
func TestSaveSession_PersistsToDatabase(t *testing.T) {
	db := newTestDB(t)
	svc := newService(t, db, &mockProvider{response: ""})

	suggestionsJSON, _ := json.Marshal([]string{"Practice daily."})
	session := models.SpokenSession{
		Transcription: "I goes to the market.",
		Pronunciation: 72,
		Grammar:       65,
		Fluency:       68,
		Suggestions:   string(suggestionsJSON),
	}

	if err := svc.SaveSession(context.Background(), 42, session); err != nil {
		t.Fatalf("SaveSession: %v", err)
	}

	var saved models.SpokenSession
	if err := db.First(&saved).Error; err != nil {
		t.Fatalf("fetch saved session: %v", err)
	}

	if saved.UserID != 42 {
		t.Errorf("UserID: want 42, got %d", saved.UserID)
	}
	if saved.Transcription != "I goes to the market." {
		t.Errorf("Transcription mismatch: got %q", saved.Transcription)
	}
	if saved.Pronunciation != 72 {
		t.Errorf("Pronunciation: want 72, got %v", saved.Pronunciation)
	}
	if saved.Grammar != 65 {
		t.Errorf("Grammar: want 65, got %v", saved.Grammar)
	}
	if saved.Fluency != 68 {
		t.Errorf("Fluency: want 68, got %v", saved.Fluency)
	}
}
