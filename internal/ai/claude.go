package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const (
	claudeEndpoint = "https://api.anthropic.com/v1/messages"
	claudeModel    = "claude-3-haiku-20240307"
	claudeVersion  = "2023-06-01"
)

// claudeRequest is the JSON body sent to the Anthropic API.
type claudeRequest struct {
	Model     string          `json:"model"`
	MaxTokens int             `json:"max_tokens"`
	System    string          `json:"system,omitempty"`
	Messages  []claudeMessage `json:"messages"`
}

type claudeMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// claudeResponse is the JSON body returned by the Anthropic API.
type claudeResponse struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
}

// Complete sends a completion request to the Anthropic Claude API.
func (a *ClaudeAdapter) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	maxTokens := req.MaxTokens
	if maxTokens == 0 {
		maxTokens = 1024
	}

	messages := make([]claudeMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		messages = append(messages, claudeMessage{Role: m.Role, Content: m.Content})
	}

	body, err := json.Marshal(claudeRequest{
		Model:     claudeModel,
		MaxTokens: maxTokens,
		System:    req.SystemPrompt,
		Messages:  messages,
	})
	if err != nil {
		return nil, &AIError{Code: "provider_error", Message: fmt.Sprintf("claude: marshal request: %v", err)}
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, claudeEndpoint, bytes.NewReader(body))
	if err != nil {
		return nil, &AIError{Code: "provider_error", Message: fmt.Sprintf("claude: build request: %v", err)}
	}
	httpReq.Header.Set("x-api-key", a.apiKey)
	httpReq.Header.Set("anthropic-version", claudeVersion)
	httpReq.Header.Set("content-type", "application/json")

	resp, err := a.httpClient.Do(httpReq)
	if err != nil {
		return nil, &AIError{Code: "timeout", Message: fmt.Sprintf("claude: request failed: %v", err)}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &AIError{Code: "provider_error", Message: fmt.Sprintf("claude: read response: %v", err)}
	}

	if resp.StatusCode != http.StatusOK {
		return nil, &AIError{Code: "provider_error", Message: fmt.Sprintf("claude: status %d: %s", resp.StatusCode, string(respBody))}
	}

	var claudeResp claudeResponse
	if err := json.Unmarshal(respBody, &claudeResp); err != nil {
		return nil, &AIError{Code: "provider_error", Message: fmt.Sprintf("claude: parse response: %v", err)}
	}

	if len(claudeResp.Content) == 0 {
		return nil, &AIError{Code: "provider_error", Message: "claude: empty response"}
	}

	return &CompletionResponse{
		Content: claudeResp.Content[0].Text,
	}, nil
}
