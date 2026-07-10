package service

import (
	"context"

	"github.com/stevenmolina22/gopher-gateway/internal/provider"
	"github.com/stevenmolina22/gopher-gateway/internal/types"
)

// ChatService is the interface that the handler depends on.
type ChatService interface {
	CreateChatCompletion(ctx context.Context, req *types.ChatCompletionRequest) (*types.ChatCompletionResponse, *types.GatewayError)
}

// chatServiceImpl is the default implementation backed by a provider adapter.
type chatServiceImpl struct {
	provider provider.Provider
}

// NewChatService creates a new ChatService backed by the given provider.
func NewChatService(p provider.Provider) ChatService {
	return &chatServiceImpl{provider: p}
}

func (s *chatServiceImpl) CreateChatCompletion(ctx context.Context, req *types.ChatCompletionRequest) (*types.ChatCompletionResponse, *types.GatewayError) {
	return s.provider.CreateChatCompletion(ctx, req)
}
