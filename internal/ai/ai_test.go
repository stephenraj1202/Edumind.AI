package ai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"ai-education-platform/config"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// --- factory tests ---

func TestNewProviderFactory_KnownProviders(t *testing.T) {
	cases := []struct {
		provider string
	}{
		{"gemini"},
		{"claude"},
		{"openai"},
	}
	for _, tc := range cases {
		cfg := &config.AIConfig{Provider: tc.provider}
		p, err := NewProviderFactory(cfg)
		if err != nil {
			t.Errorf("provider %q: unexpected error: %v", tc.provider, err)
		}
		if p == nil {
			t.Errorf("provider %q: got nil adapter", tc.provider)
		}
	}
}

func TestNewProviderFactory_UnknownProvider(t *testing.T) {
	cfg := &config.AIConfig{Provider: "unknown"}
	_, err := NewProviderFactory(cfg)
	if err == nil {
		t.Fatal("expected error for unknown provider, got nil")
	}
}

// --- AIEngine tests ---

func TestNewAIEngine_DefaultTimeout(t *testing.T) {
	e := NewAIEngine(&GeminiAdapter{httpClient: &http.Client{}})
	if e.timeout != 10*time.Second {
		t.Errorf("expected 10s timeout, got %v", e.timeout)
	}
}

func TestAIEngine_Ask_ProviderError(t *testing.T) {
	e := NewAIEngine(&failAdapter{})
	_, err := e.Ask(context.Background(), CompletionRequest{})
	if err == nil {
		t.Fatal("expected error from adapter")
	}
	var aiErr *AIError
	if !errors.As(err, &aiErr) {
		t.Fatalf("expected *AIError, got %T: %v", err, err)
	}
	if aiErr.Code != "provider_error" {
		t.Errorf("expected code 'provider_error', got %q", aiErr.Code)
	}
}

// failAdapter always returns a non-timeout error.
type failAdapter struct{}

func (f *failAdapter) Complete(_ context.Context, _ CompletionRequest) (*CompletionResponse, error) {
	return nil, errors.New("simulated provider failure")
}

func TestAIEngine_Ask_Timeout(t *testing.T) {
	slow := &slowAdapter{}
	e := &AIEngine{provider: slow, timeout: 10 * time.Millisecond}

	_, err := e.Ask(context.Background(), CompletionRequest{})
	if err == nil {
		t.Fatal("expected timeout error")
	}
	var aiErr *AIError
	if !errors.As(err, &aiErr) {
		t.Fatalf("expected *AIError, got %T", err)
	}
	if aiErr.Code != "timeout" {
		t.Errorf("expected code 'timeout', got %q", aiErr.Code)
	}
}

// slowAdapter blocks until its context is cancelled.
type slowAdapter struct{}

func (s *slowAdapter) Complete(ctx context.Context, _ CompletionRequest) (*CompletionResponse, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

// --- AIError tests ---

func TestAIError_Error(t *testing.T) {
	e := &AIError{Code: "rate_limited", Message: "too many requests"}
	want := "ai error [rate_limited]: too many requests"
	if e.Error() != want {
		t.Errorf("got %q, want %q", e.Error(), want)
	}
}

// --- adapter HTTP tests ---

func TestGeminiAdapter_Complete_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]interface{}{
			"candidates": []map[string]interface{}{
				{"content": map[string]interface{}{
					"parts": []map[string]interface{}{{"text": "hello from gemini"}},
				}},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	// Patch the endpoint via a custom transport that redirects to the test server.
	a := &GeminiAdapter{
		apiKey:     "test-key",
		httpClient: testClientRedirectTo(srv.URL),
	}
	resp, err := a.Complete(context.Background(), CompletionRequest{
		Messages: []Message{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Content != "hello from gemini" {
		t.Errorf("got %q, want %q", resp.Content, "hello from gemini")
	}
}

func TestGeminiAdapter_Complete_NonOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad request", http.StatusBadRequest)
	}))
	defer srv.Close()

	a := &GeminiAdapter{apiKey: "k", httpClient: testClientRedirectTo(srv.URL)}
	_, err := a.Complete(context.Background(), CompletionRequest{Messages: []Message{{Role: "user", Content: "hi"}}})
	assertAIError(t, err, "provider_error")
}

