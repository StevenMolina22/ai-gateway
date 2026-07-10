package provider

import (
	"context"

	"github.com/stevenmolina22/gopher-gateway/internal/types"
)

// Provider is the interface that all upstream AI provider adapters must implement.
type Provider interface {
	CreateChatCompletion(ctx context.Context, req *types.ChatCompletionRequest) (*types.ChatCompletionResponse, *types.GatewayError)
}
