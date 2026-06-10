package middleware

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

// NewRecover returns a middleware that recovers from panics, logs the stack trace,
// and returns a 500 JSON error response.
func NewRecover(logger *zap.Logger) fiber.Handler {
	return func(c fiber.Ctx) error {
		defer func() {
			if r := recover(); r != nil {
				var err error
				switch x := r.(type) {
				case string:
					err = errors.New(x)
				case error:
					err = x
				default:
					err = errors.New("internal server error")
				}

				logger.Error("Panic recovered",
					zap.Error(err),
					zap.String("method", string(c.Method())),
					zap.String("path", c.Path()),
					zap.String("request_id", getRequestID(c)),
					zap.Stack("stack"),
				)

				requestID := getRequestID(c)
				_ = c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"success": false,
					"error": fiber.Map{
						"code":    "SYS_001",
						"message": "An unexpected error occurred",
					},
					"request_id": requestID,
					"timestamp":  time.Now().UTC(),
				})
			}
		}()
		return c.Next()
	}
}

func getRequestID(c fiber.Ctx) string {
	if rid, ok := c.Locals("request_id").(string); ok {
		return rid
	}
	return ""
}
