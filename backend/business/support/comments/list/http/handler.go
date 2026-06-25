// Package http is the list-comments use-case's HTTP transport.
package http

import (
	"email-service-app/business/support/comments/list"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/support/tickets/:id/comments onto the use-case.
// include_internal defaults to "true"; any value other than "true" hides the
// staff-only internal notes.
func Handler(uc list.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		includeInternal := c.Query("include_internal", "true") == "true"
		out, err := uc.Execute(c.UserContext(), list.Input{
			TicketID:        c.Params("id"),
			IncludeInternal: includeInternal,
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return utils.SendSuccess(c, out.Comments)
	}
}
