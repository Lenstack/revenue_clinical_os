package auth

import (
	"context"
	"crypto/tls"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/Lenstack/revenue_clinical_os/internal/platform/config"
)

// NewRedisClient creates a new Redis client and manages its lifecycle.
func NewRedisClient(lc fx.Lifecycle, cfg *config.Config, logger *zap.Logger) (*redis.Client, error) {
	opts, err := redis.ParseURL(cfg.Redis.URL)
	if err != nil {
		// Fallback: manual configuration
		opts = &redis.Options{
			Addr:         cfg.Redis.URL,
			Password:     cfg.Redis.Password,
			DB:           0,
			DialTimeout:  5 * time.Second,
			ReadTimeout:  3 * time.Second,
			WriteTimeout: 3 * time.Second,
			PoolSize:     10,
			MinIdleConns: 3,
		}

		// Handle redis:// protocol parsing
		if strings.HasPrefix(cfg.Redis.URL, "redis://") {
			// Try to parse properly
			parsedOpts, parseErr := redis.ParseURL(cfg.Redis.URL)
			if parseErr == nil {
				opts = parsedOpts
			}
		}
	}

	if cfg.Redis.Password != "" {
		opts.Password = cfg.Redis.Password
	}

	if cfg.App.Env == "production" {
		opts.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
		}
	}

	client := redis.NewClient(opts)

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			logger.Info("Connecting to Redis", zap.String("addr", opts.Addr))
			if err := client.Ping(ctx).Err(); err != nil {
				return err
			}
			logger.Info("Redis connection established")
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.Info("Closing Redis connection")
			return client.Close()
		},
	})

	return client, nil
}
