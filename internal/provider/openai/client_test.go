package openai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stevenmolina22/gopher-gateway/internal/observability"
	"github.com/stevenmolina22/gopher-gateway/internal/types"
)

func successResponse() Response {
	return Response{
		ID:      "chatcmpl-test",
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
}

func validGatewayRequest() *types.ChatCompletionRequest {
	return &types.ChatCompletionRequest{
		Model: "gpt-4",
		Messages: []types.Message{
			{Role: "user", Content: "hello"},
		},
	}
}

func TestClient_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.Method != http.MethodPost {
			t.Errorf("Method = %q, want POST", r.Method)
		}
		if !strings.HasSuffix(r.URL.Path, "/v1/chat/completions") {
			t.Errorf("Path = %q", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("Authorization = %q", r.Header.Get("Authorization"))
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Content-Type = %q", r.Header.Get("Content-Type"))
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(successResponse())
	}))
	defer srv.Close()

	client := NewClient(srv.URL, "test-key", 5000, nil)
	resp, gatewayErr := client.CreateChatCompletion(context.Background(), validGatewayRequest())

	if gatewayErr != nil {
		t.Fatalf("unexpected error: %v", gatewayErr)
	}
	if resp.ID != "chatcmpl-test" {
		t.Errorf("ID = %q", resp.ID)
	}
	if resp.Choices[0].Message.Content != "Hello!" {
		t.Errorf("Content = %q", resp.Choices[0].Message.Content)
	}
}

func TestClient_UpstreamErrorNonRetryable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(ErrorResponse{
			Error: &ErrorDetail{Message: "model not found", Type: "invalid_request_error"},
		})
	}))
	defer srv.Close()

	client := NewClient(srv.URL, "test-key", 5000, nil)
	_, gatewayErr := client.CreateChatCompletion(context.Background(), validGatewayRequest())

	if gatewayErr == nil {
		t.Fatal("expected error, got nil")
	}
	if gatewayErr.Code != types.CodeInvalidRequest {
		t.Errorf("Code = %q, want %q", gatewayErr.Code, types.CodeInvalidRequest)
	}
}

func TestClient_RetryOnServerError(t *testing.T) {
	var attempts atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := attempts.Add(1)
		if n <= 2 {
			w.WriteHeader(http.StatusBadGateway)
			w.Write([]byte(`{"error":{"message":"bad gateway"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(successResponse())
	}))
	defer srv.Close()

	metrics := observability.NewMetrics(100)
	client := NewClient(srv.URL, "test-key", 5000, metrics)
	resp, gatewayErr := client.CreateChatCompletion(context.Background(), validGatewayRequest())

	if gatewayErr != nil {
		t.Fatalf("unexpected error: %v", gatewayErr)
	}
	if resp.ID != "chatcmpl-test" {
		t.Errorf("ID = %q", resp.ID)
	}
	if attempts.Load() != 3 {
		t.Errorf("attempts = %d, want 3", attempts.Load())
	}
	// Metrics should record retries
	snap := metrics.Snapshot()
	if retries, ok := snap["upstream_retries_total"].(int64); !ok || retries != 2 {
		t.Errorf("upstream_retries_total = %v, want 2", snap["upstream_retries_total"])
	}
}

func TestClient_AllRetriesExhausted(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte(`{"error":{"message":"overloaded"}}`))
	}))
	defer srv.Close()

	client := NewClient(srv.URL, "test-key", 5000, nil)
	_, gatewayErr := client.CreateChatCompletion(context.Background(), validGatewayRequest())

	if gatewayErr == nil {
		t.Fatal("expected error, got nil")
	}
	if gatewayErr.Code != types.CodeUpstreamUnavailable {
		t.Errorf("Code = %q, want %q", gatewayErr.Code, types.CodeUpstreamUnavailable)
	}
}

func TestClient_ContextCancelled(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		json.NewEncoder(w).Encode(successResponse())
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	// Cancel immediately
	cancel()

	client := NewClient(srv.URL, "test-key", 5000, nil)
	_, gatewayErr := client.CreateChatCompletion(ctx, validGatewayRequest())

	if gatewayErr == nil {
		t.Fatal("expected error, got nil")
	}
	// Should be upstream_unavailable (cancelled) or upstream_timeout
	if gatewayErr.Code != types.CodeUpstreamUnavailable && gatewayErr.Code != types.CodeUpstreamTimeout {
		t.Errorf("Code = %q, want upstream_unavailable or upstream_timeout", gatewayErr.Code)
	}
}

func TestClient_InvalidResponseJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{not json`))
	}))
	defer srv.Close()

	client := NewClient(srv.URL, "test-key", 5000, nil)
	_, gatewayErr := client.CreateChatCompletion(context.Background(), validGatewayRequest())

	if gatewayErr == nil {
		t.Fatal("expected error, got nil")
	}
	if gatewayErr.Code != types.CodeUpstreamError {
		t.Errorf("Code = %q, want %q", gatewayErr.Code, types.CodeUpstreamError)
	}
}

func TestClient_MetricsRecorded(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(successResponse())
	}))
	defer srv.Close()

	metrics := observability.NewMetrics(100)
	client := NewClient(srv.URL, "test-key", 5000, metrics)
	_, gatewayErr := client.CreateChatCompletion(context.Background(), validGatewayRequest())

	if gatewayErr != nil {
		t.Fatalf("unexpected error: %v", gatewayErr)
	}

	snap := metrics.Snapshot()

	// Upstream request recorded
	upstream, ok := snap["upstream_requests_total"].(map[string]int64)
	if !ok || upstream["openai:200"] != 1 {
		t.Errorf("upstream_requests_total = %v", snap["upstream_requests_total"])
	}

	// Tokens recorded
	tokens, ok := snap["tokens"].(map[string]int64)
	if !ok {
		t.Fatal("tokens not found in snapshot")
	}
	if tokens["prompt_total"] != 10 {
		t.Errorf("prompt_total = %d, want 10", tokens["prompt_total"])
	}
	if tokens["completion_total"] != 5 {
		t.Errorf("completion_total = %d, want 5", tokens["completion_total"])
	}
}

func TestClient_NetworkError(t *testing.T) {
	// Use an already-closed server to force network errors
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	srv.Close()

	client := NewClient(srv.URL, "test-key", 5000, nil)
	_, gatewayErr := client.CreateChatCompletion(context.Background(), validGatewayRequest())

	if gatewayErr == nil {
		t.Fatal("expected error, got nil")
	}
	if gatewayErr.Code != types.CodeUpstreamUnavailable {
		t.Errorf("Code = %q, want %q", gatewayErr.Code, types.CodeUpstreamUnavailable)
	}
}
