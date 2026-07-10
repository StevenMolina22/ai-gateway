package validation

import (
	"strings"
	"testing"

	"github.com/stevenmolina22/gopher-gateway/internal/types"
)

func ptr[T any](v T) *T { return &v }

func validRequest() *types.ChatCompletionRequest {
	return &types.ChatCompletionRequest{
		Model: "gpt-4",
		Messages: []types.Message{
			{Role: "user", Content: "hello"},
		},
	}
}

func TestValidateChatRequest(t *testing.T) {
	tests := []struct {
		name      string
		mutate    func(r *types.ChatCompletionRequest)
		wantErr   bool
		errParam  string
		errSubstr string
	}{
		{
			name:    "valid minimal request",
			mutate:  func(r *types.ChatCompletionRequest) {},
			wantErr: false,
		},
		{
			name: "valid with all optional fields",
			mutate: func(r *types.ChatCompletionRequest) {
				r.Temperature = ptr(0.7)
				r.MaxTokens = ptr(100)
				r.TopP = ptr(0.9)
				r.Stop = []string{"END"}
			},
			wantErr: false,
		},
		{
			name: "valid multi-message conversation",
			mutate: func(r *types.ChatCompletionRequest) {
				r.Messages = []types.Message{
					{Role: "system", Content: "you are helpful"},
					{Role: "user", Content: "hello"},
					{Role: "assistant", Content: "hi there"},
					{Role: "user", Content: "thanks"},
				}
			},
			wantErr: false,
		},
		{
			name:      "missing model",
			mutate:    func(r *types.ChatCompletionRequest) { r.Model = "" },
			wantErr:   true,
			errParam:  "model",
			errSubstr: "model is required",
		},
		{
			name:      "empty messages",
			mutate:    func(r *types.ChatCompletionRequest) { r.Messages = nil },
			wantErr:   true,
			errParam:  "messages",
			errSubstr: "at least 1",
		},
		{
			name: "invalid role",
			mutate: func(r *types.ChatCompletionRequest) {
				r.Messages = []types.Message{{Role: "admin", Content: "hello"}}
			},
			wantErr:   true,
			errParam:  "messages[0].role",
			errSubstr: "must be one of",
		},
		{
			name: "empty content",
			mutate: func(r *types.ChatCompletionRequest) {
				r.Messages = []types.Message{{Role: "user", Content: ""}}
			},
			wantErr:   true,
			errParam:  "messages[0].content",
			errSubstr: "must not be empty",
		},
		{
			name: "temperature too low",
			mutate: func(r *types.ChatCompletionRequest) {
				r.Temperature = ptr(-0.1)
			},
			wantErr:   true,
			errParam:  "temperature",
			errSubstr: "between 0.0 and 2.0",
		},
		{
			name: "temperature too high",
			mutate: func(r *types.ChatCompletionRequest) {
				r.Temperature = ptr(2.1)
			},
			wantErr:   true,
			errParam:  "temperature",
			errSubstr: "between 0.0 and 2.0",
		},
		{
			name: "max_tokens too low",
			mutate: func(r *types.ChatCompletionRequest) {
				r.MaxTokens = ptr(0)
			},
			wantErr:   true,
			errParam:  "max_tokens",
			errSubstr: "between 1 and 128000",
		},
		{
			name: "max_tokens too high",
			mutate: func(r *types.ChatCompletionRequest) {
				r.MaxTokens = ptr(128001)
			},
			wantErr:   true,
			errParam:  "max_tokens",
			errSubstr: "between 1 and 128000",
		},
		{
			name: "top_p too low",
			mutate: func(r *types.ChatCompletionRequest) {
				r.TopP = ptr(-0.1)
			},
			wantErr:   true,
			errParam:  "top_p",
			errSubstr: "between 0.0 and 1.0",
		},
		{
			name: "top_p too high",
			mutate: func(r *types.ChatCompletionRequest) {
				r.TopP = ptr(1.1)
			},
			wantErr:   true,
			errParam:  "top_p",
			errSubstr: "between 0.0 and 1.0",
		},
		{
			name: "stop too many sequences",
			mutate: func(r *types.ChatCompletionRequest) {
				r.Stop = []string{"a", "b", "c", "d", "e"}
			},
			wantErr:   true,
			errParam:  "stop",
			errSubstr: "at most 4",
		},
		{
			name: "stop sequence too long",
			mutate: func(r *types.ChatCompletionRequest) {
				r.Stop = []string{strings.Repeat("x", 65)}
			},
			wantErr:   true,
			errParam:  "stop",
			errSubstr: "at most 64 characters",
		},
		{
			name: "boundary: temperature at 0.0",
			mutate: func(r *types.ChatCompletionRequest) {
				r.Temperature = ptr(0.0)
			},
			wantErr: false,
		},
		{
			name: "boundary: temperature at 2.0",
			mutate: func(r *types.ChatCompletionRequest) {
				r.Temperature = ptr(2.0)
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validRequest()
			tt.mutate(req)

			err := ValidateChatRequest(req)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if err.Param != tt.errParam {
					t.Errorf("param = %q, want %q", err.Param, tt.errParam)
				}
				if !strings.Contains(err.Message, tt.errSubstr) {
					t.Errorf("message = %q, want substring %q", err.Message, tt.errSubstr)
				}
				if err.Code != types.CodeInvalidRequest {
					t.Errorf("code = %q, want %q", err.Code, types.CodeInvalidRequest)
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			}
		})
	}
}
