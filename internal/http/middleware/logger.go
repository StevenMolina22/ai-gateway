package middleware

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

// Logger returns a middleware that logs each request in structured JSON format.
// It does not log the Authorization header value or request/response bodies.
func Logger() fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()

		err := c.Next()

		requestID := requestid.FromContext(c)
		latency := time.Since(start).Milliseconds()

		slog.Info("request",
			"request_id", requestID,
			"method", c.Method(),
			"path", c.Path(),
			"status", c.Response().StatusCode(),
			"latency_ms", latency,
			"client_ip", c.IP(),
		)

		return err
	}
}
