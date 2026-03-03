package anthropic

// Anthropic Messages API request/response types.
// These map to the Anthropic-specific schema so the mapper can handle
// the divergence between the gateway's OpenAI-compatible schema and
// Anthropic's native format.

// Request is the Anthropic Messages API request body.
type Request struct {
	Model         string    `json:"model"`
	Messages      []Message `json:"messages"`
	System        string    `json:"system,omitempty"`
	MaxTokens     int       `json:"max_tokens"`
	Temperature   *float64  `json:"temperature,omitempty"`
	TopP          *float64  `json:"top_p,omitempty"`
	StopSequences []string  `json:"stop_sequences,omitempty"`
}

// Message is a single message in the Anthropic request.
// Content is sent as a string shorthand (Anthropic accepts both string
// and content-block array; we use string for simplicity in v1).
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Response is the Anthropic Messages API response body.
type Response struct {
	ID           string         `json:"id"`
	Type         string         `json:"type"`
	Role         string         `json:"role"`
	Content      []ContentBlock `json:"content"`
	Model        string         `json:"model"`
	StopReason   string         `json:"stop_reason"`
	StopSequence *string        `json:"stop_sequence"`
	Usage        Usage          `json:"usage"`
}

// ContentBlock is a single content block in the Anthropic response.
type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// Usage contains token counts from the Anthropic response.
type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// ErrorResponse is the Anthropic error response envelope.
type ErrorResponse struct {
	Type  string       `json:"type"` // always "error"
	Error *ErrorDetail `json:"error"`
}

// ErrorDetail is the inner error object in an Anthropic error response.
type ErrorDetail struct {
	Type    string `json:"type"` // e.g. "invalid_request_error", "authentication_error"
	Message string `json:"message"`
}
