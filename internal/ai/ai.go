package ai

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"ai-education-platform/config"
)

// ErrNotImplemented is returned by stub adapters until real implementations land in task 4.2.
var ErrNotImplemented = errors.New("ai: provider not implemented")

// Message represents a single turn in a conversation.
type Message struct {
	Role    string // "user" | "assistant"
	Content string
}

// CompletionRequest is the input to an AI provider call.
type CompletionRequest struct {
	SystemPrompt string
	Messages     []Message
	MaxTokens    int
}

// TokenUsage tracks token consumption for a single call.
type TokenUsage struct {
	PromptTokens     int
	CompletionTokens int
}

// CompletionResponse is the output from an AI provider call.
type CompletionResponse struct {
	Content string
	Usage   TokenUsage
}

// AIError is a structured error returned by AIEngine.
type AIError struct {
	Code    string // "timeout" | "provider_error" | "rate_limited"
	Message string
}

func (e *AIError) Error() string {
	return fmt.Sprintf("ai error [%s]: %s", e.Code, e.Message)
}

// AIProvider is the interface every provider adapter must satisfy.
type AIProvider interface {
	Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error)
}

// AIEngine wraps an AIProvider with a configurable timeout.
type AIEngine struct {
	provider AIProvider
	timeout  time.Duration
}

// NewAIEngine returns an AIEngine with a 30-second default timeout.
func NewAIEngine(provider AIProvider) *AIEngine {
	return &AIEngine{
		provider: provider,
		timeout:  30 * time.Second,
	}
}

// Ask calls the underlying provider with a bounded context timeout.
// It returns a structured AIError on timeout or provider failure.
func (e *AIEngine) Ask(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, e.timeout)
	defer cancel()

	resp, err := e.provider.Complete(ctx, req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, &AIError{Code: "timeout", Message: "provider call exceeded timeout"}
		}
		return nil, &AIError{Code: "provider_error", Message: err.Error()}
	}
	return resp, nil
}

// NewProviderFactory reads cfg.Provider and returns the matching AIProvider adapter.
// Returns an error for unknown provider values.
func NewProviderFactory(cfg *config.AIConfig) (AIProvider, error) {
	client := &http.Client{}
	switch cfg.Provider {
	case "gemini":
		return &GeminiAdapter{apiKey: cfg.GeminiAPIKey, httpClient: client}, nil
	case "claude":
		return &ClaudeAdapter{apiKey: cfg.ClaudeAPIKey, httpClient: client}, nil
	case "openai":
		return &OpenAIAdapter{apiKey: cfg.OpenAIAPIKey, httpClient: client}, nil
	default:
		return nil, fmt.Errorf("ai: unknown provider %q (must be gemini, claude, or openai)", cfg.Provider)
	}
}

// ---------------------------------------------------------------------------
// Provider adapter structs — Complete methods live in gemini.go, claude.go, openai.go
// ---------------------------------------------------------------------------

// GeminiAdapter calls the Google Gemini REST API.
type GeminiAdapter struct {
	apiKey     string
	httpClient *http.Client
}

// ClaudeAdapter calls the Anthropic Claude REST API.
type ClaudeAdapter struct {
	apiKey     string
	httpClient *http.Client
}

// OpenAIAdapter calls the OpenAI REST API.
type OpenAIAdapter struct {
	apiKey     string
	httpClient *http.Client
}
