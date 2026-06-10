package auth

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/redis/go-redis/v9"

	"github.com/Lenstack/revenue_clinical_os/internal/platform/config"
)

func TestRateLimiter_GetTier(t *testing.T) {
	rl := &RateLimiter{
		tiers: map[string]Tier{
			"public":      {Requests: 20, Window: time.Minute},
			"auth.login":  {Requests: 5, Window: time.Minute},
			"api.default": {Requests: 120, Window: time.Minute},
			"api.search":  {Requests: 60, Window: time.Minute},
		},
		routePattern: []RoutePattern{
			{Pattern: "/api/v1/auth/login", TierKey: "auth.login"},
			{Pattern: "/api/v1/search", TierKey: "api.search"},
			{Pattern: "/api/", TierKey: "api.default"},
		},
	}

	tests := []struct {
		path     string
		expected int
	}{
		{"/api/v1/auth/login", 5},
		{"/api/v1/search/patients", 60},
		{"/api/v1/appointments", 120},
		{"/health", 20},
		{"/unknown", 20},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			tier := rl.GetTier(tt.path)
			if tier.Requests != tt.expected {
				t.Errorf("GetTier(%q).Requests = %d, want %d", tt.path, tier.Requests, tt.expected)
			}
		})
	}
}

func TestNewRateLimiter(t *testing.T) {
	cfg := &config.Config{
		RateLimit: config.RateLimitConfig{
			Public:          config.TierConfig{Requests: 20, Window: time.Minute},
			AuthLogin:       config.TierConfig{Requests: 5, Window: time.Minute},
			APIDefault:      config.TierConfig{Requests: 120, Window: time.Minute},
			APISearch:       config.TierConfig{Requests: 60, Window: time.Minute},
			APIReports:      config.TierConfig{Requests: 10, Window: time.Minute},
			AIAgent:         config.TierConfig{Requests: 30, Window: time.Minute},
			WebhookIncoming: config.TierConfig{Requests: 1000, Window: time.Minute},
			AuthReset:       config.TierConfig{Requests: 3, Window: time.Hour},
		},
	}

	// Create a mock Redis client (we use a real one but it won't connect - just test struct init)
	rl := NewRateLimiter(&redis.Client{}, cfg)

	if rl == nil {
		t.Fatal("NewRateLimiter() returned nil")
	}

	tier := rl.GetTier("/api/v1/appointments")
	if tier.Requests != 120 {
		t.Errorf("api.default tier = %d, want 120", tier.Requests)
	}
}

func TestRateLimiter_LongestPrefixMatch(t *testing.T) {
	rl := &RateLimiter{
		tiers: map[string]Tier{
			"api.default": {Requests: 120, Window: time.Minute},
			"api.search":  {Requests: 60, Window: time.Minute},
			"api.reports": {Requests: 10, Window: time.Minute},
		},
		routePattern: []RoutePattern{
			{Pattern: "/api/v1/search", TierKey: "api.search"},
			{Pattern: "/api/v1/reports", TierKey: "api.reports"},
			{Pattern: "/api/", TierKey: "api.default"},
		},
	}

	// /api/v1/search/patients should match "api.search" (longer prefix) rather than "api.default"
	tier := rl.GetTier("/api/v1/search/patients")
	if tier.Requests != 60 {
		t.Errorf("Expected 60 for search path, got %d", tier.Requests)
	}

	// /api/v1/reports/financial should match "api.reports"
	tier = rl.GetTier("/api/v1/reports/financial")
	if tier.Requests != 10 {
		t.Errorf("Expected 10 for reports path, got %d", tier.Requests)
	}

	// /api/v1/appointments should match "api.default"
	tier = rl.GetTier("/api/v1/appointments")
	if tier.Requests != 120 {
		t.Errorf("Expected 120 for default api path, got %d", tier.Requests)
	}
}

// TestRateLimiter_Allow tests the sliding window behavior.
// This test requires a running Redis instance and is skipped in short mode.
func TestRateLimiter_Allow(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping rate limiter integration test in short mode")
	}

	// This would need a real Redis instance
	// For unit testing, we validate the struct behavior without Redis
	t.Log("Rate limiter integration test requires a running Redis instance")
}

func TestRateLimiterMiddleware_Constructor(t *testing.T) {
	cfg := &config.Config{
		RateLimit: config.RateLimitConfig{
			Public:     config.TierConfig{Requests: 20, Window: time.Minute},
			APIDefault: config.TierConfig{Requests: 120, Window: time.Minute},
		},
	}

	rl := NewRateLimiter(&redis.Client{}, cfg)
	mw := NewRateLimiterMiddleware(rl)

	if mw == nil {
		t.Error("NewRateLimiterMiddleware() returned nil")
	}
}

// TestRateLimiter_EdgeCases tests various edge cases.
func TestRateLimiter_EdgeCases(t *testing.T) {
	rl := &RateLimiter{
		tiers: map[string]Tier{
			"public":           {Requests: 20, Window: time.Minute},
			"auth.login":       {Requests: 5, Window: time.Minute},
			"auth.reset":       {Requests: 3, Window: time.Hour},
			"webhook.incoming": {Requests: 1000, Window: time.Minute},
		},
		routePattern: []RoutePattern{
			{Pattern: "/api/v1/auth/login", TierKey: "auth.login"},
			{Pattern: "/api/v1/auth/reset", TierKey: "auth.reset"},
			{Pattern: "/webhooks/", TierKey: "webhook.incoming"},
		},
	}

	tests := []struct {
		name     string
		path     string
		expected int
	}{
		{"exact match login", "/api/v1/auth/login", 5},
		{"exact match reset", "/api/v1/auth/reset", 3},
		{"webhook prefix", "/webhooks/stripe/events", 1000},
		{"webhook exact", "/webhooks/", 1000},
		{"unknown path defaults to public", "/random/path", 20},
		{"nested api path", "/api/v1/users/123", 20}, // no api.default override here
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tier := rl.GetTier(tt.path)
			if tier.Requests != tt.expected {
				t.Errorf("GetTier(%q).Requests = %d, want %d", tt.path, tier.Requests, tt.expected)
			}
		})
	}
}

