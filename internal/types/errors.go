package types

import "fmt"

// Error codes used across the gateway.
const (
	CodeInvalidRequest      = "invalid_request"
	CodeUnauthorized        = "unauthorized"
	CodeNotFound            = "not_found"
	CodeRequestTimeout      = "request_timeout"
	CodeBodyTooLarge        = "body_too_large"
	CodeRateLimited         = "rate_limited"
	CodeUpstreamError       = "upstream_error"
	CodeUpstreamUnavailable = "upstream_unavailable"
	CodeUpstreamTimeout     = "upstream_timeout"
)

// Error types returned in the error envelope.
const (
	TypeInvalidRequest = "invalid_request_error"
	TypeAuthentication = "authentication_error"
	TypeTimeout        = "timeout_error"
	TypeRateLimit      = "rate_limit_error"
	TypeUpstream       = "upstream_error"
	TypeInternal       = "internal_error"
)

// GatewayError represents a normalized error returned by the gateway.
type GatewayError struct {
	HTTPStatus int    `json:"-"`
	Code       string `json:"code"`
	Message    string `json:"message"`
	Param      string `json:"param,omitempty"`
	Type       string `json:"type"`
}

func (e *GatewayError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// ErrorEnvelope is the JSON structure returned to clients on error.
type ErrorEnvelope struct {
	Error     *GatewayError `json:"error"`
	RequestID string        `json:"request_id,omitempty"`
}

// --- Constructors ---

func NewInvalidRequestError(message, param string) *GatewayError {
	return &GatewayError{
		HTTPStatus: 400,
		Code:       CodeInvalidRequest,
		Message:    message,
		Param:      param,
		Type:       TypeInvalidRequest,
	}
}

func NewUnauthorizedError(message string) *GatewayError {
	return &GatewayError{
		HTTPStatus: 401,
		Code:       CodeUnauthorized,
		Message:    message,
		Type:       TypeAuthentication,
	}
}

func NewNotFoundError(message string) *GatewayError {
	return &GatewayError{
		HTTPStatus: 404,
		Code:       CodeNotFound,
		Message:    message,
		Type:       TypeInvalidRequest,
	}
}

func NewRequestTimeoutError() *GatewayError {
	return &GatewayError{
		HTTPStatus: 408,
		Code:       CodeRequestTimeout,
		Message:    "request timed out",
		Type:       TypeTimeout,
	}
}

func NewBodyTooLargeError() *GatewayError {
	return &GatewayError{
		HTTPStatus: 413,
		Code:       CodeBodyTooLarge,
		Message:    "request body too large",
		Type:       TypeInvalidRequest,
	}
}

func NewRateLimitedError() *GatewayError {
	return &GatewayError{
		HTTPStatus: 429,
		Code:       CodeRateLimited,
		Message:    "rate limit exceeded",
		Type:       TypeRateLimit,
	}
}

func NewUpstreamError(message string) *GatewayError {
	return &GatewayError{
		HTTPStatus: 502,
		Code:       CodeUpstreamError,
		Message:    message,
		Type:       TypeUpstream,
	}
}

func NewUpstreamUnavailableError(message string) *GatewayError {
	return &GatewayError{
		HTTPStatus: 503,
		Code:       CodeUpstreamUnavailable,
		Message:    message,
		Type:       TypeUpstream,
	}
}

func NewUpstreamTimeoutError() *GatewayError {
	return &GatewayError{
		HTTPStatus: 504,
		Code:       CodeUpstreamTimeout,
		Message:    "upstream provider timed out",
		Type:       TypeUpstream,
	}
}

func NewInternalError(message string) *GatewayError {
	return &GatewayError{
		HTTPStatus: 500,
		Code:       "internal_error",
		Message:    message,
		Type:       TypeInternal,
	}
}
