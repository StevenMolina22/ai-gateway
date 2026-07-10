package openai

import (
	"github.com/stevenmolina22/gopher-gateway/internal/types"
)

// ToOpenAIRequest converts a gateway ChatCompletionRequest to an OpenAI Request.
// In v1 the schemas are nearly 1:1 so this is a thin copy.
func ToOpenAIRequest(req *types.ChatCompletionRequest) *Request {
	messages := make([]Message, len(req.Messages))
	for i, m := range req.Messages {
		messages[i] = Message{
			Role:    m.Role,
			Content: m.Content,
		}
	}

	return &Request{
		Model:       req.Model,
		Messages:    messages,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
		TopP:        req.TopP,
		Stop:        req.Stop,
	}
}

// ToGatewayResponse converts an OpenAI Response to a gateway ChatCompletionResponse.
func ToGatewayResponse(resp *Response) *types.ChatCompletionResponse {
	choices := make([]types.Choice, len(resp.Choices))
	for i, c := range resp.Choices {
		choices[i] = types.Choice{
			Index: c.Index,
			Message: types.Message{
				Role:    c.Message.Role,
				Content: c.Message.Content,
			},
			FinishReason: normalizeFinishReason(c.FinishReason),
		}
	}

	var usage *types.Usage
	if resp.Usage != nil {
		usage = &types.Usage{
			PromptTokens:     resp.Usage.PromptTokens,
			CompletionTokens: resp.Usage.CompletionTokens,
			TotalTokens:      resp.Usage.TotalTokens,
		}
	}

	return &types.ChatCompletionResponse{
		ID:      resp.ID,
		Object:  resp.Object,
		Created: resp.Created,
		Model:   resp.Model,
		Choices: choices,
		Usage:   usage,
	}
}

var knownFinishReasons = map[string]struct{}{
	"stop":           {},
	"length":         {},
	"content_filter": {},
}

func normalizeFinishReason(reason string) string {
	if _, ok := knownFinishReasons[reason]; ok {
		return reason
	}
	return "stop"
}
