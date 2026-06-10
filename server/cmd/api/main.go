package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/fx"

	"github.com/Lenstack/revenue_clinical_os/internal/platform/auth"
	"github.com/Lenstack/revenue_clinical_os/internal/platform/config"
	"github.com/Lenstack/revenue_clinical_os/internal/platform/observability"
	"github.com/Lenstack/revenue_clinical_os/internal/platform/server"
)

func main() {
	app := fx.New(
		// Core infrastructure
		fx.Provide(
			config.NewConfig,
			observability.NewLogger,
			server.NewFiberApp,
		),

		// Redis
		fx.Provide(auth.NewRedisClient),

		// Auth services
		fx.Provide(
			auth.NewJWEService,
		),
		fx.Provide(
			func(svc *auth.JWEService) *auth.RefreshHandler {
				store := auth.NewRefreshTokenStore()
				return auth.NewRefreshHandler(svc, store)
			},
		),

		// Rate limiter
		fx.Provide(auth.NewRateLimiter),

		// Invoke startup operations
		fx.Invoke(
			server.RegisterMiddleware,
			server.RegisterRoutes,
			server.StartServer,
		),
	)

	// Handle graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		cancel()
	}()

	// Start the application
	if err := app.Start(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start application: %v\n", err)
		os.Exit(1)
	}

	// Wait for shutdown signal
	<-ctx.Done()

	// Graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := app.Stop(shutdownCtx); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to stop application: %v\n", err)
		os.Exit(1)
	}
}
