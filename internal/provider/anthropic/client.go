package anthropic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/stevenmolina22/gopher-gateway/internal/observability"
	"github.com/stevenmolina22/gopher-gateway/internal/types"
)

const (
	maxRetries           = 2 // total attempts = maxRetries + 1
	messagesEndpointPath = "/v1/messages"
	providerName         = "anthropic"
	anthropicVersion     = "2023-06-01"
)

var retryableStatuses = map[int]struct{}{
	http.StatusTooManyRequests:     {},
	http.StatusInternalServerError: {},
	http.StatusBadGateway:          {},
	http.StatusServiceUnavailable:  {},
	529:                            {}, // Anthropic overloaded
}

var backoffDurations = []time.Duration{
	500 * time.Millisecond,
	1000 * time.Millisecond,
}

// Client is an Anthropic Messages API HTTP client that implements provider.Provider.
type Client struct {
	httpClient *http.Client
	baseURL    string
	apiKey     string
	metrics    *observability.Metrics // nil-safe: metrics are optional
}

// NewClient creates a new Anthropic provider client.
func NewClient(baseURL, apiKey string, timeoutMs int, metrics *observability.Metrics) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: time.Duration(timeoutMs) * time.Millisecond,
		},
		baseURL: baseURL,
		apiKey:  apiKey,
		metrics: metrics,
	}
}

// CreateChatCompletion sends a chat completion request to the Anthropic Messages API.
func (c *Client) CreateChatCompletion(ctx context.Context, req *types.ChatCompletionRequest) (*types.ChatCompletionResponse, *types.GatewayError) {
	// Map gateway request to Anthropic request
	anthropicReq := ToAnthropicRequest(req)

	body, err := json.Marshal(anthropicReq)
	if err != nil {
		return nil, types.NewInternalError("failed to marshal request")
	}

	// Retry loop
	var lastStatusCode int
	var lastBody []byte

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			// Check context before sleeping
			if ctx.Err() != nil {
				return nil, mapContextError(ctx.Err())
			}
			sleepIdx := attempt - 1
			if sleepIdx >= len(backoffDurations) {
				sleepIdx = len(backoffDurations) - 1
			}
			select {
			case <-time.After(backoffDurations[sleepIdx]):
			case <-ctx.Done():
				return nil, mapContextError(ctx.Err())
			}

			if c.metrics != nil {
				c.metrics.IncrUpstreamRetries()
			}
			slog.Warn("retrying upstream request",
				"provider", providerName,
				"attempt", attempt+1,
				"max_attempts", maxRetries+1,
				"last_status", lastStatusCode,
			)
		}

		start := time.Now()
		statusCode, respBody, reqErr := c.doRequest(ctx, body)
		durationMs := time.Since(start).Milliseconds()

		if reqErr != nil {
			// Network error or context cancellation
			if ctx.Err() != nil {
				return nil, mapContextError(ctx.Err())
			}
			slog.Error("upstream request failed",
				"provider", providerName,
				"attempt", attempt+1,
				"error", reqErr,
			)
			lastStatusCode = 0
			lastBody = nil
			// Network errors are retryable
			continue
		}

		// Record upstream metrics
		if c.metrics != nil {
			c.metrics.RecordUpstreamRequest(providerName, statusCode, durationMs)
		}

		lastStatusCode = statusCode
		lastBody = respBody

		// Success
		if statusCode == http.StatusOK {
			var anthropicResp Response
			if err := json.Unmarshal(respBody, &anthropicResp); err != nil {
				slog.Error("failed to parse upstream response",
					"provider", providerName,
					"error", err,
				)
				return nil, types.NewUpstreamError("invalid response from upstream provider")
			}
			resp := ToGatewayResponse(&anthropicResp)
			if c.metrics != nil && resp.Usage != nil {
				c.metrics.RecordTokens(resp.Usage.PromptTokens, resp.Usage.CompletionTokens)
			}
			return resp, nil
		}

		// Non-retryable status — return immediately
		if _, retryable := retryableStatuses[statusCode]; !retryable {
			return nil, MapHTTPError(statusCode, respBody)
		}

		// Retryable status — continue loop
	}

	// All retries exhausted
	if lastBody != nil {
		return nil, MapHTTPError(lastStatusCode, lastBody)
	}
	return nil, types.NewUpstreamUnavailableError("upstream provider unreachable after retries")
}

// doRequest sends a single HTTP request to the Anthropic Messages API.
func (c *Client) doRequest(ctx context.Context, body []byte) (int, []byte, error) {
	url := c.baseURL + messagesEndpointPath

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", c.apiKey)
	httpReq.Header.Set("anthropic-version", anthropicVersion)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, nil, err
	}

	return resp.StatusCode, respBody, nil
}

func mapContextError(err error) *types.GatewayError {
	if errors.Is(err, context.DeadlineExceeded) {
		return types.NewUpstreamTimeoutError()
	}
	return types.NewUpstreamUnavailableError("request cancelled")
}
