// Package http is the get-ticket use-case's HTTP transport.
package http

import (
	"errors"

	"email-service-app/business/support/_shared/contracts"
	"email-service-app/business/support/tickets/get"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/support/tickets/:id onto the use-case.
func Handler(uc get.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext(), get.Input{ID: c.Params("id")})
		switch {
		case err == nil:
		case errors.Is(err, contracts.ErrTicketNotFound):
			return utils.SendError(c, fiber.StatusNotFound, "ticket not found")
		default:
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return utils.SendSuccess(c, out.Ticket)
	}
}
