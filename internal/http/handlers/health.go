package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
)

// HealthHandler handles health and readiness endpoints.
type HealthHandler struct {
	providerBaseURL string
}

// NewHealthHandler creates a new HealthHandler.
// providerBaseURL is used for the readiness check.
func NewHealthHandler(providerBaseURL string) *HealthHandler {
	return &HealthHandler{
		providerBaseURL: providerBaseURL,
	}
}

// Liveness always returns 200. Used by load balancers / k8s probes.
func (h *HealthHandler) Liveness(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "ok"})
}

// Readiness checks that the gateway is configured and ready to serve traffic.
// It makes a quick HEAD request to the provider to verify reachability.
func (h *HealthHandler) Readiness(c *fiber.Ctx) error {
	checks := fiber.Map{
		"config": "ok",
	}
	status := "ready"
	httpStatus := fiber.StatusOK

	// Provider reachability check with a short timeout
	providerStatus := checkProvider(h.providerBaseURL)
	checks["provider"] = providerStatus
	if providerStatus != "ok" {
		status = "not_ready"
		httpStatus = fiber.StatusServiceUnavailable
	}

	return c.Status(httpStatus).JSON(fiber.Map{
		"status": status,
		"checks": checks,
	})
}

// MetricsHandler serves the /metrics endpoint.
type MetricsHandler struct {
	snapshot func() map[string]any
}

// NewMetricsHandler creates a handler that serves metrics snapshots.
func NewMetricsHandler(snapshot func() map[string]any) *MetricsHandler {
	return &MetricsHandler{snapshot: snapshot}
}

// GetMetrics returns the current metrics as JSON.
func (h *MetricsHandler) GetMetrics(c *fiber.Ctx) error {
	return c.JSON(h.snapshot())
}

func checkProvider(baseURL string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/v1/models", nil)
	if err != nil {
		return "unreachable"
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "unreachable"
	}
	defer resp.Body.Close()

	// Any response (even 401) means the provider is reachable
	return "ok"
}
