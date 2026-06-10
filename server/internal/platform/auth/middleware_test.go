package auth

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

func TestJWEMiddleware_PublicRoutes(t *testing.T) {
	svc, err := NewJWEService(testConfig())
	if err != nil {
		t.Fatalf("NewJWEService() error = %v", err)
	}

	cfg := testConfig()
	app := fiber.New()
	app.Use(NewJWEMiddleware(svc, cfg))

	publicRoutes := []string{
		"/health",
		"/livez",
		"/readyz",
		"/api/v1/auth/login",
		"/api/v1/auth/register",
		"/api/v1/auth/refresh",
	}

	for _, route := range publicRoutes {
		t.Run(route, func(t *testing.T) {
			app.Get(route, func(c fiber.Ctx) error {
				return c.SendString("OK")
			})

			req := httptest.NewRequest("GET", route, nil)
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test() error = %v", err)
			}

			if resp.StatusCode != 200 {
				t.Errorf("Public route %s returned status %d, want 200", route, resp.StatusCode)
			}
		})
	}
}

func TestJWEMiddleware_MissingToken(t *testing.T) {
	svc, err := NewJWEService(testConfig())
	if err != nil {
		t.Fatalf("NewJWEService() error = %v", err)
	}

	cfg := testConfig()
	app := fiber.New()
	app.Use(NewJWEMiddleware(svc, cfg))

	app.Get("/api/v1/protected", func(c fiber.Ctx) error {
		return c.SendString("OK")
	})

	req := httptest.NewRequest("GET", "/api/v1/protected", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	if resp.StatusCode != 401 {
		t.Errorf("StatusCode = %d, want 401", resp.StatusCode)
	}

	var body map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("json.Decode() error = %v", err)
	}

	errorDetail := body["error"].(map[string]interface{})
	if errorDetail["code"] != "AUTH_002" {
		t.Errorf("error.code = %q, want %q", errorDetail["code"], "AUTH_002")
	}
}

func TestJWEMiddleware_ValidToken(t *testing.T) {
	svc, err := NewJWEService(testConfig())
	if err != nil {
		t.Fatalf("NewJWEService() error = %v", err)
	}

	cfg := testConfig()
	app := fiber.New()
	app.Use(NewJWEMiddleware(svc, cfg))

	app.Get("/api/v1/protected", func(c fiber.Ctx) error {
		claims := c.Locals("claims").(*JWTClaims)
		if claims == nil {
			t.Error("Claims should be set in context")
		}
		return c.JSON(fiber.Map{"sub": claims.Sub})
	})

	claims := testClaims()
	token, err := svc.GenerateAccessToken(claims)
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}

	req := httptest.NewRequest("GET", "/api/v1/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
	}
}

func TestJWEMiddleware_ExpiredToken(t *testing.T) {
	cfg := testConfig()
	cfg.Auth.AccessTokenTTL = -10 * time.Minute // expired 10 minutes ago

	svc, err := NewJWEService(cfg)
	if err != nil {
		t.Fatalf("NewJWEService() error = %v", err)
	}

	app := fiber.New()
	app.Use(NewJWEMiddleware(svc, cfg))

	app.Get("/api/v1/protected", func(c fiber.Ctx) error {
		return c.SendString("OK")
	})

	token, _ := svc.GenerateAccessToken(testClaims())

	req := httptest.NewRequest("GET", "/api/v1/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	if resp.StatusCode != 401 {
		t.Errorf("StatusCode = %d, want 401", resp.StatusCode)
	}
}

func TestJWEMiddleware_InvalidSignature(t *testing.T) {
	svc, err := NewJWEService(testConfig())
	if err != nil {
		t.Fatalf("NewJWEService() error = %v", err)
	}

	app := fiber.New()
	app.Use(NewJWEMiddleware(svc, testConfig()))

	app.Get("/api/v1/protected", func(c fiber.Ctx) error {
		return c.SendString("OK")
	})

	// Generate a token from a DIFFERENT service (different keys)
	svc2, _ := NewJWEService(testConfig())
	token, _ := svc2.GenerateAccessToken(testClaims())

	req := httptest.NewRequest("GET", "/api/v1/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	if resp.StatusCode != 401 {
		t.Errorf("StatusCode = %d, want 401 (different service keys)", resp.StatusCode)
	}
}

func TestJWEMiddleware_ClaimsInContext(t *testing.T) {
	svc, err := NewJWEService(testConfig())
	if err != nil {
		t.Fatalf("NewJWEService() error = %v", err)
	}

	cfg := testConfig()
	app := fiber.New()
	app.Use(NewJWEMiddleware(svc, cfg))

	claims := testClaims()
	claims.ClinicID = "test-clinic-id"
	claims.Role = "DENTIST"

	token, _ := svc.GenerateAccessToken(claims)

	app.Get("/api/v1/protected", func(c fiber.Ctx) error {
		ctxClaims := c.Locals("claims").(*JWTClaims)
		return c.JSON(fiber.Map{
			"clinic_id": ctxClaims.ClinicID,
			"role":      ctxClaims.Role,
			"sub":       ctxClaims.Sub,
		})
	})

	req := httptest.NewRequest("GET", "/api/v1/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	var body map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&body)

	if body["clinic_id"] != "test-clinic-id" {
		t.Errorf("clinic_id = %v, want test-clinic-id", body["clinic_id"])
	}
	if body["role"] != "DENTIST" {
		t.Errorf("role = %v, want DENTIST", body["role"])
	}
}
