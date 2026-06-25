package http

import (
	"strings"
	"time"

	"email-service-app/business/identity/refresh"

	"github.com/gofiber/fiber/v2"
)

type req struct {
	RefreshToken string `json:"refresh_token"`
}

// Handler adapts POST /api/v1/auth/token/refresh onto the use-case. A missing
// token is 400; any verification/lookup failure is 401 with the use-case's
// message; success returns the rotated pair.
func Handler(uc refresh.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var r req
		if err := c.BodyParser(&r); err != nil || strings.TrimSpace(r.RefreshToken) == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"message": "refresh_token is required",
			})
		}

		out, err := uc.Execute(c.UserContext(), refresh.Input{RefreshToken: r.RefreshToken})
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"message": err.Error(),
			})
		}

		return c.JSON(fiber.Map{
			"success":       true,
			"access_token":  out.Access,
			"refresh_token": out.Refresh,
			"expires_at":    out.ExpiresAt.Format(time.RFC3339),
			"token_type":    "Bearer",
		})
	}
}
