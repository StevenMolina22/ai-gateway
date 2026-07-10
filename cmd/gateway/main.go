package main

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stevenmolina22/gopher-gateway/internal/config"
	"github.com/stevenmolina22/gopher-gateway/internal/http/router"
	"github.com/stevenmolina22/gopher-gateway/internal/observability"
	"github.com/stevenmolina22/gopher-gateway/internal/provider"
	"github.com/stevenmolina22/gopher-gateway/internal/provider/anthropic"
	"github.com/stevenmolina22/gopher-gateway/internal/provider/openai"
	"github.com/stevenmolina22/gopher-gateway/internal/service"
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
		BodyLimit:    cfg.MaxBodyBytes,
		ReadTimeout:  time.Duration(cfg.RequestTimeoutMs) * time.Millisecond,
		WriteTimeout: time.Duration(cfg.RequestTimeoutMs) * time.Millisecond,
		ErrorHandler: router.ErrorHandler,
	})

	// --- Metrics registry ---
	metrics := observability.NewMetrics(1000)

	// --- Provider + Service wiring ---
	var p provider.Provider
	switch cfg.ProviderType {
	case config.ProviderAnthropic:
		p = anthropic.NewClient(cfg.ProviderBaseURL, cfg.ProviderAPIKey, cfg.RequestTimeoutMs, metrics)
	default:
		p = openai.NewClient(cfg.ProviderBaseURL, cfg.ProviderAPIKey, cfg.RequestTimeoutMs, metrics)
	}
	chatSvc := service.NewChatService(p)

	router.Register(app, router.Deps{
		ProviderBaseURL: cfg.ProviderBaseURL,
		GatewayKeys:     cfg.GatewayKeys,
		RequestTimeout:  time.Duration(cfg.RequestTimeoutMs) * time.Millisecond,
		Metrics:         metrics,
		ChatService:     chatSvc,
	})

	// --- Start server ---
	addr := fmt.Sprintf(":%d", cfg.Port)
	slog.Info("starting gateway", "addr", addr)
	if err := app.Listen(addr, fiber.ListenConfig{DisableStartupMessage: true}); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}
