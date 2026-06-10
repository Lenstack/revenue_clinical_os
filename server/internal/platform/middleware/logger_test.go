package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestNewLogger(t *testing.T) {
	observedCore, observedLogs := observer.New(zapcore.InfoLevel)
	logger := zap.New(observedCore)

	app := fiber.New()
	app.Use(NewRequestID())
	app.Use(NewLogger(logger))

	app.Get("/test", func(c fiber.Ctx) error {
		return c.SendString("OK")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
	}

	// Check that a log entry was created
	entries := observedLogs.All()
	if len(entries) != 1 {
		t.Fatalf("Expected 1 log entry, got %d", len(entries))
	}

	entry := entries[0]
	if entry.Message != "HTTP Request" {
		t.Errorf("Message = %q, want %q", entry.Message, "HTTP Request")
	}

	// Check context fields
	hasMethod := false
	hasPath := false
	hasStatus := false
	for _, field := range entry.Context {
		switch field.Key {
		case "method":
			hasMethod = true
			if field.String != "GET" {
				t.Errorf("method = %q, want %q", field.String, "GET")
			}
		case "path":
			hasPath = true
			if field.String != "/test" {
				t.Errorf("path = %q, want %q", field.String, "/test")
			}
		case "status":
			hasStatus = true
		}
	}

	if !hasMethod {
		t.Error("Log entry missing 'method' field")
	}
	if !hasPath {
		t.Error("Log entry missing 'path' field")
	}
	if !hasStatus {
		t.Error("Log entry missing 'status' field")
	}
}

func TestNewLogger_ErrorResponse(t *testing.T) {
	observedCore, observedLogs := observer.New(zapcore.InfoLevel)
	logger := zap.New(observedCore)

	app := fiber.New()
	app.Use(NewRequestID())
	app.Use(NewLogger(logger))

	app.Get("/error", func(c fiber.Ctx) error {
		return c.SendStatus(500)
	})

	req := httptest.NewRequest("GET", "/error", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	if resp.StatusCode != 500 {
		t.Errorf("StatusCode = %d, want 500", resp.StatusCode)
	}

	entries := observedLogs.All()
	if len(entries) == 0 {
		t.Fatal("Expected a log entry")
	}

	lastEntry := entries[len(entries)-1]
	var statusField int64
	for _, field := range lastEntry.Context {
		if field.Key == "status" {
			statusField = field.Integer
		}
	}
	if statusField != 500 {
		t.Errorf("status = %d, want 500", statusField)
	}
}
