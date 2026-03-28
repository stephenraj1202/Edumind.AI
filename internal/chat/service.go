// Package chat implements the AI-powered chat tutor feature.
// Requirements: 4.1, 4.3, 4.4, 4.5
package chat

import (
	"context"
	"errors"
	"fmt"
	"time"

	aiengine "ai-education-platform/internal/ai"
	"ai-education-platform/internal/db/models"

	"gorm.io/gorm"
)

// Sentinel errors
var (
	ErrSessionNotFound = errors.New("chat: session not found")
	ErrSessionEnded    = errors.New("chat: session already ended")
	ErrUnauthorized    = errors.New("chat: session does not belong to user")
	ErrAIUnavailable   = errors.New("chat: AI engine unavailable, please retry")
)

// ChatService defines the business logic for the chat tutor.
type ChatService interface {
	// SendMessage creates a session if sessionID==0, loads prior messages for context,
	// calls the AI engine, saves both user and assistant messages, and returns the assistant message.
	// language specifies the response language (e.g. "en", "hi", "ta"). Requirement 4.1, 4.2, 4.4
	SendMessage(ctx context.Context, userID uint, sessionID uint, content string, language string) (*models.ChatMessage, uint, error)

	// EndSession marks the session as ended and persists the timestamp.
	// Requirement 4.3
	EndSession(ctx context.Context, userID uint, sessionID uint) error

	// GetSession returns the session and all its messages.
	// Requirement 4.5
	GetSession(ctx context.Context, userID uint, sessionID uint) (*models.ChatSession, []models.ChatMessage, error)
}

type chatService struct {
	db *gorm.DB
	ai *aiengine.AIEngine
}

// NewChatService constructs a ChatService backed by the given DB and AI engine.
func NewChatService(db *gorm.DB, ai *aiengine.AIEngine) ChatService {
	return &chatService{db: db, ai: ai}
}

// SendMessage implements ChatService.
func (s *chatService) SendMessage(ctx context.Context, userID uint, sessionID uint, content string, language string) (*models.ChatMessage, uint, error) {
	// Create a new session if none provided (Requirement 4.1)
	if sessionID == 0 {
		session := models.ChatSession{UserID: userID, CreatedAt: time.Now()}
		if err := s.db.WithContext(ctx).Create(&session).Error; err != nil {
			return nil, 0, err
		}
		sessionID = session.ID
	} else {
		// Validate session ownership
		var session models.ChatSession
		if err := s.db.WithContext(ctx).First(&session, sessionID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, 0, ErrSessionNotFound
			}
			return nil, 0, err
		}
		if session.UserID != userID {
			return nil, 0, ErrUnauthorized
		}
		if session.EndedAt != nil {
			return nil, 0, ErrSessionEnded
		}
	}

	// Load prior messages for conversation context (Requirement 4.4)
	var priorMessages []models.ChatMessage
	if err := s.db.WithContext(ctx).
		Where("session_id = ?", sessionID).
		Order("created_at asc").
		Find(&priorMessages).Error; err != nil {
		return nil, 0, err
	}

	// Persist the user message
	userMsg := models.ChatMessage{
		SessionID: sessionID,
		Role:      "user",
		Content:   content,
		CreatedAt: time.Now(),
	}
	if err := s.db.WithContext(ctx).Create(&userMsg).Error; err != nil {
		return nil, 0, err
	}

	// Build conversation history for the AI engine
	aiMessages := make([]aiengine.Message, 0, len(priorMessages)+1)
	for _, m := range priorMessages {
		aiMessages = append(aiMessages, aiengine.Message{Role: m.Role, Content: m.Content})
	}
	aiMessages = append(aiMessages, aiengine.Message{Role: "user", Content: content})

	// Guard: AI engine may be nil if no provider is configured
	if s.ai == nil {
		assistantMsg := models.ChatMessage{
			SessionID: sessionID,
			Role:      "assistant",
			Content:   "⚠️ AI Tutor is currently unavailable. The Gemini API key needs to be enabled at console.cloud.google.com, or switch the provider to 'claude' or 'openai' in config.ini.",
			CreatedAt: time.Now(),
		}
		if err := s.db.WithContext(ctx).Create(&assistantMsg).Error; err != nil {
			return nil, sessionID, err
		}
		return &assistantMsg, sessionID, nil
	}

	// Call AI engine — Ask already enforces a 10s timeout (Requirement 4.5)
	resp, err := s.ai.Ask(ctx, aiengine.CompletionRequest{
		SystemPrompt: fmt.Sprintf(`You are EduMind AI, an expert educational tutor for CBSE and Matriculation board students (Class 1–12) and professionals preparing for careers.

Your role:
- Explain concepts clearly with real-world examples suited to the student's level
- Break down complex topics step by step
- Use analogies, diagrams (in text), and mnemonics to aid memory
- For math/science: show full working with each step explained
- For languages: correct grammar gently and explain the rule
- For career questions: give practical, actionable advice
- Encourage students warmly — learning is a journey
- If a question is unclear, ask a clarifying question
- Keep answers focused and appropriately detailed (not too long, not too short)
- Respond in %s language when possible

Always end with a follow-up question or encouragement to keep the student engaged.`, language),
		Messages:  aiMessages,
		MaxTokens: 1024,
	})
	if err != nil {
		// Requirement 4.6: wrap AI errors so the handler can return a user-friendly retry response
		var aiErr *aiengine.AIError
		if errors.As(err, &aiErr) {
			return nil, sessionID, ErrAIUnavailable
		}
		return nil, sessionID, err
	}

	// Persist the assistant message
	assistantMsg := models.ChatMessage{
		SessionID: sessionID,
		Role:      "assistant",
		Content:   resp.Content,
		CreatedAt: time.Now(),
	}
	if err := s.db.WithContext(ctx).Create(&assistantMsg).Error; err != nil {
		return nil, sessionID, err
	}

	return &assistantMsg, sessionID, nil
}

// EndSession implements ChatService.
func (s *chatService) EndSession(ctx context.Context, userID uint, sessionID uint) error {
	var session models.ChatSession
	if err := s.db.WithContext(ctx).First(&session, sessionID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrSessionNotFound
		}
		return err
	}
	if session.UserID != userID {
		return ErrUnauthorized
	}
	if session.EndedAt != nil {
		return ErrSessionEnded
	}

	now := time.Now()
	session.EndedAt = &now
	return s.db.WithContext(ctx).Save(&session).Error
}

// GetSession implements ChatService.
func (s *chatService) GetSession(ctx context.Context, userID uint, sessionID uint) (*models.ChatSession, []models.ChatMessage, error) {
	var session models.ChatSession
	if err := s.db.WithContext(ctx).First(&session, sessionID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, ErrSessionNotFound
		}
		return nil, nil, err
	}
	if session.UserID != userID {
		return nil, nil, ErrUnauthorized
	}

	var messages []models.ChatMessage
	if err := s.db.WithContext(ctx).
		Where("session_id = ?", sessionID).
		Order("created_at asc").
		Find(&messages).Error; err != nil {
		return nil, nil, err
	}

	return &session, messages, nil
}
