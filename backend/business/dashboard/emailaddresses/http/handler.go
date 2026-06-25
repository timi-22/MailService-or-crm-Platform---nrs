// Package http is the dashboard top-senders use-case's HTTP transport.
package http

import (
	"email-service-app/business/dashboard/emailaddresses"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/dashboard/email-addresses?limit= onto the use-case.
// The limit is clamped to [1, 50], falling back to 5 — matching the legacy
// controller. The superadmin flag (read from the JWT claims) selects the global
// vs per-user ranking inside the use-case.
func Handler(uc emailaddresses.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		limit := c.QueryInt("limit", 5)
		if limit < 1 || limit > 50 {
			limit = 5
		}
		out, err := uc.Execute(c.UserContext(), emailaddresses.Input{
			UserID:       utils.GetUserID(c),
			IsSuperAdmin: utils.GetIsSuperAdmin(c),
			Limit:        limit,
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return utils.SendSuccess(c, out.Addresses)
	}
}
