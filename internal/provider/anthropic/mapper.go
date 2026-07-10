package anthropic

import (
	"strings"
	"time"

	"github.com/stevenmolina22/gopher-gateway/internal/types"
)

const defaultMaxTokens = 4096

// ToAnthropicRequest converts a gateway ChatCompletionRequest to an Anthropic Request.
// Key differences from OpenAI:
//   - System messages are extracted and joined into a top-level "system" field
//   - max_tokens is required; defaults to 4096 if omitted by the client
//   - "stop" maps to "stop_sequences"
func ToAnthropicRequest(req *types.ChatCompletionRequest) *Request {
	var systemParts []string
	var messages []Message

	for _, m := range req.Messages {
		if m.Role == "system" {
			systemParts = append(systemParts, m.Content)
			continue
		}
		messages = append(messages, Message{
			Role:    m.Role,
			Content: m.Content,
		})
	}

	maxTokens := defaultMaxTokens
	if req.MaxTokens != nil {
		maxTokens = *req.MaxTokens
	}

	r := &Request{
		Model:       req.Model,
		Messages:    messages,
		MaxTokens:   maxTokens,
		Temperature: req.Temperature,
		TopP:        req.TopP,
	}

	if len(systemParts) > 0 {
		r.System = strings.Join(systemParts, "\n\n")
	}

	if len(req.Stop) > 0 {
		r.StopSequences = req.Stop
	}

	return r
}

// ToGatewayResponse converts an Anthropic Response to a gateway ChatCompletionResponse.
// Key mappings:
//   - Content blocks are concatenated into a single string
//   - stop_reason is normalized: end_turn/stop_sequence -> "stop", max_tokens -> "length"
//   - Token fields are renamed and total_tokens is synthesized
//   - Response is wrapped in OpenAI-compatible structure with a single choice
func ToGatewayResponse(resp *Response) *types.ChatCompletionResponse {
	// Concatenate all text content blocks
	var content strings.Builder
	for i, block := range resp.Content {
		if block.Type != "text" {
			continue
		}
		if i > 0 && content.Len() > 0 {
			content.WriteString("\n")
		}
		content.WriteString(block.Text)
	}

	totalTokens := resp.Usage.InputTokens + resp.Usage.OutputTokens

	return &types.ChatCompletionResponse{
		ID:      resp.ID,
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   resp.Model,
		Choices: []types.Choice{
			{
				Index: 0,
				Message: types.Message{
					Role:    "assistant",
					Content: content.String(),
				},
				FinishReason: normalizeStopReason(resp.StopReason),
			},
		},
		Usage: &types.Usage{
			PromptTokens:     resp.Usage.InputTokens,
			CompletionTokens: resp.Usage.OutputTokens,
			TotalTokens:      totalTokens,
		},
	}
}

// normalizeStopReason maps Anthropic stop reasons to OpenAI-compatible finish reasons.
func normalizeStopReason(reason string) string {
	switch reason {
	case "end_turn", "stop_sequence":
		return "stop"
	case "max_tokens":
		return "length"
	default:
		return "stop"
	}
}
