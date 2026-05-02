// pkg/middleware/cors/cors.go
package cors_middleware

import (
	"strings"

	"email-service-app/pkg/config"

	"github.com/gofiber/fiber/v2"
)

// New returns a CORS middleware configured from the application config.
// Handles preflight OPTIONS requests and sets the correct headers on all responses.
func New() fiber.Handler {
	cfg := config.GetConfig()
	allowedOrigins := cfg.CORS.AllowedOrigins
	allowedHeaders := strings.Join(cfg.CORS.AllowedHeaders, ", ")
	allowedMethods := strings.Join(cfg.CORS.AllowedMethods, ", ")

	return func(c *fiber.Ctx) error {
		origin := c.Get("Origin")

		if origin != "" && isAllowed(origin, allowedOrigins) {
			c.Set("Access-Control-Allow-Origin", origin)
			c.Set("Access-Control-Allow-Credentials", "true")
			c.Set("Access-Control-Allow-Headers", allowedHeaders)
			c.Set("Access-Control-Allow-Methods", allowedMethods)
			c.Set("Access-Control-Max-Age", "86400") // 24 h preflight cache
		}

		// Handle preflight — return immediately, no further middleware
		if c.Method() == fiber.MethodOptions {
			return c.SendStatus(fiber.StatusNoContent)
		}

		return c.Next()
	}
}

func isAllowed(origin string, allowed []string) bool {
	if len(allowed) == 0 {
		return true
	}
	for _, a := range allowed {
		if a == "*" || strings.EqualFold(a, origin) {
			return true
		}
	}
	return false
}
