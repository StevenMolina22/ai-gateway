package main

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/gofiber/fiber/v2/middleware/timeout"
	"github.com/stevenmolina22/ai-gateway/internal/config"
	"github.com/stevenmolina22/ai-gateway/internal/http/handlers"
	"github.com/stevenmolina22/ai-gateway/internal/http/middleware"
	"github.com/stevenmolina22/ai-gateway/internal/observability"
	"github.com/stevenmolina22/ai-gateway/internal/provider"
	"github.com/stevenmolina22/ai-gateway/internal/provider/anthropic"
	"github.com/stevenmolina22/ai-gateway/internal/provider/openai"
	"github.com/stevenmolina22/ai-gateway/internal/service"
	"github.com/stevenmolina22/ai-gateway/internal/types"
)

func main() {
	// Setup structured logging
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	// Load and validate config
	cfg := config.Load()

	// Create Fiber app
	app := fiber.New(fiber.Config{
		BodyLimit:             cfg.MaxBodyBytes,
		ReadTimeout:           time.Duration(cfg.RequestTimeoutMs) * time.Millisecond,
		WriteTimeout:          time.Duration(cfg.RequestTimeoutMs) * time.Millisecond,
		DisableStartupMessage: true,
		// Custom error handler for body-too-large and other Fiber errors
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			requestID, _ := c.Locals("requestid").(string)

			// Fiber returns a *fiber.Error for framework-level errors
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
		},
	})

	// --- Metrics registry ---
	metrics := observability.NewMetrics(1000)

	// --- Global middleware (applied to all routes) ---
	app.Use(requestid.New())
	app.Use(middleware.Recovery())
	app.Use(middleware.Logger())
	app.Use(middleware.Metrics(metrics))

	// --- Health + metrics endpoints (no auth) ---
	healthHandler := handlers.NewHealthHandler(cfg.ProviderBaseURL)
	app.Get("/healthz", healthHandler.Liveness)
	app.Get("/readyz", healthHandler.Readiness)

	metricsHandler := handlers.NewMetricsHandler(metrics.Snapshot)
	app.Get("/metrics", metricsHandler.GetMetrics)

	// --- Provider + Service wiring ---
	var p provider.Provider
	switch cfg.ProviderType {
	case config.ProviderAnthropic:
		p = anthropic.NewClient(cfg.ProviderBaseURL, cfg.ProviderAPIKey, cfg.RequestTimeoutMs, metrics)
	default:
		p = openai.NewClient(cfg.ProviderBaseURL, cfg.ProviderAPIKey, cfg.RequestTimeoutMs, metrics)
	}
	chatSvc := service.NewChatService(p)

	// --- Authed API routes ---
	api := app.Group("/v1", middleware.Auth(cfg.GatewayKeys))
	chatHandler := handlers.NewChatHandler(chatSvc)
	timeoutDuration := time.Duration(cfg.RequestTimeoutMs) * time.Millisecond
	api.Post("/chat/completions", timeout.NewWithContext(chatHandler.CreateChatCompletion, timeoutDuration))

	// --- 404 catch-all ---
	app.Use(func(c *fiber.Ctx) error {
		requestID, _ := c.Locals("requestid").(string)
		gatewayErr := types.NewNotFoundError(fmt.Sprintf("route not found: %s %s", c.Method(), c.Path()))
		return c.Status(gatewayErr.HTTPStatus).JSON(types.ErrorEnvelope{
			Error:     gatewayErr,
			RequestID: requestID,
		})
	})

	// --- Start server ---
	addr := fmt.Sprintf(":%d", cfg.Port)
	slog.Info("starting gateway", "addr", addr)
	if err := app.Listen(addr); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}
