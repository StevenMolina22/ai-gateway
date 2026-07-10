package middleware

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stevenmolina22/gopher-gateway/internal/observability"
)

// Metrics returns a middleware that records per-request metrics.
func Metrics(m *observability.Metrics) fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()

		err := c.Next()

		durationMs := time.Since(start).Milliseconds()
		key := fmt.Sprintf("%s:%s:%d", c.Method(), c.Path(), c.Response().StatusCode())
		m.RecordRequest(key, durationMs)

		return err
	}
}
