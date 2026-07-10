package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/stevenmolina22/gopher-gateway/internal/types"
)

// mockChatService implements service.ChatService for testing.
type mockChatService struct {
	resp *types.ChatCompletionResponse
	err  *types.GatewayError
}

func (m *mockChatService) CreateChatCompletion(_ context.Context, _ *types.ChatCompletionRequest) (*types.ChatCompletionResponse, *types.GatewayError) {
	return m.resp, m.err
}

func setupApp(svc *mockChatService) *fiber.App {
	app := fiber.New()
	app.Use(requestid.New())
	handler := NewChatHandler(svc)
	app.Post("/v1/chat/completions", handler.CreateChatCompletion)
	return app
}

func makeBody(model string, messages []types.Message) io.Reader {
	req := types.ChatCompletionRequest{
		Model:    model,
		Messages: messages,
	}
	b, _ := json.Marshal(req)
	return bytes.NewReader(b)
}

func TestChatHandler_Success(t *testing.T) {
	svc := &mockChatService{
		resp: &types.ChatCompletionResponse{
			ID:     "chatcmpl-test",
			Object: "chat.completion",
			Model:  "gpt-4",
			Choices: []types.Choice{
				{Index: 0, Message: types.Message{Role: "assistant", Content: "Hi!"}, FinishReason: "stop"},
			},
		},
	}
	app := setupApp(svc)

	req := httptest.NewRequest("POST", "/v1/chat/completions",
		makeBody("gpt-4", []types.Message{{Role: "user", Content: "hello"}}))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("status = %d, body = %s", resp.StatusCode, body)
	}

	var result types.ChatCompletionResponse
	json.NewDecoder(resp.Body).Decode(&result)
	if result.ID != "chatcmpl-test" {
		t.Errorf("ID = %q", result.ID)
	}
}

func TestChatHandler_InvalidJSON(t *testing.T) {
	svc := &mockChatService{}
	app := setupApp(svc)

	req := httptest.NewRequest("POST", "/v1/chat/completions",
		bytes.NewReader([]byte(`{not json`)))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != 400 {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}

	var envelope types.ErrorEnvelope
	json.NewDecoder(resp.Body).Decode(&envelope)
	if envelope.Error.Code != types.CodeInvalidRequest {
		t.Errorf("code = %q", envelope.Error.Code)
	}
}

func TestChatHandler_ValidationError(t *testing.T) {
	svc := &mockChatService{}
	app := setupApp(svc)

	// Missing model
	req := httptest.NewRequest("POST", "/v1/chat/completions",
		makeBody("", []types.Message{{Role: "user", Content: "hello"}}))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != 400 {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}

	var envelope types.ErrorEnvelope
	json.NewDecoder(resp.Body).Decode(&envelope)
	if envelope.Error.Param != "model" {
		t.Errorf("param = %q, want model", envelope.Error.Param)
	}
}

func TestChatHandler_ServiceError(t *testing.T) {
	svc := &mockChatService{
		err: types.NewUpstreamError("upstream failed"),
	}
	app := setupApp(svc)

	req := httptest.NewRequest("POST", "/v1/chat/completions",
		makeBody("gpt-4", []types.Message{{Role: "user", Content: "hello"}}))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != 502 {
		t.Errorf("status = %d, want 502", resp.StatusCode)
	}

	var envelope types.ErrorEnvelope
	json.NewDecoder(resp.Body).Decode(&envelope)
	if envelope.Error.Code != types.CodeUpstreamError {
		t.Errorf("code = %q", envelope.Error.Code)
	}
}

func TestChatHandler_EmptyBody(t *testing.T) {
	svc := &mockChatService{}
	app := setupApp(svc)

	req := httptest.NewRequest("POST", "/v1/chat/completions",
		bytes.NewReader(nil))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	// Empty body should trigger validation (missing model + messages) or parse error
	if resp.StatusCode != 400 {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}