func TestGeminiAdapter_Complete_DefaultMaxTokens(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		resp := map[string]interface{}{
			"candidates": []map[string]interface{}{
				{"content": map[string]interface{}{
					"parts": []map[string]interface{}{{"text": "ok"}},
				}},
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	a := &GeminiAdapter{apiKey: "k", httpClient: testClientRedirectTo(srv.URL)}
	// MaxTokens == 0 should default to 1024 without error
	_, err := a.Complete(context.Background(), CompletionRequest{Messages: []Message{{Role: "user", Content: "hi"}}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called {
		t.Error("server was not called")
	}
}

func TestClaudeAdapter_Complete_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") == "" {
			t.Error("missing x-api-key header")
		}
		if r.Header.Get("anthropic-version") != claudeVersion {
			t.Errorf("wrong anthropic-version: %s", r.Header.Get("anthropic-version"))
		}
		resp := map[string]interface{}{
			"content": []map[string]interface{}{{"text": "hello from claude"}},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	a := &ClaudeAdapter{apiKey: "test-key", httpClient: testClientRedirectTo(srv.URL)}
	resp, err := a.Complete(context.Background(), CompletionRequest{
		Messages: []Message{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Content != "hello from claude" {
		t.Errorf("got %q, want %q", resp.Content, "hello from claude")
	}
}

func TestClaudeAdapter_Complete_NonOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	}))
	defer srv.Close()

	a := &ClaudeAdapter{apiKey: "k", httpClient: testClientRedirectTo(srv.URL)}
	_, err := a.Complete(context.Background(), CompletionRequest{Messages: []Message{{Role: "user", Content: "hi"}}})
	assertAIError(t, err, "provider_error")
}

func TestOpenAIAdapter_Complete_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			t.Error("missing Authorization header")
		}
		resp := map[string]interface{}{
			"choices": []map[string]interface{}{
				{"message": map[string]interface{}{"content": "hello from openai"}},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	a := &OpenAIAdapter{apiKey: "test-key", httpClient: testClientRedirectTo(srv.URL)}
	resp, err := a.Complete(context.Background(), CompletionRequest{
		Messages: []Message{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Content != "hello from openai" {
		t.Errorf("got %q, want %q", resp.Content, "hello from openai")
	}
}

func TestOpenAIAdapter_Complete_NonOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "forbidden", http.StatusForbidden)
	}))
	defer srv.Close()

	a := &OpenAIAdapter{apiKey: "k", httpClient: testClientRedirectTo(srv.URL)}
	_, err := a.Complete(context.Background(), CompletionRequest{Messages: []Message{{Role: "user", Content: "hi"}}})
	assertAIError(t, err, "provider_error")
}

func TestOpenAIAdapter_Complete_SystemPrompt(t *testing.T) {
	var gotMessages []openaiMessage
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body openaiRequest
		json.NewDecoder(r.Body).Decode(&body)
		gotMessages = body.Messages
		resp := map[string]interface{}{
			"choices": []map[string]interface{}{
				{"message": map[string]interface{}{"content": "ok"}},
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	a := &OpenAIAdapter{apiKey: "k", httpClient: testClientRedirectTo(srv.URL)}
	_, err := a.Complete(context.Background(), CompletionRequest{
		SystemPrompt: "you are helpful",
		Messages:     []Message{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(gotMessages) < 2 {
		t.Fatalf("expected at least 2 messages (system + user), got %d", len(gotMessages))
	}
	if gotMessages[0].Role != "system" {
		t.Errorf("first message role = %q, want 'system'", gotMessages[0].Role)
	}
}

// --- helpers ---

// testClientRedirectTo returns an *http.Client whose transport rewrites all
// request URLs to point at baseURL (the httptest server), preserving the path.
func testClientRedirectTo(baseURL string) *http.Client {
	return &http.Client{
		Transport: &redirectTransport{base: baseURL},
	}
}

type redirectTransport struct {
	base string
}

func (t *redirectTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Replace scheme+host with the test server, keep path+query.
	req2 := req.Clone(req.Context())
	req2.URL.Scheme = "http"
	req2.URL.Host = req.URL.Host // will be overwritten below
	// Parse base to get host
	parsed, _ := http.NewRequest(http.MethodGet, t.base, nil)
	req2.URL.Host = parsed.URL.Host
	req2.URL.Scheme = parsed.URL.Scheme
	return http.DefaultTransport.RoundTrip(req2)
}

func assertAIError(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var aiErr *AIError
	if !errors.As(err, &aiErr) {
		t.Fatalf("expected *AIError, got %T: %v", err, err)
	}
	if aiErr.Code != code {
		t.Errorf("expected code %q, got %q", code, aiErr.Code)
	}
}

// --- property-based tests ---

// Feature: ai-education-platform, Property 2: When the configured provider times out, the engine always returns a structured error within 10 seconds and never hangs
// Validates: Requirements 11.2
func TestProperty2_AIProviderTimeout(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 20

	properties := gopter.NewProperties(parameters)

	properties.Property("timeout always returns *AIError{Code:\"timeout\"} within deadline",
		prop.ForAll(
			func(systemPrompt, content string, maxTokens int) bool {
				engine := &AIEngine{provider: &slowAdapter{}, timeout: 50 * time.Millisecond}
				req := CompletionRequest{
					SystemPrompt: systemPrompt,
					Messages:     []Message{{Role: "user", Content: content}},
					MaxTokens:    maxTokens,
				}

				start := time.Now()
				_, err := engine.Ask(context.Background(), req)
				elapsed := time.Since(start)

				if elapsed > 10*time.Second {
					return false
				}
				if err == nil {
					return false
				}
				var aiErr *AIError
				if !errors.As(err, &aiErr) {
					return false
				}
				return aiErr.Code == "timeout"
			},
			gen.AlphaString(),
			gen.AlphaString(),
			gen.IntRange(1, 4096),
		),
	)

	properties.TestingRun(t)
}
