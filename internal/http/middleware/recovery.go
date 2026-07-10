package middleware

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/stevenmolina22/gopher-gateway/internal/types"
)

// Recovery returns a middleware that recovers from panics and returns
// a 500 error envelope instead of crashing the process.
func Recovery() fiber.Handler {
	return func(c fiber.Ctx) (err error) {
		defer func() {
			if r := recover(); r != nil {
				requestID := requestid.FromContext(c)
				slog.Error("panic recovered",
					"request_id", requestID,
					"panic", r,
				)

				gatewayErr := types.NewInternalError("internal server error")
				err = c.Status(gatewayErr.HTTPStatus).JSON(types.ErrorEnvelope{
					Error:     gatewayErr,
					RequestID: requestID,
				})
			}
		}()
		return c.Next()
	}
}
