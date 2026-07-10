package anthropic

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

// helper: create a valid gateway request
func testRequest() *types.ChatCompletionRequest {
	return &types.ChatCompletionRequest{
		Model: "claude-sonnet-4-20250514",
		Messages: []types.Message{
			{Role: "user", Content: "Hello"},
		},
	}
}

// helper: create a valid Anthropic JSON response
func anthropicSuccessResponse() Response {
	return Response{
		ID:   "msg_test123",
		Type: "message",
		Role: "assistant",
		Content: []ContentBlock{
			{Type: "text", Text: "Hi there!"},
		},
		Model:      "claude-sonnet-4-20250514",
		StopReason: "end_turn",
		Usage:      Usage{InputTokens: 10, OutputTokens: 5},
	}
}

func TestClient_Success(t *testing.T) {
	resp := anthropicSuccessResponse()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify Anthropic-specific headers
		if r.Header.Get("x-api-key") != "test-key" {
			t.Errorf("expected x-api-key header 'test-key', got %q", r.Header.Get("x-api-key"))
		}
		if r.Header.Get("anthropic-version") != anthropicVersion {
			t.Errorf("expected anthropic-version %q, got %q", anthropicVersion, r.Header.Get("anthropic-version"))
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("expected Content-Type application/json, got %q", r.Header.Get("Content-Type"))
		}
		// Verify no Authorization Bearer header (Anthropic uses x-api-key)
		if auth := r.Header.Get("Authorization"); auth != "" {
			t.Errorf("expected no Authorization header, got %q", auth)
		}
		// Verify endpoint path
		if r.URL.Path != messagesEndpointPath {
			t.Errorf("expected path %s, got %s", messagesEndpointPath, r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key", 5000, nil)
	result, gatewayErr := client.CreateChatCompletion(context.Background(), testRequest())

	if gatewayErr != nil {
		t.Fatalf("unexpected error: %v", gatewayErr)
	}
	if result.ID != "msg_test123" {
		t.Errorf("expected ID msg_test123, got %s", result.ID)
	}
	if result.Choices[0].Message.Content != "Hi there!" {
		t.Errorf("expected content 'Hi there!', got %q", result.Choices[0].Message.Content)
	}
	if result.Choices[0].FinishReason != "stop" {
		t.Errorf("expected finish_reason 'stop', got %s", result.Choices[0].FinishReason)
	}
}

func TestClient_VerifyRequestBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var reqBody Request
		if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}

		// Verify system was extracted
		if reqBody.System != "Be helpful." {
			t.Errorf("expected system 'Be helpful.', got %q", reqBody.System)
		}
		// Verify messages don't include system
		if len(reqBody.Messages) != 1 {
			t.Fatalf("expected 1 message, got %d", len(reqBody.Messages))
		}
		if reqBody.Messages[0].Role != "user" {
			t.Errorf("expected role user, got %s", reqBody.Messages[0].Role)
		}
		// Verify max_tokens defaulted
		if reqBody.MaxTokens != defaultMaxTokens {
			t.Errorf("expected max_tokens %d, got %d", defaultMaxTokens, reqBody.MaxTokens)
		}

		resp := anthropicSuccessResponse()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	req := &types.ChatCompletionRequest{
		Model: "claude-sonnet-4-20250514",
		Messages: []types.Message{
			{Role: "system", Content: "Be helpful."},
			{Role: "user", Content: "Hi"},
		},
	}

	client := NewClient(server.URL, "test-key", 5000, nil)
	_, gatewayErr := client.CreateChatCompletion(context.Background(), req)
	if gatewayErr != nil {
		t.Fatalf("unexpected error: %v", gatewayErr)
	}
}

