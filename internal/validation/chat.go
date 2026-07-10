package validation

import (
	"fmt"

	"github.com/stevenmolina22/gopher-gateway/internal/types"
)

var validRoles = map[string]struct{}{
	"system":    {},
	"user":      {},
	"assistant": {},
}

// ValidateChatRequest validates a ChatCompletionRequest and returns the first
// validation error found, or nil if the request is valid.
func ValidateChatRequest(req *types.ChatCompletionRequest) *types.GatewayError {
	if req.Model == "" {
		return types.NewInvalidRequestError("model is required", "model")
	}

	if len(req.Messages) == 0 {
		return types.NewInvalidRequestError("messages must contain at least 1 item", "messages")
	}

	for i, msg := range req.Messages {
		if _, ok := validRoles[msg.Role]; !ok {
			return types.NewInvalidRequestError(
				fmt.Sprintf("messages[%d].role must be one of: system, user, assistant", i),
				fmt.Sprintf("messages[%d].role", i),
			)
		}
		if msg.Content == "" {
			return types.NewInvalidRequestError(
				fmt.Sprintf("messages[%d].content must not be empty", i),
				fmt.Sprintf("messages[%d].content", i),
			)
		}
	}

	if req.Temperature != nil {
		if *req.Temperature < 0.0 || *req.Temperature > 2.0 {
			return types.NewInvalidRequestError("temperature must be between 0.0 and 2.0", "temperature")
		}
	}

	if req.MaxTokens != nil {
		if *req.MaxTokens < 1 || *req.MaxTokens > 128000 {
			return types.NewInvalidRequestError("max_tokens must be between 1 and 128000", "max_tokens")
		}
	}

	if req.TopP != nil {
		if *req.TopP < 0.0 || *req.TopP > 1.0 {
			return types.NewInvalidRequestError("top_p must be between 0.0 and 1.0", "top_p")
		}
	}

	if len(req.Stop) > 4 {
		return types.NewInvalidRequestError("stop must contain at most 4 sequences", "stop")
	}
	for i, s := range req.Stop {
		if len(s) > 64 {
			return types.NewInvalidRequestError(
				fmt.Sprintf("stop[%d] must be at most 64 characters", i),
				"stop",
			)
		}
	}

	return nil
}
