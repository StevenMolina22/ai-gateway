package openai

// OpenAI-specific request/response types.
// These exist so the mapper can handle any divergence between our gateway
// schema and the provider schema. In v1 they are nearly identical.

// Request is the OpenAI chat completions request body.
type Request struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature *float64  `json:"temperature,omitempty"`
	MaxTokens   *int      `json:"max_tokens,omitempty"`
	TopP        *float64  `json:"top_p,omitempty"`
	Stop        []string  `json:"stop,omitempty"`
}

// Message is a single message in the OpenAI request/response.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Response is the OpenAI chat completions response body.
type Response struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Usage   *Usage   `json:"usage,omitempty"`
}

// Choice is a single choice in the OpenAI response.
type Choice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

// Usage contains token counts from the OpenAI response.
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ErrorResponse is the OpenAI error response envelope.
type ErrorResponse struct {
	Error *ErrorDetail `json:"error"`
}

// ErrorDetail is the inner error object in an OpenAI error response.
type ErrorDetail struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Code    string `json:"code"`
}
