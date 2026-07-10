package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/stevenmolina22/gopher-gateway/internal/types"
)

// Auth returns a middleware that validates the Authorization: Bearer <key>
// header against a set of allowed gateway keys.
func Auth(validKeys []string) fiber.Handler {
	keySet := make(map[string]struct{}, len(validKeys))
	for _, k := range validKeys {
		keySet[k] = struct{}{}
	}

	return func(c fiber.Ctx) error {
		header := c.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			return sendAuthError(c, "missing or malformed Authorization header")
		}

		key := strings.TrimPrefix(header, "Bearer ")
		if key == "" {
			return sendAuthError(c, "missing API key")
		}

		if _, ok := keySet[key]; !ok {
			return sendAuthError(c, "invalid API key")
		}

		c.Locals("api_key", key)
		return c.Next()
	}
}

func sendAuthError(c fiber.Ctx, message string) error {
	requestID := requestid.FromContext(c)
	gatewayErr := types.NewUnauthorizedError(message)
	return c.Status(gatewayErr.HTTPStatus).JSON(types.ErrorEnvelope{
		Error:     gatewayErr,
		RequestID: requestID,
	})
}