func TestClient_RetriesOnServerError(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := attempts.Add(1)
		if n <= 2 {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"type":"error","error":{"type":"api_error","message":"internal error"}}`))
			return
		}
		resp := anthropicSuccessResponse()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key", 5000, nil)
	result, gatewayErr := client.CreateChatCompletion(context.Background(), testRequest())

	if gatewayErr != nil {
		t.Fatalf("expected success after retries, got error: %v", gatewayErr)
	}
	if result.ID != "msg_test123" {
		t.Errorf("expected ID msg_test123, got %s", result.ID)
	}
	if attempts.Load() != 3 {
		t.Errorf("expected 3 attempts, got %d", attempts.Load())
	}
}

func TestClient_RetriesExhausted(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte(`{"type":"error","error":{"type":"overloaded_error","message":"overloaded"}}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key", 5000, nil)
	_, gatewayErr := client.CreateChatCompletion(context.Background(), testRequest())

	if gatewayErr == nil {
		t.Fatal("expected error after retries exhausted")
	}
	if gatewayErr.HTTPStatus != 503 {
		t.Errorf("expected HTTP 503, got %d", gatewayErr.HTTPStatus)
	}
	if attempts.Load() != 3 {
		t.Errorf("expected 3 attempts, got %d", attempts.Load())
	}
}

func TestClient_NonRetryableError(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"type":"error","error":{"type":"invalid_request_error","message":"max_tokens required"}}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key", 5000, nil)
	_, gatewayErr := client.CreateChatCompletion(context.Background(), testRequest())

	if gatewayErr == nil {
		t.Fatal("expected error")
	}
	if attempts.Load() != 1 {
		t.Errorf("expected 1 attempt (no retry for 400), got %d", attempts.Load())
	}
	if !strings.Contains(gatewayErr.Message, "max_tokens required") {
		t.Errorf("expected provider message in error, got %q", gatewayErr.Message)
	}
}

func TestClient_ContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		resp := anthropicSuccessResponse()
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	client := NewClient(server.URL, "test-key", 10000, nil)
	_, gatewayErr := client.CreateChatCompletion(ctx, testRequest())

	if gatewayErr == nil {
		t.Fatal("expected error from cancelled context")
	}
	// Should be timeout or cancellation error
	if gatewayErr.Code != "upstream_timeout" && gatewayErr.Code != "upstream_unavailable" {
		t.Errorf("expected timeout/unavailable code, got %s", gatewayErr.Code)
	}
}

func TestClient_NetworkError(t *testing.T) {
	// Point to a closed server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	serverURL := server.URL
	server.Close()

	client := NewClient(serverURL, "test-key", 5000, nil)
	_, gatewayErr := client.CreateChatCompletion(context.Background(), testRequest())

	if gatewayErr == nil {
		t.Fatal("expected error from network failure")
	}
	if gatewayErr.Code != "upstream_unavailable" {
		t.Errorf("expected code upstream_unavailable, got %s", gatewayErr.Code)
	}
}

func TestClient_MetricsRecorded(t *testing.T) {
	resp := anthropicSuccessResponse()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	metrics := observability.NewMetrics(100)
	client := NewClient(server.URL, "test-key", 5000, metrics)
	result, gatewayErr := client.CreateChatCompletion(context.Background(), testRequest())

	if gatewayErr != nil {
		t.Fatalf("unexpected error: %v", gatewayErr)
	}
	if result == nil {
		t.Fatal("expected non-nil result")
	}

	snapshot := metrics.Snapshot()
	upstreamReqs, ok := snapshot["upstream_requests_total"].(map[string]int64)
	if !ok {
		t.Fatal("expected upstream_requests_total to be map[string]int64")
	}
	total := int64(0)
	for _, v := range upstreamReqs {
		total += v
	}
	if total < 1 {
		t.Errorf("expected at least 1 upstream request recorded, got %d", total)
	}
}

func TestClient_Overloaded529Retried(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := attempts.Add(1)
		if n == 1 {
			w.WriteHeader(529)
			w.Write([]byte(`{"type":"error","error":{"type":"overloaded_error","message":"overloaded"}}`))
			return
		}
		resp := anthropicSuccessResponse()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key", 5000, nil)
	result, gatewayErr := client.CreateChatCompletion(context.Background(), testRequest())

	if gatewayErr != nil {
		t.Fatalf("expected success after retry, got error: %v", gatewayErr)
	}
	if result.ID != "msg_test123" {
		t.Errorf("expected ID msg_test123, got %s", result.ID)
	}
	if attempts.Load() != 2 {
		t.Errorf("expected 2 attempts, got %d", attempts.Load())
	}
}
