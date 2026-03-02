package observability

import (
	"math"
	"sort"
	"sync"
)

// Metrics is a thread-safe, in-process metrics registry.
// No external dependencies — exposed as JSON via /metrics.
type Metrics struct {
	mu sync.Mutex

	RequestsTotal         map[string]int64 // "POST:/v1/chat/completions:200"
	UpstreamRequestsTotal map[string]int64 // "openai:200"
	UpstreamRetriesTotal  int64
	AuthFailuresTotal     int64
	ValidationFailures    int64

	requestDurations  []int64 // ring buffer
	upstreamDurations []int64
	tokensPrompt      int64
	tokensCompletion  int64

	ringSize int
}

// NewMetrics creates a new Metrics registry. ringSize controls
// how many latency samples are retained for percentile calculation.
func NewMetrics(ringSize int) *Metrics {
	return &Metrics{
		RequestsTotal:         make(map[string]int64),
		UpstreamRequestsTotal: make(map[string]int64),
		requestDurations:      make([]int64, 0, ringSize),
		upstreamDurations:     make([]int64, 0, ringSize),
		ringSize:              ringSize,
	}
}

// RecordRequest records a completed gateway request.
func (m *Metrics) RecordRequest(key string, durationMs int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.RequestsTotal[key]++
	m.requestDurations = appendRing(m.requestDurations, durationMs, m.ringSize)
}

// RecordUpstreamRequest records a completed upstream provider call.
func (m *Metrics) RecordUpstreamRequest(provider string, statusCode int, durationMs int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := provider + ":" + itoa(statusCode)
	m.UpstreamRequestsTotal[key]++
	m.upstreamDurations = appendRing(m.upstreamDurations, durationMs, m.ringSize)
}

// IncrUpstreamRetries increments the upstream retry counter.
func (m *Metrics) IncrUpstreamRetries() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.UpstreamRetriesTotal++
}

// IncrAuthFailures increments the auth failure counter.
func (m *Metrics) IncrAuthFailures() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.AuthFailuresTotal++
}

// IncrValidationFailures increments the validation failure counter.
func (m *Metrics) IncrValidationFailures() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ValidationFailures++
}

// RecordTokens records prompt and completion token counts.
func (m *Metrics) RecordTokens(prompt, completion int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tokensPrompt += int64(prompt)
	m.tokensCompletion += int64(completion)
}

// Snapshot returns a JSON-serializable snapshot of the current metrics.
func (m *Metrics) Snapshot() map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()

	return map[string]any{
		"requests_total":          copyMap(m.RequestsTotal),
		"upstream_requests_total": copyMap(m.UpstreamRequestsTotal),
		"upstream_retries_total":  m.UpstreamRetriesTotal,
		"auth_failures_total":     m.AuthFailuresTotal,
		"validation_failures":     m.ValidationFailures,
		"request_duration_ms":     computeStats(m.requestDurations),
		"upstream_duration_ms":    computeStats(m.upstreamDurations),
		"tokens": map[string]int64{
			"prompt_total":     m.tokensPrompt,
			"completion_total": m.tokensCompletion,
		},
	}
}

// --- helpers ---

func appendRing(buf []int64, v int64, maxSize int) []int64 {
	if len(buf) < maxSize {
		return append(buf, v)
	}
	// Shift left by 1, append at end
	copy(buf, buf[1:])
	buf[len(buf)-1] = v
	return buf
}

func computeStats(data []int64) map[string]any {
	n := len(data)
	if n == 0 {
		return map[string]any{"count": 0}
	}

	sorted := make([]int64, n)
	copy(sorted, data)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })

	var sum int64
	for _, v := range sorted {
		sum += v
	}

	return map[string]any{
		"count": n,
		"avg":   sum / int64(n),
		"min":   sorted[0],
		"max":   sorted[n-1],
		"p50":   percentile(sorted, 50),
		"p99":   percentile(sorted, 99),
	}
}

func percentile(sorted []int64, p int) int64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(math.Ceil(float64(p)/100.0*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

func copyMap(m map[string]int64) map[string]int64 {
	out := make(map[string]int64, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func itoa(n int) string {
	// Avoid importing strconv for this one use.
	if n == 0 {
		return "0"
	}
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	buf := [20]byte{}
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
