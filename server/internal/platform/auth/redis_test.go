package auth

import (
	"context"
	"testing"

	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/Lenstack/revenue_clinical_os/internal/platform/config"
)

// mockLifecycle implements fx.Lifecycle for testing.
type mockLifecycle struct {
	hooks []fx.Hook
}

func (m *mockLifecycle) Append(h fx.Hook) {
	m.hooks = append(m.hooks, h)
}

func TestNewRedisClient_URLParsing(t *testing.T) {
	logger := zap.NewNop()
	lc := &mockLifecycle{}

	cfg := &config.Config{
		Redis: config.RedisConfig{
			URL: "redis://localhost:6379/0",
		},
		App: config.AppConfig{
			Env: "dev",
		},
	}

	client, err := NewRedisClient(lc, cfg, logger)
	if err != nil {
		t.Fatalf("NewRedisClient() error = %v", err)
	}
	if client == nil {
		t.Fatal("NewRedisClient() returned nil")
	}
	defer client.Close()

	// Verify hooks were appended
	if len(lc.hooks) != 1 {
		t.Errorf("expected 1 lifecycle hook, got %d", len(lc.hooks))
	}
}

func TestNewRedisClient_FallbackToManualConfig(t *testing.T) {
	logger := zap.NewNop()
	lc := &mockLifecycle{}

	// Non-redis URL will trigger manual config fallback
	cfg := &config.Config{
		Redis: config.RedisConfig{
			URL: "localhost:6379",
		},
		App: config.AppConfig{
			Env: "dev",
		},
	}

	client, err := NewRedisClient(lc, cfg, logger)
	if err != nil {
		t.Fatalf("NewRedisClient() error = %v", err)
	}
	if client == nil {
		t.Fatal("NewRedisClient() returned nil")
	}
	defer client.Close()
}

func TestNewRedisClient_NilRedisConfig(t *testing.T) {
	logger := zap.NewNop()
	lc := &mockLifecycle{}

	// Empty URL should still work with fallback
	cfg := &config.Config{
		Redis: config.RedisConfig{
			URL: "",
		},
		App: config.AppConfig{
			Env: "dev",
		},
	}

	client, err := NewRedisClient(lc, cfg, logger)
	if err != nil {
		t.Fatalf("NewRedisClient() with empty URL error = %v", err)
	}
	if client == nil {
		t.Fatal("NewRedisClient() returned nil")
	}
	defer client.Close()
}

func TestNewRedisClient_ProductionTLS(t *testing.T) {
	logger := zap.NewNop()
	lc := &mockLifecycle{}

	cfg := &config.Config{
		Redis: config.RedisConfig{
			URL:      "redis://localhost:6379",
			Password: "secret",
		},
		App: config.AppConfig{
			Env: "production",
		},
	}

	client, err := NewRedisClient(lc, cfg, logger)
	if err != nil {
		t.Fatalf("NewRedisClient() error = %v", err)
	}
	if client == nil {
		t.Fatal("NewRedisClient() returned nil")
	}
	defer client.Close()
}

func TestNewRedisClient_WithPassword(t *testing.T) {
	logger := zap.NewNop()
	lc := &mockLifecycle{}

	cfg := &config.Config{
		Redis: config.RedisConfig{
			URL:      "localhost:6379",
			Password: "test-password",
		},
		App: config.AppConfig{
			Env: "dev",
		},
	}

	client, err := NewRedisClient(lc, cfg, logger)
	if err != nil {
		t.Fatalf("NewRedisClient() error = %v", err)
	}
	if client == nil {
		t.Fatal("NewRedisClient() returned nil")
	}
	defer client.Close()
}

func TestNewRedisClient_HooksExecutable(t *testing.T) {
	logger := zap.NewNop()
	lc := &mockLifecycle{}

	// Use a non-routable address so OnStart fails gracefully
	cfg := &config.Config{
		Redis: config.RedisConfig{
			URL: "redis://127.0.0.1:1", // unlikely to succeed
		},
		App: config.AppConfig{
			Env: "dev",
		},
	}

	client, err := NewRedisClient(lc, cfg, logger)
	if err != nil {
		t.Fatalf("NewRedisClient() error = %v", err)
	}
	if client == nil {
		t.Fatal("NewRedisClient() returned nil")
	}
	defer client.Close()

	// Execute the OnStart hook
	for _, h := range lc.hooks {
		// OnStart should fail to connect but not crash
		err := h.OnStart(context.Background())
		if err == nil {
			t.Log("OnStart succeeded (unexpected - Redis may be running)")
		}
	}
}

func TestNewRedisClient_OnStopExecutable(t *testing.T) {
	logger := zap.NewNop()
	lc := &mockLifecycle{}

	cfg := &config.Config{
		Redis: config.RedisConfig{
			URL: "redis://127.0.0.1:1",
		},
		App: config.AppConfig{
			Env: "dev",
		},
	}

	client, err := NewRedisClient(lc, cfg, logger)
	if err != nil {
		t.Fatalf("NewRedisClient() error = %v", err)
	}
	defer client.Close()

	for _, h := range lc.hooks {
		// OnStop should close gracefully even if never started
		err := h.OnStop(context.Background())
		if err != nil {
			t.Logf("OnStop error (expected if not started): %v", err)
		}
	}
}
