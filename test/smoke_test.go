package test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stevenmolina22/gopher-gateway/internal/http/router"
	"github.com/stevenmolina22/gopher-gateway/internal/observability"
	"github.com/stevenmolina22/gopher-gateway/internal/provider/openai"
	"github.com/stevenmolina22/gopher-gateway/internal/service"
	"github.com/stevenmolina22/gopher-gateway/internal/types"
)

const testGatewayKey = "test-gw-key-123"

// buildGateway constructs the full Fiber app wired to a mock upstream.
func buildGateway(upstreamURL string) *fiber.App {
	metrics := observability.NewMetrics(100)

	app := fiber.New(fiber.Config{
		BodyLimit:    1048576,
		ErrorHandler: router.ErrorHandler,
	})

	openaiClient := openai.NewClient(upstreamURL, "fake-provider-key", 5000, metrics)
	chatSvc := service.NewChatService(openaiClient)
	router.Register(app, router.Deps{
		ProviderBaseURL: upstreamURL,
		GatewayKeys:     []string{testGatewayKey},
		RequestTimeout:  10 * time.Second,
		Metrics:         metrics,
		ChatService:     chatSvc,
	})

	return app
}

func mockUpstream() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Serve /v1/models for readiness check
		if r.URL.Path == "/v1/models" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"data":[]}`))
			return
		}

		// Serve /v1/chat/completions
		if r.URL.Path == "/v1/chat/completions" && r.Method == http.MethodPost {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]any{
				"id":      "chatcmpl-smoke",
				"object":  "chat.completion",
				"created": 1700000000,
				"model":   "gpt-4",
				"choices": []map[string]any{
					{
						"index":         0,
						"message":       map[string]string{"role": "assistant", "content": "smoke test ok"},
						"finish_reason": "stop",
					},
				},
				"usage": map[string]int{
					"prompt_tokens":     5,
					"completion_tokens": 3,
					"total_tokens":      8,
				},
			})
			return
		}

		w.WriteHeader(http.StatusNotFound)
	}))
}

func chatBody(model string, content string) io.Reader {
	req := types.ChatCompletionRequest{
		Model:    model,
		Messages: []types.Message{{Role: "user", Content: content}},
	}
	b, _ := json.Marshal(req)
	return bytes.NewReader(b)
}

// --- Smoke Tests ---

func TestSmoke_Liveness(t *testing.T) {
	upstream := mockUpstream()
	defer upstream.Close()
	app := buildGateway(upstream.URL)

	req := httptest.NewRequest("GET", "/healthz", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}

	var body map[string]string
	json.NewDecoder(resp.Body).Decode(&body)
	if body["status"] != "ok" {
		t.Errorf("status = %q, want ok", body["status"])
	}
}

func TestSmoke_Readiness(t *testing.T) {
	upstream := mockUpstream()
	defer upstream.Close()
	app := buildGateway(upstream.URL)

	req := httptest.NewRequest("GET", "/readyz", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("status = %d, body = %s", resp.StatusCode, body)
	}
}

func TestSmoke_ChatCompletionSuccess(t *testing.T) {
	upstream := mockUpstream()
	defer upstream.Close()
	app := buildGateway(upstream.URL)

	req := httptest.NewRequest("POST", "/v1/chat/completions", chatBody("gpt-4", "hello"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+testGatewayKey)

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("status = %d, body = %s", resp.StatusCode, body)
	}

	var result types.ChatCompletionResponse
	json.NewDecoder(resp.Body).Decode(&result)
	if result.ID != "chatcmpl-smoke" {
		t.Errorf("ID = %q", result.ID)
	}
	if result.Choices[0].Message.Content != "smoke test ok" {
		t.Errorf("Content = %q", result.Choices[0].Message.Content)
	}
}

func TestSmoke_Unauthorized(t *testing.T) {
	upstream := mockUpstream()
	defer upstream.Close()
	app := buildGateway(upstream.URL)

	req := httptest.NewRequest("POST", "/v1/chat/completions", chatBody("gpt-4", "hello"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer wrong-key")

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 401 {
		t.Errorf("status = %d, want 401", resp.StatusCode)
	}

	var envelope types.ErrorEnvelope
	json.NewDecoder(resp.Body).Decode(&envelope)
	if envelope.Error.Code != types.CodeUnauthorized {
		t.Errorf("code = %q", envelope.Error.Code)
	}
}

func TestSmoke_ValidationError(t *testing.T) {
	upstream := mockUpstream()
	defer upstream.Close()
	app := buildGateway(upstream.URL)

	// Missing model
	req := httptest.NewRequest("POST", "/v1/chat/completions", chatBody("", "hello"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+testGatewayKey)

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 400 {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

func TestSmoke_NotFound(t *testing.T) {
	upstream := mockUpstream()
	defer upstream.Close()
	app := buildGateway(upstream.URL)

	req := httptest.NewRequest("GET", "/v1/nonexistent", nil)
	req.Header.Set("Authorization", "Bearer "+testGatewayKey)

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 404 {
		t.Errorf("status = %d, want 404", resp.StatusCode)
	}

	var envelope types.ErrorEnvelope
	json.NewDecoder(resp.Body).Decode(&envelope)
	if envelope.Error.Code != types.CodeNotFound {
		t.Errorf("code = %q", envelope.Error.Code)
	}
}

func TestSmoke_Metrics(t *testing.T) {
	upstream := mockUpstream()
	defer upstream.Close()
	app := buildGateway(upstream.URL)

	// Make a chat request first to generate some metrics
	chatReq := httptest.NewRequest("POST", "/v1/chat/completions", chatBody("gpt-4", "hello"))
	chatReq.Header.Set("Content-Type", "application/json")
	chatReq.Header.Set("Authorization", "Bearer "+testGatewayKey)
	app.Test(chatReq, fiber.TestConfig{Timeout: 0})

	// Now check /metrics
	req := httptest.NewRequest("GET", "/metrics", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}

	var metrics map[string]any
	json.NewDecoder(resp.Body).Decode(&metrics)

	if _, ok := metrics["requests_total"]; !ok {
		t.Error("missing requests_total in metrics")
	}
	if _, ok := metrics["upstream_requests_total"]; !ok {
		t.Error("missing upstream_requests_total in metrics")
	}
	if _, ok := metrics["tokens"]; !ok {
		t.Error("missing tokens in metrics")
	}
}

func TestSmoke_RequestIDInErrorResponse(t *testing.T) {
	upstream := mockUpstream()
	defer upstream.Close()
	app := buildGateway(upstream.URL)

	req := httptest.NewRequest("POST", "/v1/chat/completions", chatBody("", "hello"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+testGatewayKey)

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}

	var envelope types.ErrorEnvelope
	json.NewDecoder(resp.Body).Decode(&envelope)

	if envelope.RequestID == "" {
		t.Error("request_id is empty in error response")
	}
}
