// Package http is the dashboard summary use-case's HTTP transport — the thin
// Fiber adapter that reads the authenticated identity, delegates to the pure
// use-case, and wraps the result in the standard success envelope. The summary
// is all-time, so there is no query window to parse.
package http

import (
	"email-service-app/business/dashboard/metrics"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/dashboard/metrics onto the use-case.
func Handler(uc metrics.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext(), metrics.Input{
			UserID: utils.GetUserID(c),
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return utils.SendSuccess(c, out)
	}
}
