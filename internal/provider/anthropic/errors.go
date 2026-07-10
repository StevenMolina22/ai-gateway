package anthropic

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/stevenmolina22/gopher-gateway/internal/types"
)

// MapHTTPError maps an Anthropic HTTP error response to a GatewayError.
// It attempts to parse the Anthropic error body for a useful message,
// but never leaks raw provider errors to clients.
func MapHTTPError(statusCode int, body []byte) *types.GatewayError {
	providerMsg := extractProviderMessage(body)

	switch statusCode {
	case http.StatusBadRequest:
		return types.NewUpstreamError(safeMessage("bad request to upstream provider", providerMsg))

	case http.StatusUnauthorized:
		return types.NewUpstreamError("upstream authentication failed")

	case http.StatusForbidden:
		return types.NewUpstreamError("upstream permission denied")

	case http.StatusNotFound:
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

	// Anthropic uses 529 for overloaded errors
	case 529:
		return types.NewUpstreamUnavailableError("upstream provider overloaded")

	default:
		return types.NewUpstreamError(fmt.Sprintf("upstream returned unexpected status %d", statusCode))
	}
}

// extractProviderMessage tries to parse the Anthropic error JSON and return
// the message field. Anthropic error shape:
//
//	{"type":"error","error":{"type":"...","message":"..."}}
//
// Returns empty string on failure.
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
