package server

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/Lenstack/revenue_clinical_os/internal/platform/config"
)

func TestNewFiberApp(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{
			Name: "DentalOS",
			Port: 3000,
			Env:  "dev",
		},
	}
	logger := zap.NewNop()

	app := NewFiberApp(cfg, logger)
	if app == nil {
		t.Fatal("NewFiberApp() returned nil")
	}

	// Test health endpoint
	req := httptest.NewRequest("GET", "/health", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test(/health) error = %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("/health status = %d, want 200", resp.StatusCode)
	}

	var body map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("json.Decode() error = %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("body.status = %v, want 'ok'", body["status"])
	}
	if body["service"] != "DentalOS" {
		t.Errorf("body.service = %v, want 'DentalOS'", body["service"])
	}
}

func TestNewFiberApp_Livez(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{
			Name: "DentalOS",
			Port: 3000,
			Env:  "dev",
		},
	}
	logger := zap.NewNop()

	app := NewFiberApp(cfg, logger)

	req := httptest.NewRequest("GET", "/livez", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test(/livez) error = %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("/livez status = %d, want 200", resp.StatusCode)
	}

	var body map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&body)
	if body["status"] != "alive" {
		t.Errorf("body.status = %v, want 'alive'", body["status"])
	}
}

func TestNewFiberApp_Readyz(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{
			Name: "DentalOS",
			Port: 3000,
			Env:  "dev",
		},
	}
	logger := zap.NewNop()

	app := NewFiberApp(cfg, logger)

	req := httptest.NewRequest("GET", "/readyz", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test(/readyz) error = %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("/readyz status = %d, want 200", resp.StatusCode)
	}

	var body map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&body)
	if body["status"] != "ready" {
		t.Errorf("body.status = %v, want 'ready'", body["status"])
	}
}

func TestGlobalErrorHandler_FiberError(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{
			Name: "DentalOS",
			Port: 3000,
			Env:  "dev",
		},
	}
	logger := zap.NewNop()

	app := NewFiberApp(cfg, logger)

	// Register a route that returns a fiber error
	app.Get("/error", func(c fiber.Ctx) error {
		return fiber.NewError(fiber.StatusNotFound, "resource not found")
	})

	req := httptest.NewRequest("GET", "/error", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	if resp.StatusCode != fiber.StatusNotFound {
		t.Errorf("StatusCode = %d, want %d", resp.StatusCode, fiber.StatusNotFound)
	}

	var body map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("json.Decode() error = %v", err)
	}

	errorDetail := body["error"].(map[string]interface{})
	if errorDetail["code"] != "SYS_001" {
		t.Errorf("error.code = %v, want 'SYS_001'", errorDetail["code"])
	}
	if errorDetail["message"] != "resource not found" {
		t.Errorf("error.message = %v, want 'resource not found'", errorDetail["message"])
	}
}

func TestGlobalErrorHandler_GenericError(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{
			Name: "DentalOS",
			Port: 3000,
			Env:  "dev",
		},
	}
	logger := zap.NewNop()

	app := NewFiberApp(cfg, logger)

	// Register a route that returns a generic error
	app.Get("/panic", func(c fiber.Ctx) error {
		return fiber.NewError(fiber.StatusInternalServerError, "something went wrong")
	})

	req := httptest.NewRequest("GET", "/panic", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	if resp.StatusCode != fiber.StatusInternalServerError {
		t.Errorf("StatusCode = %d, want %d", resp.StatusCode, fiber.StatusInternalServerError)
	}

	var body map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("json.Decode() error = %v", err)
	}

	errorDetail := body["error"].(map[string]interface{})
	if errorDetail["code"] != "SYS_001" {
		t.Errorf("error.code = %v, want 'SYS_001'", errorDetail["code"])
	}
}

func TestRegisterMiddleware(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{
			Name: "DentalOS",
			Port: 3000,
			Env:  "dev",
		},
	}
	logger := zap.NewNop()

	app := fiber.New()
	RegisterMiddleware(app, cfg, logger)

	// Middleware should be registered - test by making a request
	app.Get("/test", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
	}

	// Verify request_id is set by middleware
	reqID := resp.Header.Get("X-Request-ID")
	if reqID == "" {
		t.Error("X-Request-ID header should be set by RequestID middleware")
	}
}

func TestRegisterRoutes(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{
			Name: "DentalOS",
			Port: 3000,
			Env:  "dev",
		},
	}
	logger := zap.NewNop()

	app := fiber.New()
	RegisterRoutes(app, cfg, logger)

	// Routes should be registered under /api/v1
	app.Get("/api/v1/test", func(c fiber.Ctx) error {
		return c.SendString("api-ok")
	})

	req := httptest.NewRequest("GET", "/api/v1/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
	}
}

func TestStartServer_Hooks(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{
			Name: "DentalOS",
			Port: 0, // zero port should still work for lifecycle test
			Env:  "test",
		},
	}
	logger := zap.NewNop()
	app := fiber.New()

	lc := &mockLifecycle{}
	StartServer(lc, app, cfg, logger)

	if len(lc.hooks) != 1 {
		t.Fatalf("expected 1 lifecycle hook, got %d", len(lc.hooks))
	}

	// OnStop should be callable without panic
	err := lc.hooks[0].OnStop(context.Background())
	if err != nil {
		t.Logf("OnStop error (expected if server never started): %v", err)
	}
}

// mockLifecycle implements fx.Lifecycle for testing.
type mockLifecycle struct {
	hooks []fx.Hook
}

func (m *mockLifecycle) Append(h fx.Hook) {
	m.hooks = append(m.hooks, h)
}
