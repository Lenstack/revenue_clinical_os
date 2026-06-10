package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"github.com/Lenstack/revenue_clinical_os/internal/platform/config"
)

func TestNewCORS_Dev(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{Env: "dev"},
	}

	app := fiber.New()
	app.Use(NewCORS(cfg))

	app.Get("/test", func(c fiber.Ctx) error {
		return c.SendString("OK")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	origin := resp.Header.Get("Access-Control-Allow-Origin")
	if origin == "" {
		t.Errorf("Access-Control-Allow-Origin should not be empty")
	}
}

func TestNewCORS_Prod(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{Env: "production"},
	}

	app := fiber.New()
	app.Use(NewCORS(cfg))

	app.Get("/test", func(c fiber.Ctx) error {
		return c.SendString("OK")
	})

	// Test with allowed origin
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "https://app.dentalos.app")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	origin := resp.Header.Get("Access-Control-Allow-Origin")
	if origin == "" {
		t.Error("Access-Control-Allow-Origin should be set")
	}
}

func TestNewCORS_Headers(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{Env: "dev"},
	}

	app := fiber.New()
	app.Use(NewCORS(cfg))

	app.Options("/test", func(c fiber.Ctx) error {
		return c.SendStatus(204)
	})

	req := httptest.NewRequest("OPTIONS", "/test", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "POST")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	if resp.Header.Get("Access-Control-Allow-Methods") == "" {
		t.Error("Access-Control-Allow-Methods should be set")
	}
	if resp.Header.Get("Access-Control-Allow-Headers") == "" {
		t.Error("Access-Control-Allow-Headers should be set")
	}
}
