package openai

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/stevenmolina22/gopher-gateway/internal/types"
)

// MapHTTPError maps an OpenAI HTTP error response to a GatewayError.
// It attempts to parse the OpenAI error body for a useful message,
// but never leaks the raw error to clients.
func MapHTTPError(statusCode int, body []byte) *types.GatewayError {
	// Try to extract a useful message from the OpenAI error body
	providerMsg := extractProviderMessage(body)

	switch statusCode {
	case http.StatusBadRequest:
		return types.NewUpstreamError(safeMessage("bad request to upstream provider", providerMsg))

	case http.StatusUnauthorized:
		return types.NewUpstreamError("upstream authentication failed")

	case http.StatusForbidden:
		return types.NewUpstreamError("upstream permission denied")

	case http.StatusNotFound:
		// Model not found is the client's fault
		return types.NewInvalidRequestError(
			safeMessage("model not found", providerMsg),
			"model",
		)

	case http.StatusTooManyRequests:
		return types.NewUpstreamUnavailableError("upstream rate limit exceeded")

	case http.StatusInternalServerError:
		return types.NewUpstreamError("upstream internal server error")

	case http.StatusBadGateway, http.StatusServiceUnavailable:
		return types.NewUpstreamUnavailableError("upstream service unavailable")

	case http.StatusGatewayTimeout:
		return types.NewUpstreamTimeoutError()

	default:
		return types.NewUpstreamError(fmt.Sprintf("upstream returned unexpected status %d", statusCode))
	}
}

// extractProviderMessage tries to parse the OpenAI error JSON and return
// the message field. Returns empty string on failure.
func extractProviderMessage(body []byte) string {
	var errResp ErrorResponse
	if err := json.Unmarshal(body, &errResp); err != nil {
		return ""
	}
	if errResp.Error == nil {
		return ""
	}
	return errResp.Error.Message
}

// safeMessage returns the provider message if available, otherwise the fallback.
func safeMessage(fallback, providerMsg string) string {
	if providerMsg != "" {
		return providerMsg
	}
	return fallback
}
