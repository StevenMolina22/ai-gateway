package router

import (
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/stevenmolina22/gopher-gateway/internal/types"
)

func ErrorHandler(c fiber.Ctx, err error) error {
	requestID := requestid.FromContext(c)

	if e, ok := err.(*fiber.Error); ok {
		var gatewayErr *types.GatewayError
		switch e.Code {
		case fiber.StatusRequestEntityTooLarge:
			gatewayErr = types.NewBodyTooLargeError()
		case fiber.StatusRequestTimeout:
			gatewayErr = types.NewRequestTimeoutError()
		default:
			gatewayErr = types.NewInternalError(e.Message)
		}

		return c.Status(gatewayErr.HTTPStatus).JSON(types.ErrorEnvelope{
			Error:     gatewayErr,
			RequestID: requestID,
		})
	}

	gatewayErr := types.NewInternalError("internal server error")
	return c.Status(gatewayErr.HTTPStatus).JSON(types.ErrorEnvelope{
		Error:     gatewayErr,
		RequestID: requestID,
	})
}

func notFoundHandler(c fiber.Ctx) error {
	requestID := requestid.FromContext(c)
	gatewayErr := types.NewNotFoundError(fmt.Sprintf("route not found: %s %s", c.Method(), c.Path()))
	return c.Status(gatewayErr.HTTPStatus).JSON(types.ErrorEnvelope{
		Error:     gatewayErr,
		RequestID: requestID,
	})
}
