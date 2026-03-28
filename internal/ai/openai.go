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
	openaiEndpoint = "https://api.openai.com/v1/chat/completions"
	openaiModel    = "gpt-4o-mini"
)

// openaiRequest is the JSON body sent to the OpenAI API.
type openaiRequest struct {
	Model     string          `json:"model"`
	Messages  []openaiMessage `json:"messages"`
	MaxTokens int             `json:"max_tokens"`
}

type openaiMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// openaiResponse is the JSON body returned by the OpenAI API.
type openaiResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// Complete sends a completion request to the OpenAI API.
func (a *OpenAIAdapter) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	maxTokens := req.MaxTokens
	if maxTokens == 0 {
		maxTokens = 1024
	}

	messages := make([]openaiMessage, 0, len(req.Messages)+1)
	if req.SystemPrompt != "" {
		messages = append(messages, openaiMessage{Role: "system", Content: req.SystemPrompt})
	}
	for _, m := range req.Messages {
		messages = append(messages, openaiMessage{Role: m.Role, Content: m.Content})
	}

	body, err := json.Marshal(openaiRequest{
		Model:     openaiModel,
		Messages:  messages,
		MaxTokens: maxTokens,
	})
	if err != nil {
		return nil, &AIError{Code: "provider_error", Message: fmt.Sprintf("openai: marshal request: %v", err)}
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, openaiEndpoint, bytes.NewReader(body))
	if err != nil {
		return nil, &AIError{Code: "provider_error", Message: fmt.Sprintf("openai: build request: %v", err)}
	}
	httpReq.Header.Set("Authorization", "Bearer "+a.apiKey)
	httpReq.Header.Set("content-type", "application/json")

	resp, err := a.httpClient.Do(httpReq)
	if err != nil {
		return nil, &AIError{Code: "timeout", Message: fmt.Sprintf("openai: request failed: %v", err)}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &AIError{Code: "provider_error", Message: fmt.Sprintf("openai: read response: %v", err)}
	}

	if resp.StatusCode != http.StatusOK {
		return nil, &AIError{Code: "provider_error", Message: fmt.Sprintf("openai: status %d: %s", resp.StatusCode, string(respBody))}
	}

	var openaiResp openaiResponse
	if err := json.Unmarshal(respBody, &openaiResp); err != nil {
		return nil, &AIError{Code: "provider_error", Message: fmt.Sprintf("openai: parse response: %v", err)}
	}

	if len(openaiResp.Choices) == 0 {
		return nil, &AIError{Code: "provider_error", Message: "openai: empty response"}
	}

	return &CompletionResponse{
		Content: openaiResp.Choices[0].Message.Content,
	}, nil
}
