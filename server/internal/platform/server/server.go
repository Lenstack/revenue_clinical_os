package server

import (
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/Lenstack/revenue_clinical_os/internal/platform/config"
	"github.com/Lenstack/revenue_clinical_os/internal/platform/middleware"
)

// NewFiberApp creates a new Fiber application instance.
func NewFiberApp(cfg *config.Config, logger *zap.Logger) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      cfg.App.Name,
		ErrorHandler: globalErrorHandler,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	})

	// Health check endpoint
	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":    "ok",
			"service":   cfg.App.Name,
			"timestamp": time.Now().UTC(),
		})
	})

	// Liveness and readiness probes
	app.Get("/livez", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "alive"})
	})
	app.Get("/readyz", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ready"})
	})

	return app
}

// globalErrorHandler handles panics and returns a consistent JSON error response.
func globalErrorHandler(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}

	return c.Status(code).JSON(fiber.Map{
		"success": false,
		"error": fiber.Map{
			"code":    "SYS_001",
			"message": err.Error(),
		},
		"request_id": c.Locals("request_id"),
		"timestamp":  time.Now().UTC(),
	})
}

// RegisterMiddleware registers the middleware stack in order.
func RegisterMiddleware(
	app *fiber.App,
	cfg *config.Config,
	logger *zap.Logger,
) {
	// Order: recover → requestid → cors → logger
	app.Use(middleware.NewRecover(logger))
	app.Use(middleware.NewRequestID())
	app.Use(middleware.NewCORS(cfg))
	app.Use(middleware.NewLogger(logger))
	// JWE auth and rate limiter are registered later (registered when they exist)
}

// RegisterRoutes registers the API routes.
func RegisterRoutes(app *fiber.App, cfg *config.Config, logger *zap.Logger) {
	// API v1 group - routes will be added in future sprints
	_ = app.Group("/api/v1")

	logger.Info("Routes registered",
		zap.String("env", cfg.App.Env),
		zap.Int("port", cfg.App.Port),
	)
}

// StartServer starts the Fiber server with graceful shutdown.
func StartServer(lc fx.Lifecycle, app *fiber.App, cfg *config.Config, logger *zap.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			addr := fmt.Sprintf(":%d", cfg.App.Port)
			logger.Info("Starting HTTP server", zap.String("addr", addr), zap.String("env", cfg.App.Env))

			go func() {
				if err := app.Listen(addr); err != nil {
					logger.Fatal("Failed to start server", zap.Error(err))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.Info("Shutting down HTTP server...")
			return app.ShutdownWithTimeout(30 * time.Second)
		},
	})
}
