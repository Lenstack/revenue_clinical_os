package auth

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/Lenstack/revenue_clinical_os/internal/platform/config"
)

// PublicRoutes are routes that do not require authentication.
var PublicRoutes = map[string]bool{
	"/health":        true,
	"/livez":         true,
	"/readyz":        true,
	"/api/v1/auth/login":   true,
	"/api/v1/auth/register": true,
	"/api/v1/auth/refresh":  true,
}

// JWEMiddleware is a Fiber middleware that validates JWE tokens.
type JWEMiddleware struct {
	svc        *JWEService
	cfg        *config.Config
}

// NewJWEMiddleware creates a new JWE authentication middleware.
func NewJWEMiddleware(svc *JWEService, cfg *config.Config) fiber.Handler {
	mw := &JWEMiddleware{
		svc: svc,
		cfg: cfg,
	}
	return mw.Handle
}

// Handle processes the request and validates the JWE token.
func (m *JWEMiddleware) Handle(c fiber.Ctx) error {
	// Skip public routes
	if PublicRoutes[string(c.Request().URI().Path())] {
		return c.Next()
	}

	token := m.extractToken(c)
	if token == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    "AUTH_002",
				"message": "Authentication token is required",
			},
			"request_id": c.Locals("request_id"),
		})
	}

	claims, err := m.svc.ValidateToken(token)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    "AUTH_002",
				"message": err.Error(),
			},
			"request_id": c.Locals("request_id"),
		})
	}

	// Store claims in context
	c.Locals("claims", claims)

	// Set session ID if not present
	if c.Locals("session_id") == nil {
		c.Locals("session_id", uuid.New().String())
	}

	return c.Next()
}

// extractToken extracts the JWE token from the Authorization header or cookie.
func (m *JWEMiddleware) extractToken(c fiber.Ctx) string {
	// Try Authorization header first
	auth := c.Get("Authorization")
	if auth != "" {
		parts := strings.SplitN(auth, " ", 2)
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			return parts[1]
		}
	}

	// Try cookie
	cookieName := "dentalos-access"
	if m.cfg.App.Env == "dev" {
		cookieName = "dentalos-access"
	} else {
		cookieName = "__Secure-dentalos-access"
	}

	token := c.Cookies(cookieName)
	if token != "" {
		return token
	}

	return ""
}
