package anthropic

import (
	"testing"

	"github.com/stevenmolina22/gopher-gateway/internal/types"
)

// --- ToAnthropicRequest tests ---

func TestToAnthropicRequest_BasicMessages(t *testing.T) {
	req := &types.ChatCompletionRequest{
		Model: "claude-sonnet-4-20250514",
		Messages: []types.Message{
			{Role: "user", Content: "Hello"},
		},
	}

	result := ToAnthropicRequest(req)

	if result.Model != "claude-sonnet-4-20250514" {
		t.Errorf("expected model claude-sonnet-4-20250514, got %s", result.Model)
	}
	if len(result.Messages) != 1 {
		t.Fatalf("expected 1 message, got %d", len(result.Messages))
	}
	if result.Messages[0].Role != "user" {
		t.Errorf("expected role user, got %s", result.Messages[0].Role)
	}
	if result.Messages[0].Content != "Hello" {
		t.Errorf("expected content Hello, got %s", result.Messages[0].Content)
	}
	if result.System != "" {
		t.Errorf("expected empty system, got %q", result.System)
	}
}

func TestToAnthropicRequest_SystemExtracted(t *testing.T) {
	req := &types.ChatCompletionRequest{
		Model: "claude-sonnet-4-20250514",
		Messages: []types.Message{
			{Role: "system", Content: "You are helpful."},
			{Role: "user", Content: "Hi"},
		},
	}

	result := ToAnthropicRequest(req)

	if result.System != "You are helpful." {
		t.Errorf("expected system 'You are helpful.', got %q", result.System)
	}
	if len(result.Messages) != 1 {
		t.Fatalf("expected 1 message (system removed), got %d", len(result.Messages))
	}
	if result.Messages[0].Role != "user" {
		t.Errorf("expected role user, got %s", result.Messages[0].Role)
	}
}

func TestToAnthropicRequest_MultipleSystemMessages(t *testing.T) {
	req := &types.ChatCompletionRequest{
		Model: "claude-sonnet-4-20250514",
		Messages: []types.Message{
			{Role: "system", Content: "Part one."},
			{Role: "system", Content: "Part two."},
			{Role: "user", Content: "Hi"},
		},
	}

	result := ToAnthropicRequest(req)

	expected := "Part one.\n\nPart two."
	if result.System != expected {
		t.Errorf("expected system %q, got %q", expected, result.System)
	}
	if len(result.Messages) != 1 {
		t.Fatalf("expected 1 message, got %d", len(result.Messages))
	}
}

func TestToAnthropicRequest_MaxTokensDefault(t *testing.T) {
	req := &types.ChatCompletionRequest{
		Model: "claude-sonnet-4-20250514",
		Messages: []types.Message{
			{Role: "user", Content: "Hi"},
		},
		// MaxTokens not set
	}

	result := ToAnthropicRequest(req)

	if result.MaxTokens != defaultMaxTokens {
		t.Errorf("expected default max_tokens %d, got %d", defaultMaxTokens, result.MaxTokens)
	}
}

func TestToAnthropicRequest_MaxTokensFromRequest(t *testing.T) {
	maxTokens := 1024
	req := &types.ChatCompletionRequest{
		Model: "claude-sonnet-4-20250514",
		Messages: []types.Message{
			{Role: "user", Content: "Hi"},
		},
		MaxTokens: &maxTokens,
	}

	result := ToAnthropicRequest(req)

	if result.MaxTokens != 1024 {
		t.Errorf("expected max_tokens 1024, got %d", result.MaxTokens)
	}
}

func TestToAnthropicRequest_StopSequences(t *testing.T) {
	req := &types.ChatCompletionRequest{
		Model: "claude-sonnet-4-20250514",
		Messages: []types.Message{
			{Role: "user", Content: "Hi"},
		},
		Stop: []string{"END", "STOP"},
	}

	result := ToAnthropicRequest(req)

	if len(result.StopSequences) != 2 {
		t.Fatalf("expected 2 stop sequences, got %d", len(result.StopSequences))
	}
	if result.StopSequences[0] != "END" || result.StopSequences[1] != "STOP" {
		t.Errorf("unexpected stop sequences: %v", result.StopSequences)
	}
}

