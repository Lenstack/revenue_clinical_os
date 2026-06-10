package middleware

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"

	"github.com/Lenstack/revenue_clinical_os/internal/platform/config"
)

// NewCORS returns a CORS middleware configured from the app config.
// Dev: allows all origins (but not with AllowCredentials since wildcard and credentials conflict).
// Staging/Prod: uses whitelist from config.
func NewCORS(cfg *config.Config) fiber.Handler {
	if cfg.App.Env == "dev" || cfg.App.Env == "development" {
		return cors.New(cors.Config{
			AllowOrigins:   []string{"*"},
			AllowMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowHeaders:   []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Request-ID"},
			ExposeHeaders:  []string{"X-Request-ID", "X-RateLimit-Limit", "X-RateLimit-Remaining", "X-RateLimit-Reset"},
			MaxAge:         86400,
		})
	}

	// Production: limited origins with credentials
	return cors.New(cors.Config{
		AllowOrigins:     []string{"https://app.dentalos.app"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Request-ID"},
		AllowCredentials: true,
		ExposeHeaders:    []string{"X-Request-ID", "X-RateLimit-Limit", "X-RateLimit-Remaining", "X-RateLimit-Reset"},
		MaxAge:           86400,
	})
}
