package openai

import (
	"testing"

	"github.com/stevenmolina22/gopher-gateway/internal/types"
)

func ptr[T any](v T) *T { return &v }

func TestToOpenAIRequest(t *testing.T) {
	temp := 0.7
	maxTok := 100
	topP := 0.9
	req := &types.ChatCompletionRequest{
		Model: "gpt-4",
		Messages: []types.Message{
			{Role: "system", Content: "be helpful"},
			{Role: "user", Content: "hello"},
		},
		Temperature: &temp,
		MaxTokens:   &maxTok,
		TopP:        &topP,
		Stop:        []string{"END"},
	}

	got := ToOpenAIRequest(req)

	if got.Model != "gpt-4" {
		t.Errorf("Model = %q, want %q", got.Model, "gpt-4")
	}
	if len(got.Messages) != 2 {
		t.Fatalf("Messages len = %d, want 2", len(got.Messages))
	}
	if got.Messages[0].Role != "system" || got.Messages[0].Content != "be helpful" {
		t.Errorf("Messages[0] = %+v", got.Messages[0])
	}
	if got.Messages[1].Role != "user" || got.Messages[1].Content != "hello" {
		t.Errorf("Messages[1] = %+v", got.Messages[1])
	}
	if got.Temperature == nil || *got.Temperature != 0.7 {
		t.Errorf("Temperature = %v, want 0.7", got.Temperature)
	}
	if got.MaxTokens == nil || *got.MaxTokens != 100 {
		t.Errorf("MaxTokens = %v, want 100", got.MaxTokens)
	}
	if got.TopP == nil || *got.TopP != 0.9 {
		t.Errorf("TopP = %v, want 0.9", got.TopP)
	}
	if len(got.Stop) != 1 || got.Stop[0] != "END" {
		t.Errorf("Stop = %v, want [END]", got.Stop)
	}
}

func TestToOpenAIRequest_MinimalFields(t *testing.T) {
	req := &types.ChatCompletionRequest{
		Model: "gpt-3.5-turbo",
		Messages: []types.Message{
			{Role: "user", Content: "hi"},
		},
	}

	got := ToOpenAIRequest(req)

	if got.Temperature != nil {
		t.Errorf("Temperature should be nil, got %v", got.Temperature)
	}
	if got.MaxTokens != nil {
		t.Errorf("MaxTokens should be nil, got %v", got.MaxTokens)
	}
	if got.TopP != nil {
		t.Errorf("TopP should be nil, got %v", got.TopP)
	}
	if len(got.Stop) != 0 {
		t.Errorf("Stop should be empty, got %v", got.Stop)
	}
}

func TestToGatewayResponse(t *testing.T) {
	resp := &Response{
		ID:      "chatcmpl-abc123",
		Object:  "chat.completion",
		Created: 1700000000,
		Model:   "gpt-4",
		Choices: []Choice{
			{
				Index:        0,
				Message:      Message{Role: "assistant", Content: "Hello!"},
				FinishReason: "stop",
			},
		},
		Usage: &Usage{
			PromptTokens:     10,
			CompletionTokens: 5,
			TotalTokens:      15,
		},
	}

	got := ToGatewayResponse(resp)

	if got.ID != "chatcmpl-abc123" {
		t.Errorf("ID = %q", got.ID)
	}
	if got.Object != "chat.completion" {
		t.Errorf("Object = %q", got.Object)
	}
	if got.Created != 1700000000 {
		t.Errorf("Created = %d", got.Created)
	}
	if got.Model != "gpt-4" {
		t.Errorf("Model = %q", got.Model)
	}
	if len(got.Choices) != 1 {
		t.Fatalf("Choices len = %d", len(got.Choices))
	}
	if got.Choices[0].Message.Content != "Hello!" {
		t.Errorf("Choices[0].Message.Content = %q", got.Choices[0].Message.Content)
	}
	if got.Choices[0].FinishReason != "stop" {
		t.Errorf("FinishReason = %q", got.Choices[0].FinishReason)
	}
	if got.Usage == nil {
		t.Fatal("Usage is nil")
	}
	if got.Usage.PromptTokens != 10 || got.Usage.CompletionTokens != 5 || got.Usage.TotalTokens != 15 {
		t.Errorf("Usage = %+v", got.Usage)
	}
}

func TestToGatewayResponse_NilUsage(t *testing.T) {
	resp := &Response{
		ID:      "chatcmpl-abc123",
		Object:  "chat.completion",
		Created: 1700000000,
		Model:   "gpt-4",
		Choices: []Choice{
			{
				Index:        0,
				Message:      Message{Role: "assistant", Content: "Hi"},
				FinishReason: "stop",
			},
		},
		Usage: nil,
	}

	got := ToGatewayResponse(resp)

	if got.Usage != nil {
		t.Errorf("Usage should be nil, got %+v", got.Usage)
	}
}

func TestNormalizeFinishReason(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"stop", "stop"},
		{"length", "length"},
		{"content_filter", "content_filter"},
		{"function_call", "stop"}, // unknown → default to stop
		{"", "stop"},              // empty → default to stop
		{"tool_calls", "stop"},    // unknown → default to stop
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := normalizeFinishReason(tt.input)
			if got != tt.want {
				t.Errorf("normalizeFinishReason(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