func TestToAnthropicRequest_OptionalParams(t *testing.T) {
	temp := 0.7
	topP := 0.9
	req := &types.ChatCompletionRequest{
		Model: "claude-sonnet-4-20250514",
		Messages: []types.Message{
			{Role: "user", Content: "Hi"},
		},
		Temperature: &temp,
		TopP:        &topP,
	}

	result := ToAnthropicRequest(req)

	if result.Temperature == nil || *result.Temperature != 0.7 {
		t.Errorf("expected temperature 0.7, got %v", result.Temperature)
	}
	if result.TopP == nil || *result.TopP != 0.9 {
		t.Errorf("expected top_p 0.9, got %v", result.TopP)
	}
}

// --- ToGatewayResponse tests ---

func TestToGatewayResponse_Basic(t *testing.T) {
	resp := &Response{
		ID:   "msg_123",
		Type: "message",
		Role: "assistant",
		Content: []ContentBlock{
			{Type: "text", Text: "Hello!"},
		},
		Model:      "claude-sonnet-4-20250514",
		StopReason: "end_turn",
		Usage:      Usage{InputTokens: 10, OutputTokens: 5},
	}

	result := ToGatewayResponse(resp)

	if result.ID != "msg_123" {
		t.Errorf("expected ID msg_123, got %s", result.ID)
	}
	if result.Object != "chat.completion" {
		t.Errorf("expected object chat.completion, got %s", result.Object)
	}
	if result.Model != "claude-sonnet-4-20250514" {
		t.Errorf("expected model claude-sonnet-4-20250514, got %s", result.Model)
	}
	if len(result.Choices) != 1 {
		t.Fatalf("expected 1 choice, got %d", len(result.Choices))
	}
	if result.Choices[0].Index != 0 {
		t.Errorf("expected index 0, got %d", result.Choices[0].Index)
	}
	if result.Choices[0].Message.Role != "assistant" {
		t.Errorf("expected role assistant, got %s", result.Choices[0].Message.Role)
	}
	if result.Choices[0].Message.Content != "Hello!" {
		t.Errorf("expected content 'Hello!', got %q", result.Choices[0].Message.Content)
	}
	if result.Choices[0].FinishReason != "stop" {
		t.Errorf("expected finish_reason 'stop', got %s", result.Choices[0].FinishReason)
	}
}

func TestToGatewayResponse_MultipleContentBlocks(t *testing.T) {
	resp := &Response{
		ID:   "msg_456",
		Type: "message",
		Role: "assistant",
		Content: []ContentBlock{
			{Type: "text", Text: "First part."},
			{Type: "text", Text: "Second part."},
		},
		Model:      "claude-sonnet-4-20250514",
		StopReason: "end_turn",
		Usage:      Usage{InputTokens: 20, OutputTokens: 10},
	}

	result := ToGatewayResponse(resp)

	expected := "First part.\nSecond part."
	if result.Choices[0].Message.Content != expected {
		t.Errorf("expected content %q, got %q", expected, result.Choices[0].Message.Content)
	}
}

func TestToGatewayResponse_TokenMapping(t *testing.T) {
	resp := &Response{
		ID:         "msg_789",
		Type:       "message",
		Role:       "assistant",
		Content:    []ContentBlock{{Type: "text", Text: "Hi"}},
		Model:      "claude-sonnet-4-20250514",
		StopReason: "end_turn",
		Usage:      Usage{InputTokens: 100, OutputTokens: 50},
	}

	result := ToGatewayResponse(resp)

	if result.Usage == nil {
		t.Fatal("expected usage to be non-nil")
	}
	if result.Usage.PromptTokens != 100 {
		t.Errorf("expected prompt_tokens 100, got %d", result.Usage.PromptTokens)
	}
	if result.Usage.CompletionTokens != 50 {
		t.Errorf("expected completion_tokens 50, got %d", result.Usage.CompletionTokens)
	}
	if result.Usage.TotalTokens != 150 {
		t.Errorf("expected total_tokens 150, got %d", result.Usage.TotalTokens)
	}
}

func TestNormalizeStopReason(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"end_turn", "stop"},
		{"stop_sequence", "stop"},
		{"max_tokens", "length"},
		{"unknown_reason", "stop"},
		{"", "stop"},
	}

	for _, tt := range tests {
		result := normalizeStopReason(tt.input)
		if result != tt.expected {
			t.Errorf("normalizeStopReason(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}
