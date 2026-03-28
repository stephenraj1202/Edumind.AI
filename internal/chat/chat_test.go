// Package chat_test contains unit tests for the Chat Tutor service.
// Requirements: 4.3, 4.4, 4.6
package chat_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	aiengine "ai-education-platform/internal/ai"
	"ai-education-platform/internal/chat"
	"ai-education-platform/internal/db/models"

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
	if err := db.AutoMigrate(&models.ChatSession{}, &models.ChatMessage{}); err != nil {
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
	// response to return on Complete
	response string
	// err to return on Complete (if non-nil, response is ignored)
	err error
	// lastMessages records the messages passed on the most recent Complete call
	lastMessages []aiengine.Message
}

func (m *mockProvider) Complete(_ context.Context, req aiengine.CompletionRequest) (*aiengine.CompletionResponse, error) {
	m.lastMessages = req.Messages
	if m.err != nil {
		return nil, m.err
	}
	return &aiengine.CompletionResponse{Content: m.response}, nil
}

func newService(t *testing.T, db *gorm.DB, provider *mockProvider) chat.ChatService {
	t.Helper()
	engine := aiengine.NewAIEngine(provider)
	return chat.NewChatService(db, engine)
}

// ─── Tests ────────────────────────────────────────────────────────────────────

// TestSendMessage_CreatesNewSession verifies that passing sessionID==0 creates a
// new session and returns its ID.
func TestSendMessage_CreatesNewSession(t *testing.T) {
	db := newTestDB(t)
	provider := &mockProvider{response: "Hello!"}
	svc := newService(t, db, provider)

	_, sessionID, err := svc.SendMessage(context.Background(), 1, 0, "Hi", "en")
	if err != nil {
		t.Fatalf("SendMessage: %v", err)
	}
	if sessionID == 0 {
		t.Fatal("expected a non-zero session ID to be returned")
	}

	// Confirm the session exists in the DB
	var session models.ChatSession
	if err := db.First(&session, sessionID).Error; err != nil {
		t.Fatalf("session not found in DB: %v", err)
	}
	if session.UserID != 1 {
		t.Errorf("expected UserID 1, got %d", session.UserID)
	}
}

// TestSendMessage_ContextPersistence verifies that on the 3rd message the AI
// provider receives all prior messages as context (Requirement 4.4).
func TestSendMessage_ContextPersistence(t *testing.T) {
	db := newTestDB(t)
	provider := &mockProvider{response: "reply"}
	svc := newService(t, db, provider)
	ctx := context.Background()

	// First message — creates the session
	_, sessionID, err := svc.SendMessage(ctx, 1, 0, "msg1", "en")
	if err != nil {
		t.Fatalf("1st SendMessage: %v", err)
	}

	// Second message
	if _, _, err := svc.SendMessage(ctx, 1, sessionID, "msg2", "en"); err != nil {
		t.Fatalf("2nd SendMessage: %v", err)
	}

	// Third message — capture what the provider receives
	if _, _, err := svc.SendMessage(ctx, 1, sessionID, "msg3", "en"); err != nil {
		t.Fatalf("3rd SendMessage: %v", err)
	}

	// The provider should have received: user:msg1, assistant:reply, user:msg2, assistant:reply, user:msg3
	msgs := provider.lastMessages
	if len(msgs) != 5 {
		t.Fatalf("expected 5 messages in context, got %d: %+v", len(msgs), msgs)
	}

	expected := []struct{ role, content string }{
		{"user", "msg1"},
		{"assistant", "reply"},
		{"user", "msg2"},
		{"assistant", "reply"},
		{"user", "msg3"},
	}
	for i, e := range expected {
		if msgs[i].Role != e.role || msgs[i].Content != e.content {
			t.Errorf("msg[%d]: want {%s %q}, got {%s %q}", i, e.role, e.content, msgs[i].Role, msgs[i].Content)
		}
	}
}

// TestSendMessage_AIError_ReturnsErrAIUnavailable verifies that an AI provider
// error is surfaced as ErrAIUnavailable (Requirement 4.6).
func TestSendMessage_AIError_ReturnsErrAIUnavailable(t *testing.T) {
	db := newTestDB(t)
	provider := &mockProvider{err: errors.New("upstream failure")}
	svc := newService(t, db, provider)

	_, _, err := svc.SendMessage(context.Background(), 1, 0, "hello", "en")
	if !errors.Is(err, chat.ErrAIUnavailable) {
		t.Errorf("expected ErrAIUnavailable, got %v", err)
	}
}

// TestSendMessage_CodeSnippet verifies that a message containing a code snippet
// is passed to the AI provider and a response is returned (Requirement 4.3).
func TestSendMessage_CodeSnippet(t *testing.T) {
	db := newTestDB(t)
	provider := &mockProvider{response: "The main function is the entry point."}
	svc := newService(t, db, provider)

	snippet := "```go\nfunc main() {}\n```"
	msg, _, err := svc.SendMessage(context.Background(), 1, 0, snippet, "en")
	if err != nil {
		t.Fatalf("SendMessage: %v", err)
	}

	// The provider must have received the snippet verbatim
	if len(provider.lastMessages) == 0 {
		t.Fatal("provider received no messages")
	}
	last := provider.lastMessages[len(provider.lastMessages)-1]
	if last.Content != snippet {
		t.Errorf("provider received %q, want %q", last.Content, snippet)
	}

	// The returned assistant message must contain the provider's response
	if msg == nil || msg.Content != provider.response {
		t.Errorf("expected assistant content %q, got %v", provider.response, msg)
	}
}

// TestEndSession_PersistsEndedAt verifies that EndSession sets a non-nil
// EndedAt timestamp in the database.
func TestEndSession_PersistsEndedAt(t *testing.T) {
	db := newTestDB(t)
	provider := &mockProvider{response: "ok"}
	svc := newService(t, db, provider)
	ctx := context.Background()

	_, sessionID, err := svc.SendMessage(ctx, 1, 0, "hi", "en")
	if err != nil {
		t.Fatalf("SendMessage: %v", err)
	}

	if err := svc.EndSession(ctx, 1, sessionID); err != nil {
		t.Fatalf("EndSession: %v", err)
	}

	var session models.ChatSession
	if err := db.First(&session, sessionID).Error; err != nil {
		t.Fatalf("fetch session: %v", err)
	}
	if session.EndedAt == nil {
		t.Error("expected EndedAt to be non-nil after EndSession")
	}
}

// TestEndSession_AlreadyEnded_ReturnsError verifies that calling EndSession
// twice returns ErrSessionEnded.
func TestEndSession_AlreadyEnded_ReturnsError(t *testing.T) {
	db := newTestDB(t)
	provider := &mockProvider{response: "ok"}
	svc := newService(t, db, provider)
	ctx := context.Background()

	_, sessionID, err := svc.SendMessage(ctx, 1, 0, "hi", "en")
	if err != nil {
		t.Fatalf("SendMessage: %v", err)
	}

	if err := svc.EndSession(ctx, 1, sessionID); err != nil {
		t.Fatalf("first EndSession: %v", err)
	}

	err = svc.EndSession(ctx, 1, sessionID)
	if !errors.Is(err, chat.ErrSessionEnded) {
		t.Errorf("expected ErrSessionEnded on second call, got %v", err)
	}
}
