// Package http is the ticket-stats use-case's HTTP transport. It returns the
// standard success envelope wrapping the queue-board counts.
//
// NOTE FOR WIRING: register this route BEFORE GET /api/v1/support/tickets/:id,
// otherwise "stats" is captured as an :id path param.
package http

import (
	"email-service-app/business/support/tickets/stats"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/support/tickets/stats onto the use-case.
func Handler(uc stats.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext(), stats.Input{})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return utils.SendSuccess(c, out.Stats)
	}
}
