package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const geminiEndpoint = "https://generativelanguage.googleapis.com/v1beta/models/gemini-2.5-flash:generateContent"

// geminiRequest is the JSON body sent to the Gemini API.
type geminiRequest struct {
	SystemInstruction *geminiSystemInstruction `json:"systemInstruction,omitempty"`
	Contents          []geminiContent          `json:"contents"`
	GenerationConfig  geminiGenerationConfig   `json:"generationConfig"`
}

type geminiSystemInstruction struct {
	Parts []geminiPart `json:"parts"`
}

type geminiGenerationConfig struct {
	MaxOutputTokens int     `json:"maxOutputTokens"`
	Temperature     float64 `json:"temperature"`
}

type geminiContent struct {
	Role  string       `json:"role"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

// geminiResponse is the JSON body returned by the Gemini API.
type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
		FinishReason string `json:"finishReason"`
	} `json:"candidates"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Status  string `json:"status"`
	} `json:"error,omitempty"`
}

// Complete sends a completion request to the Google Gemini API.
func (a *GeminiAdapter) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	maxTokens := req.MaxTokens
	if maxTokens == 0 {
		maxTokens = 1024
	}

	// Build contents — Gemini requires alternating user/model roles
	contents := make([]geminiContent, 0, len(req.Messages))
	for _, m := range req.Messages {
		// Gemini uses "model" not "assistant"
		role := m.Role
		if role == "assistant" {
			role = "model"
		}
		contents = append(contents, geminiContent{
			Role:  role,
			Parts: []geminiPart{{Text: m.Content}},
		})
	}

	gemReq := geminiRequest{
		Contents: contents,
		GenerationConfig: geminiGenerationConfig{
			MaxOutputTokens: maxTokens,
			Temperature:     0.7,
		},
	}

	// Attach system prompt via systemInstruction (supported in v1beta)
	if req.SystemPrompt != "" {
		gemReq.SystemInstruction = &geminiSystemInstruction{
			Parts: []geminiPart{{Text: req.SystemPrompt}},
		}
	}

	body, err := json.Marshal(gemReq)
	if err != nil {
		return nil, &AIError{Code: "provider_error", Message: fmt.Sprintf("gemini: marshal request: %v", err)}
	}

	url := geminiEndpoint + "?key=" + a.apiKey
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, &AIError{Code: "provider_error", Message: fmt.Sprintf("gemini: build request: %v", err)}
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := a.httpClient.Do(httpReq)
	if err != nil {
		return nil, &AIError{Code: "timeout", Message: fmt.Sprintf("gemini: request failed: %v", err)}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &AIError{Code: "provider_error", Message: fmt.Sprintf("gemini: read response: %v", err)}
	}

	if resp.StatusCode != http.StatusOK {
		// Try to extract a clean error message
		var errResp geminiResponse
		if jsonErr := json.Unmarshal(respBody, &errResp); jsonErr == nil && errResp.Error != nil {
			return nil, &AIError{Code: "provider_error", Message: fmt.Sprintf("gemini: %s (%d)", errResp.Error.Message, errResp.Error.Code)}
		}
		return nil, &AIError{Code: "provider_error", Message: fmt.Sprintf("gemini: status %d: %s", resp.StatusCode, string(respBody))}
	}

	var geminiResp geminiResponse
	if err := json.Unmarshal(respBody, &geminiResp); err != nil {
		return nil, &AIError{Code: "provider_error", Message: fmt.Sprintf("gemini: parse response: %v", err)}
	}

	if len(geminiResp.Candidates) == 0 || len(geminiResp.Candidates[0].Content.Parts) == 0 {
		return nil, &AIError{Code: "provider_error", Message: "gemini: empty response — check API quota or content filters"}
	}

	return &CompletionResponse{
		Content: geminiResp.Candidates[0].Content.Parts[0].Text,
	}, nil
}
