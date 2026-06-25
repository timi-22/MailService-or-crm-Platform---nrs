package http

import (
	"strings"

	"email-service-app/business/identity/logout"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts POST /api/v1/auth/logout onto the use-case. It always returns
// 200 — logout is best-effort — with the original success message.
func Handler(uc logout.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		_ = uc.Execute(c.UserContext(), logout.Input{
			UserID:      utils.GetUserID(c),
			AccessToken: bearer(c),
		})
		return c.JSON(fiber.Map{
			"success": true,
			"message": "Logged out successfully.",
		})
	}
}

// bearer extracts the token from an "Authorization: Bearer <token>" header.
func bearer(c *fiber.Ctx) string {
	h := c.Get("Authorization")
	if h == "" {
		return ""
	}
	parts := strings.SplitN(h, " ", 2)
	if len(parts) == 2 && strings.EqualFold(parts[0], "bearer") {
		return strings.TrimSpace(parts[1])
	}
	return ""
}
