// Package http is the dashboard event-logs use-case's HTTP transport.
package http

import (
	"email-service-app/business/dashboard/eventlogs"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/dashboard/event-logs?limit= onto the use-case. The
// limit is clamped to [1, 200], falling back to 20 — matching the legacy
// controller.
func Handler(uc eventlogs.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		limit := c.QueryInt("limit", 20)
		if limit < 1 || limit > 200 {
			limit = 20
		}
		out, err := uc.Execute(c.UserContext(), eventlogs.Input{
			UserID: utils.GetUserID(c),
			Limit:  limit,
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return utils.SendSuccess(c, out.Events)
	}
}
