package anthropic

import (
	"net/http"
	"testing"
)

func TestMapHTTPError_BadRequest(t *testing.T) {
	body := []byte(`{"type":"error","error":{"type":"invalid_request_error","message":"max_tokens: field required"}}`)
	err := MapHTTPError(http.StatusBadRequest, body)

	if err.HTTPStatus != 502 {
		t.Errorf("expected HTTP 502, got %d", err.HTTPStatus)
	}
	if err.Code != "upstream_error" {
		t.Errorf("expected code upstream_error, got %s", err.Code)
	}
	if err.Message != "max_tokens: field required" {
		t.Errorf("expected provider message, got %q", err.Message)
	}
}

func TestMapHTTPError_BadRequestNoBody(t *testing.T) {
	err := MapHTTPError(http.StatusBadRequest, []byte(`invalid json`))

	if err.HTTPStatus != 502 {
		t.Errorf("expected HTTP 502, got %d", err.HTTPStatus)
	}
	if err.Message != "bad request to upstream provider" {
		t.Errorf("expected fallback message, got %q", err.Message)
	}
}

func TestMapHTTPError_Unauthorized(t *testing.T) {
	body := []byte(`{"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"}}`)
	err := MapHTTPError(http.StatusUnauthorized, body)

	if err.HTTPStatus != 502 {
		t.Errorf("expected HTTP 502, got %d", err.HTTPStatus)
	}
	if err.Message != "upstream authentication failed" {
		t.Errorf("expected generic auth message, got %q", err.Message)
	}
}

func TestMapHTTPError_Forbidden(t *testing.T) {
	err := MapHTTPError(http.StatusForbidden, []byte(`{}`))

	if err.HTTPStatus != 502 {
		t.Errorf("expected HTTP 502, got %d", err.HTTPStatus)
	}
	if err.Message != "upstream permission denied" {
		t.Errorf("expected permission denied message, got %q", err.Message)
	}
}

func TestMapHTTPError_NotFound(t *testing.T) {
	body := []byte(`{"type":"error","error":{"type":"not_found_error","message":"model: claude-unknown not found"}}`)
	err := MapHTTPError(http.StatusNotFound, body)

	if err.HTTPStatus != 400 {
		t.Errorf("expected HTTP 400, got %d", err.HTTPStatus)
	}
	if err.Code != "invalid_request" {
		t.Errorf("expected code invalid_request, got %s", err.Code)
	}
	if err.Param != "model" {
		t.Errorf("expected param 'model', got %q", err.Param)
	}
	if err.Message != "model: claude-unknown not found" {
		t.Errorf("expected provider message, got %q", err.Message)
	}
}

func TestMapHTTPError_RateLimit(t *testing.T) {
	err := MapHTTPError(http.StatusTooManyRequests, []byte(`{}`))

	if err.HTTPStatus != 503 {
		t.Errorf("expected HTTP 503, got %d", err.HTTPStatus)
	}
	if err.Code != "upstream_unavailable" {
		t.Errorf("expected code upstream_unavailable, got %s", err.Code)
	}
}

func TestMapHTTPError_InternalServerError(t *testing.T) {
	err := MapHTTPError(http.StatusInternalServerError, []byte(`{}`))

	if err.HTTPStatus != 502 {
		t.Errorf("expected HTTP 502, got %d", err.HTTPStatus)
	}
	if err.Code != "upstream_error" {
		t.Errorf("expected code upstream_error, got %s", err.Code)
	}
}

func TestMapHTTPError_ServiceUnavailable(t *testing.T) {
	err := MapHTTPError(http.StatusServiceUnavailable, []byte(`{}`))

	if err.HTTPStatus != 503 {
		t.Errorf("expected HTTP 503, got %d", err.HTTPStatus)
	}
	if err.Code != "upstream_unavailable" {
		t.Errorf("expected code upstream_unavailable, got %s", err.Code)
	}
}

func TestMapHTTPError_BadGateway(t *testing.T) {
	err := MapHTTPError(http.StatusBadGateway, []byte(`{}`))

	if err.HTTPStatus != 503 {
		t.Errorf("expected HTTP 503, got %d", err.HTTPStatus)
	}
}

func TestMapHTTPError_GatewayTimeout(t *testing.T) {
	err := MapHTTPError(http.StatusGatewayTimeout, []byte(`{}`))

	if err.HTTPStatus != 504 {
		t.Errorf("expected HTTP 504, got %d", err.HTTPStatus)
	}
	if err.Code != "upstream_timeout" {
		t.Errorf("expected code upstream_timeout, got %s", err.Code)
	}
}

func TestMapHTTPError_Overloaded529(t *testing.T) {
	body := []byte(`{"type":"error","error":{"type":"overloaded_error","message":"Overloaded"}}`)
	err := MapHTTPError(529, body)

	if err.HTTPStatus != 503 {
		t.Errorf("expected HTTP 503, got %d", err.HTTPStatus)
	}
	if err.Code != "upstream_unavailable" {
		t.Errorf("expected code upstream_unavailable, got %s", err.Code)
	}
	if err.Message != "upstream provider overloaded" {
		t.Errorf("expected overloaded message, got %q", err.Message)
	}
}

func TestMapHTTPError_UnexpectedStatus(t *testing.T) {
	err := MapHTTPError(418, []byte(`{}`))

	if err.HTTPStatus != 502 {
		t.Errorf("expected HTTP 502, got %d", err.HTTPStatus)
	}
	if err.Code != "upstream_error" {
		t.Errorf("expected code upstream_error, got %s", err.Code)
	}
}

func TestExtractProviderMessage_ValidError(t *testing.T) {
	body := []byte(`{"type":"error","error":{"type":"invalid_request_error","message":"test message"}}`)
	msg := extractProviderMessage(body)

	if msg != "test message" {
		t.Errorf("expected 'test message', got %q", msg)
	}
}

func TestExtractProviderMessage_InvalidJSON(t *testing.T) {
	msg := extractProviderMessage([]byte(`not json`))
	if msg != "" {
		t.Errorf("expected empty string, got %q", msg)
	}
}

func TestExtractProviderMessage_NilError(t *testing.T) {
	body := []byte(`{"type":"error"}`)
	msg := extractProviderMessage(body)

	if msg != "" {
		t.Errorf("expected empty string, got %q", msg)
	}
}
