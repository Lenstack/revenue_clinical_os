package auth

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestGetClaims_NilWhenNoClaims(t *testing.T) {
	app := fiber.New()

	app.Get("/test", func(c fiber.Ctx) error {
		claims := GetClaims(c)
		if claims != nil {
			t.Error("GetClaims() should return nil when no claims in context")
		}
		return nil
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
	}
}

func TestGetClaims_WithClaims(t *testing.T) {
	app := fiber.New()

	app.Get("/test", func(c fiber.Ctx) error {
		c.Locals("claims", &JWTClaims{Sub: "user-1", ClinicID: "clinic-1", Role: "ADMIN"})
		claims := GetClaims(c)
		if claims == nil {
			t.Fatal("GetClaims() should return claims when set in context")
		}
		if claims.Sub != "user-1" {
			t.Errorf("Sub = %q, want %q", claims.Sub, "user-1")
		}
		if claims.ClinicID != "clinic-1" {
			t.Errorf("ClinicID = %q, want %q", claims.ClinicID, "clinic-1")
		}
		if claims.Role != "ADMIN" {
			t.Errorf("Role = %q, want %q", claims.Role, "ADMIN")
		}
		return nil
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
	}
}

func TestGetClaims_WrongTypeInContext(t *testing.T) {
	app := fiber.New()

	app.Get("/test", func(c fiber.Ctx) error {
		c.Locals("claims", "this is not a *JWTClaims")
		claims := GetClaims(c)
		if claims != nil {
			t.Error("GetClaims() should return nil when context value is wrong type")
		}
		return nil
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
	}
}

func TestNewRLSMiddleware_ReturnsHandler(t *testing.T) {
	// With a nil db pool, the middleware should still return a callable handler
	// that calls c.Next() on Acquire failure.
	mw := NewRLSMiddleware(nil)
	if mw == nil {
		t.Fatal("NewRLSMiddleware() returned nil")
	}

	// Test that handler is callable and returns nil (c.Next())
	app := fiber.New()
	app.Use(mw)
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
}
