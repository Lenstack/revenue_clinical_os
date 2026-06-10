package middleware

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

func TestNewRecover(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	app := fiber.New()
	app.Use(NewRecover(logger))

	app.Get("/panic", func(c fiber.Ctx) error {
		panic("test panic")
	})

	req := httptest.NewRequest("GET", "/panic", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	if resp.StatusCode != 500 {
		t.Errorf("StatusCode = %d, want 500", resp.StatusCode)
	}

	var body map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("json.Decode() error = %v", err)
	}

	if body["success"] != false {
		t.Error("success should be false")
	}

	errorDetail := body["error"].(map[string]interface{})
	if errorDetail["code"] != "SYS_001" {
		t.Errorf("error.code = %q, want %q", errorDetail["code"], "SYS_001")
	}
}

func TestNewRecover_NoPanic(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	app := fiber.New()
	app.Use(NewRecover(logger))

	app.Get("/ok", func(c fiber.Ctx) error {
		return c.SendString("OK")
	})

	req := httptest.NewRequest("GET", "/ok", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
	}
}

func TestNewRecover_PanicWithError(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	app := fiber.New()
	app.Use(NewRecover(logger))

	app.Get("/panic-error", func(c fiber.Ctx) error {
		panic("internal error")
	})

	req := httptest.NewRequest("GET", "/panic-error", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	if resp.StatusCode != 500 {
		t.Errorf("StatusCode = %d, want 500", resp.StatusCode)
	}
}
