package openai

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/stevenmolina22/gopher-gateway/internal/types"
)

func makeErrorBody(msg, errType, code string) []byte {
	body := ErrorResponse{
		Error: &ErrorDetail{
			Message: msg,
			Type:    errType,
			Code:    code,
		},
	}
	b, _ := json.Marshal(body)
	return b
}

func TestMapHTTPError(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       []byte
		wantHTTP   int
		wantCode   string
		wantSubstr string
	}{
		{
			name:       "400 with provider message",
			statusCode: http.StatusBadRequest,
			body:       makeErrorBody("invalid model format", "invalid_request_error", ""),
			wantHTTP:   502,
			wantCode:   types.CodeUpstreamError,
			wantSubstr: "invalid model format",
		},
		{
			name:       "400 without body",
			statusCode: http.StatusBadRequest,
			body:       []byte(`{}`),
			wantHTTP:   502,
			wantCode:   types.CodeUpstreamError,
			wantSubstr: "bad request",
		},
		{
			name:       "401 upstream auth failure",
			statusCode: http.StatusUnauthorized,
			body:       makeErrorBody("invalid api key", "authentication_error", "invalid_api_key"),
			wantHTTP:   502,
			wantCode:   types.CodeUpstreamError,
			wantSubstr: "authentication failed",
		},
		{
			name:       "403 forbidden",
			statusCode: http.StatusForbidden,
			body:       nil,
			wantHTTP:   502,
			wantCode:   types.CodeUpstreamError,
			wantSubstr: "permission denied",
		},
		{
			name:       "404 model not found",
			statusCode: http.StatusNotFound,
			body:       makeErrorBody("model 'gpt-5' does not exist", "invalid_request_error", "model_not_found"),
			wantHTTP:   400,
			wantCode:   types.CodeInvalidRequest,
			wantSubstr: "gpt-5",
		},
		{
			name:       "429 rate limited",
			statusCode: http.StatusTooManyRequests,
			body:       nil,
			wantHTTP:   503,
			wantCode:   types.CodeUpstreamUnavailable,
			wantSubstr: "rate limit",
		},
		{
			name:       "500 internal server error",
			statusCode: http.StatusInternalServerError,
			body:       nil,
			wantHTTP:   502,
			wantCode:   types.CodeUpstreamError,
			wantSubstr: "internal server error",
		},
		{
			name:       "502 bad gateway",
			statusCode: http.StatusBadGateway,
			body:       nil,
			wantHTTP:   503,
			wantCode:   types.CodeUpstreamUnavailable,
			wantSubstr: "unavailable",
		},
		{
			name:       "503 service unavailable",
			statusCode: http.StatusServiceUnavailable,
			body:       nil,
			wantHTTP:   503,
			wantCode:   types.CodeUpstreamUnavailable,
			wantSubstr: "unavailable",
		},
		{
			name:       "504 gateway timeout",
			statusCode: http.StatusGatewayTimeout,
			body:       nil,
			wantHTTP:   504,
			wantCode:   types.CodeUpstreamTimeout,
			wantSubstr: "timed out",
		},
		{
			name:       "unknown status code",
			statusCode: 418,
			body:       nil,
			wantHTTP:   502,
			wantCode:   types.CodeUpstreamError,
			wantSubstr: "unexpected status 418",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MapHTTPError(tt.statusCode, tt.body)

			if got.HTTPStatus != tt.wantHTTP {
				t.Errorf("HTTPStatus = %d, want %d", got.HTTPStatus, tt.wantHTTP)
			}
			if got.Code != tt.wantCode {
				t.Errorf("Code = %q, want %q", got.Code, tt.wantCode)
			}
			if !strings.Contains(got.Message, tt.wantSubstr) {
				t.Errorf("Message = %q, want substring %q", got.Message, tt.wantSubstr)
			}
		})
	}
}

func TestExtractProviderMessage(t *testing.T) {
	tests := []struct {
		name string
		body []byte
		want string
	}{
		{
			name: "valid error body",
			body: makeErrorBody("some error", "invalid_request_error", ""),
			want: "some error",
		},
		{
			name: "invalid JSON",
			body: []byte(`not json`),
			want: "",
		},
		{
			name: "empty error object",
			body: []byte(`{"error": null}`),
			want: "",
		},
		{
			name: "nil body",
			body: nil,
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractProviderMessage(tt.body)
			if got != tt.want {
				t.Errorf("extractProviderMessage() = %q, want %q", got, tt.want)
			}
		})
	}
}
