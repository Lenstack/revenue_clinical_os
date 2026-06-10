package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestNewRequestID(t *testing.T) {
	app := fiber.New()
	app.Use(NewRequestID())

	app.Get("/test", func(c fiber.Ctx) error {
		return c.SendString("OK")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	requestID := resp.Header.Get("X-Request-ID")
	if requestID == "" {
		t.Error("X-Request-ID header should not be empty")
	}
}

func TestNewRequestID_PreservesClientID(t *testing.T) {
	app := fiber.New()
	app.Use(NewRequestID())

	app.Get("/test", func(c fiber.Ctx) error {
		return c.SendString("OK")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Request-ID", "client-provided-id")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	requestID := resp.Header.Get("X-Request-ID")
	if requestID != "client-provided-id" {
		t.Errorf("X-Request-ID = %q, want %q", requestID, "client-provided-id")
	}
}

func TestNewRequestID_Context(t *testing.T) {
	app := fiber.New()
	app.Use(NewRequestID())

	app.Get("/test", func(c fiber.Ctx) error {
		rid := c.Locals("request_id")
		if rid == nil {
			t.Error("request_id should be set in locals")
		}
		return c.JSON(fiber.Map{"id": rid})
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	if resp.Header.Get("X-Request-ID") == "" {
		t.Error("Response should have X-Request-ID header")
	}
}

func TestNewRequestID_UniquePerRequest(t *testing.T) {
	app := fiber.New()
	app.Use(NewRequestID())

	app.Get("/test", func(c fiber.Ctx) error {
		return c.SendString("OK")
	})

	req1 := httptest.NewRequest("GET", "/test", nil)
	resp1, _ := app.Test(req1)
	id1 := resp1.Header.Get("X-Request-ID")

	req2 := httptest.NewRequest("GET", "/test", nil)
	resp2, _ := app.Test(req2)
	id2 := resp2.Header.Get("X-Request-ID")

	if id1 == id2 {
		t.Error("Two requests should have different X-Request-IDs")
	}
}
