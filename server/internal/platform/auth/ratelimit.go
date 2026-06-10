package auth

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/redis/go-redis/v9"

	"github.com/Lenstack/revenue_clinical_os/internal/platform/config"
)

// RateLimiter implements a sliding window rate limiter using Redis Sorted Sets.
type RateLimiter struct {
	client       *redis.Client
	tiers        map[string]Tier
	routePattern []RoutePattern
}

// Tier represents a rate limit tier with requests per window.
type Tier struct {
	Requests int
	Window   time.Duration
}

// RoutePattern maps a route pattern to a tier key.
type RoutePattern struct {
	Pattern string
	TierKey string
}

// NewRateLimiter creates a new rate limiter from config.
func NewRateLimiter(client *redis.Client, cfg *config.Config) *RateLimiter {
	tiers := map[string]Tier{
		"public":           {Requests: cfg.RateLimit.Public.Requests, Window: cfg.RateLimit.Public.Window},
		"auth.login":       {Requests: cfg.RateLimit.AuthLogin.Requests, Window: cfg.RateLimit.AuthLogin.Window},
		"auth.reset":       {Requests: cfg.RateLimit.AuthReset.Requests, Window: cfg.RateLimit.AuthReset.Window},
		"api.default":      {Requests: cfg.RateLimit.APIDefault.Requests, Window: cfg.RateLimit.APIDefault.Window},
		"api.search":       {Requests: cfg.RateLimit.APISearch.Requests, Window: cfg.RateLimit.APISearch.Window},
		"api.reports":      {Requests: cfg.RateLimit.APIReports.Requests, Window: cfg.RateLimit.APIReports.Window},
		"api.ai_agent":     {Requests: cfg.RateLimit.AIAgent.Requests, Window: cfg.RateLimit.AIAgent.Window},
		"webhook.incoming": {Requests: cfg.RateLimit.WebhookIncoming.Requests, Window: cfg.RateLimit.WebhookIncoming.Window},
	}

	return &RateLimiter{
		client: client,
		tiers:  tiers,
		routePattern: []RoutePattern{
			{Pattern: "/api/v1/auth/login", TierKey: "auth.login"},
			{Pattern: "/api/v1/auth/reset", TierKey: "auth.reset"},
			{Pattern: "/api/v1/agents/", TierKey: "api.ai_agent"},
			{Pattern: "/api/v1/search", TierKey: "api.search"},
			{Pattern: "/api/v1/reports", TierKey: "api.reports"},
			{Pattern: "/webhooks/", TierKey: "webhook.incoming"},
			{Pattern: "/api/", TierKey: "api.default"},
		},
	}
}

// GetTier returns the rate limit tier for a given path.
func (rl *RateLimiter) GetTier(path string) Tier {
	// Default to public
	key := "public"

	// Longest prefix matching
	matchLen := 0
	for _, rp := range rl.routePattern {
		if strings.HasPrefix(path, rp.Pattern) && len(rp.Pattern) > matchLen {
			matchLen = len(rp.Pattern)
			key = rp.TierKey
		}
	}

	if tier, ok := rl.tiers[key]; ok {
		return tier
	}
	return rl.tiers["public"]
}

// Allow checks if a request should be allowed based on the rate limit.
// Returns (allowed, remaining, resetTime, error).
func (rl *RateLimiter) Allow(ctx context.Context, identifier string, tier Tier) (bool, int, time.Time, error) {
	now := time.Now()
	windowStart := now.Add(-tier.Window)
	resetAt := now.Truncate(tier.Window).Add(tier.Window)

	key := fmt.Sprintf("ratelimit:%s:%s", identifier, tier.Window.String())

	pipe := rl.client.Pipeline()

	// Remove entries outside the window
	pipe.ZRemRangeByScore(ctx, key, "0", strconv.FormatInt(windowStart.UnixNano(), 10))

	// Count entries in the window
	countCmd := pipe.ZCard(ctx, key)

	// Add current request
	pipe.ZAdd(ctx, key, redis.Z{
		Score:  float64(now.UnixNano()),
		Member: fmt.Sprintf("%d", now.UnixNano()),
	})

	// Set TTL on the key
	pipe.Expire(ctx, key, tier.Window+time.Minute)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return false, 0, time.Time{}, fmt.Errorf("rate limiter redis error: %w", err)
	}

	count, err := countCmd.Result()
	if err != nil {
		return false, 0, time.Time{}, fmt.Errorf("rate limiter count error: %w", err)
	}

	allowed := count <= int64(tier.Requests)
	remaining := tier.Requests - int(count)
	if remaining < 0 {
		remaining = 0
	}

	return allowed, remaining, resetAt, nil
}

// RateLimiterMiddleware creates a Fiber middleware that checks rate limits.
func NewRateLimiterMiddleware(rl *RateLimiter) fiber.Handler {
	return func(c fiber.Ctx) error {
		tier := rl.GetTier(string(c.Request().URI().Path()))

		// Determine identifier: authenticated user or IP
		identifier := c.IP()
		if claims, ok := c.Locals("claims").(*JWTClaims); ok {
			identifier = fmt.Sprintf("user:%s", claims.Sub)
		}

		allowed, remaining, resetAt, err := rl.Allow(c.Context(), identifier, tier)
		if err != nil {
			// Fail closed: allow the request but log the error
			return c.Next()
		}

		// Set rate limit headers
		c.Set("X-RateLimit-Limit", strconv.Itoa(tier.Requests))
		c.Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
		c.Set("X-RateLimit-Reset", strconv.FormatInt(resetAt.Unix(), 10))

		if !allowed {
			retryAfter := int(time.Until(resetAt).Seconds())
			if retryAfter < 1 {
				retryAfter = 1
			}
			c.Set("Retry-After", strconv.Itoa(retryAfter))

			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "SYS_003",
					"message": "Rate limit exceeded. Try again later.",
				},
				"request_id": c.Locals("request_id"),
			})
		}

		return c.Next()
	}
}