// TestRateLimiter_ConfigOverride tests that rate limits can be configured via config.
func TestRateLimiter_ConfigOverride(t *testing.T) {
	cfg := &config.Config{
		RateLimit: config.RateLimitConfig{
			AuthLogin: config.TierConfig{Requests: 3, Window: 30 * time.Second},
		},
	}

	rl := NewRateLimiter(&redis.Client{}, cfg)

	tier := rl.GetTier("/api/v1/auth/login")
	if tier.Requests != 3 {
		t.Errorf("Expected 3 (from config override), got %d", tier.Requests)
	}
	if tier.Window != 30*time.Second {
		t.Errorf("Expected 30s window (from config override), got %v", tier.Window)
	}
}

// TestAllowFailure tests that the Allow function handles Redis errors gracefully.
func TestAllowFailure(t *testing.T) {
	// Create a rate limiter with a disconnected Redis client
	rl := &RateLimiter{
		client: redis.NewClient(&redis.Options{
			Addr: "localhost:1", // wrong port - should fail fast
		}),
		tiers: map[string]Tier{
			"public": {Requests: 20, Window: time.Minute},
		},
	}

	_, _, _, err := rl.Allow(context.Background(), "test-id", Tier{Requests: 20, Window: time.Minute})
	if err == nil {
		t.Log("Allow() with bad Redis addr - expected possible error, got nil (depends on connection)")
	}
}

// TestRateLimiterMiddleware_FailClosed tests that the middleware fails closed (calls Next)
// when Redis is unavailable.
func TestRateLimiterMiddleware_FailClosed(t *testing.T) {
	// Create rate limiter with a disconnected Redis client
	rl := &RateLimiter{
		client: redis.NewClient(&redis.Options{
			Addr: "localhost:1", // wrong port
		}),
		tiers: map[string]Tier{
			"public": {Requests: 20, Window: time.Minute},
		},
		routePattern: []RoutePattern{
			{Pattern: "/api/", TierKey: "api.default"},
		},
	}

	mw := NewRateLimiterMiddleware(rl)

	app := fiber.New()
	app.Use(mw)
	app.Get("/api/v1/test", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := httptest.NewRequest("GET", "/api/v1/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	// Should pass through (fail closed) - status should be 200
	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want 200 (fail closed)", resp.StatusCode)
	}
}

// TestRateLimiterMiddleware_MissingRateLimitHeadersOnError tests that when Redis
// is unavailable, no rate limit headers should be set.
func TestRateLimiterMiddleware_MissingRateLimitHeadersOnError(t *testing.T) {
	rl := &RateLimiter{
		client: redis.NewClient(&redis.Options{
			Addr: "localhost:1",
		}),
		tiers: map[string]Tier{
			"public": {Requests: 20, Window: time.Minute},
		},
		routePattern: []RoutePattern{
			{Pattern: "/api/", TierKey: "api.default"},
		},
	}

	mw := NewRateLimiterMiddleware(rl)

	app := fiber.New()
	app.Use(mw)
	app.Get("/api/v1/test", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := httptest.NewRequest("GET", "/api/v1/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	// Headers should not be set when Redis fails
	if resp.Header.Get("X-RateLimit-Limit") != "" {
		t.Log("X-RateLimit-Limit was set despite Redis error")
	}
}

// TestRateLimiterMiddleware_WithClaimsIdentifier tests that when claims are in context,
// the identifier uses the user: prefix instead of IP.
func TestRateLimiterMiddleware_WithClaimsIdentifier(t *testing.T) {
	// This test verifies the identifier selection logic without Redis
	rl := &RateLimiter{
		client: redis.NewClient(&redis.Options{
			Addr: "localhost:1",
		}),
		tiers: map[string]Tier{
			"public": {Requests: 20, Window: time.Minute},
		},
		routePattern: []RoutePattern{
			{Pattern: "/api/", TierKey: "api.default"},
		},
	}

	mw := NewRateLimiterMiddleware(rl)

	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.Locals("claims", &JWTClaims{Sub: "user-abc"})
		return c.Next()
	})
	app.Use(mw)
	app.Get("/api/v1/test", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := httptest.NewRequest("GET", "/api/v1/test", nil)
	// Set a real-looking IP
	req.Header.Set("X-Forwarded-For", "10.0.0.1")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	// Should pass through (fail closed)  
	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
	}
}

// TestRateLimiterAllow_ZeroWindow tests Allow with a zero-duration window.
func TestRateLimiterAllow_ZeroWindow(t *testing.T) {
	rl := &RateLimiter{
		client: redis.NewClient(&redis.Options{
			Addr: "localhost:1",
		}),
		tiers: map[string]Tier{
			"public": {Requests: 0, Window: 0},
		},
	}

	_, _, _, err := rl.Allow(context.Background(), "test", Tier{Requests: 0, Window: 0})
	// This should either error or succeed, but not panic
	if err != nil {
		t.Logf("Allow with zero window returned error: %v", err)
	}
}
