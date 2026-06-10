package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/Lenstack/revenue_clinical_os/internal/platform/config"
	"github.com/Lenstack/revenue_clinical_os/internal/platform/observability"
)

func main() {
	app := fx.New(
		fx.Provide(
			config.NewConfig,
			observability.NewLogger,
		),

		fx.Invoke(func(lc fx.Lifecycle, cfg *config.Config, logger *zap.Logger) {
			lc.Append(fx.Hook{
				OnStart: func(ctx context.Context) error {
					logger.Info("Agent-runner starting",
						zap.Int("concurrency", cfg.Agents.Runner.Concurrency),
						zap.Duration("poll_interval", cfg.Agents.Runner.PollInterval),
					)
					// Agent runner logic will be implemented in PR #2
					return nil
				},
				OnStop: func(ctx context.Context) error {
					logger.Info("Agent-runner shutting down")
					return nil
				},
			})
		}),

		fx.NopLogger,
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		cancel()
	}()

	<-ctx.Done()
	logger, _ := observability.NewLogger(&config.Config{App: config.AppConfig{Env: "dev"}})
	logger.Info("Shutting down agent-runner...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()
	_ = app.Stop(shutdownCtx)
	os.Exit(0)
}
