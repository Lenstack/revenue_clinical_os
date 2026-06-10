package middleware

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

// NewRequestID returns a middleware that assigns a unique X-Request-ID header
// to each request. If the client sends one, it is preserved.
func NewRequestID() fiber.Handler {
	return func(c fiber.Ctx) error {
		requestID := c.Get("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}

		c.Locals("request_id", requestID)
		c.Set("X-Request-ID", requestID)

		return c.Next()
	}
}
