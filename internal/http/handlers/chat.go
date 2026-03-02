package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/stevenmolina22/ai-gateway/internal/service"
	"github.com/stevenmolina22/ai-gateway/internal/types"
	"github.com/stevenmolina22/ai-gateway/internal/validation"
)

// ChatHandler handles chat completion requests.
type ChatHandler struct {
	svc service.ChatService
}

// NewChatHandler creates a new ChatHandler backed by the given service.
func NewChatHandler(svc service.ChatService) *ChatHandler {
	return &ChatHandler{svc: svc}
}

// CreateChatCompletion handles POST /v1/chat/completions.
// Flow: parse body -> validate -> call service -> return response or error.
func (h *ChatHandler) CreateChatCompletion(c *fiber.Ctx) error {
	requestID, _ := c.Locals("requestid").(string)

	// 1. Parse JSON body
	var req types.ChatCompletionRequest
	if err := c.BodyParser(&req); err != nil {
		gatewayErr := types.NewInvalidRequestError("invalid JSON body: "+err.Error(), "body")
		return c.Status(gatewayErr.HTTPStatus).JSON(types.ErrorEnvelope{
			Error:     gatewayErr,
			RequestID: requestID,
		})
	}

	// 2. Validate
	if gatewayErr := validation.ValidateChatRequest(&req); gatewayErr != nil {
		return c.Status(gatewayErr.HTTPStatus).JSON(types.ErrorEnvelope{
			Error:     gatewayErr,
			RequestID: requestID,
		})
	}

	// 3. Call service
	resp, gatewayErr := h.svc.CreateChatCompletion(c.UserContext(), &req)
	if gatewayErr != nil {
		return c.Status(gatewayErr.HTTPStatus).JSON(types.ErrorEnvelope{
			Error:     gatewayErr,
			RequestID: requestID,
		})
	}

	// 4. Return success
	return c.JSON(resp)
}
