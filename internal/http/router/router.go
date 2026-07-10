package router

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/gofiber/fiber/v3/middleware/timeout"
	"github.com/stevenmolina22/gopher-gateway/internal/http/handlers"
	"github.com/stevenmolina22/gopher-gateway/internal/http/middleware"
	"github.com/stevenmolina22/gopher-gateway/internal/observability"
	"github.com/stevenmolina22/gopher-gateway/internal/service"
)

type Deps struct {
	ProviderBaseURL string
	GatewayKeys     []string
	RequestTimeout  time.Duration
	Metrics         *observability.Metrics
	ChatService     service.ChatService
}

func Register(app *fiber.App, deps Deps) {
	registerMiddleware(app, deps.Metrics)
	registerPublicRoutes(app, deps.ProviderBaseURL, deps.Metrics)
	registerAPIRoutes(app, deps.GatewayKeys, deps.RequestTimeout, deps.ChatService)
	registerNotFound(app)
}

func registerMiddleware(app fiber.Router, metrics *observability.Metrics) {
	app.Use(requestid.New())
	app.Use(middleware.Recovery())
	app.Use(middleware.Logger())
	app.Use(middleware.Metrics(metrics))
}

func registerPublicRoutes(app fiber.Router, providerBaseURL string, metrics *observability.Metrics) {
	healthHandler := handlers.NewHealthHandler(providerBaseURL)
	app.Get("/healthz", healthHandler.Liveness)
	app.Get("/readyz", healthHandler.Readiness)

	metricsHandler := handlers.NewMetricsHandler(metrics.Snapshot)
	app.Get("/metrics", metricsHandler.GetMetrics)
}

func registerAPIRoutes(app fiber.Router, gatewayKeys []string, requestTimeout time.Duration, chatSvc service.ChatService) {
	api := app.Group("/v1", middleware.Auth(gatewayKeys))
	chatHandler := handlers.NewChatHandler(chatSvc)
	api.Post("/chat/completions", timeout.New(chatHandler.CreateChatCompletion, timeout.Config{Timeout: requestTimeout}))
}

func registerNotFound(app fiber.Router) {
	app.Use(notFoundHandler)
}
