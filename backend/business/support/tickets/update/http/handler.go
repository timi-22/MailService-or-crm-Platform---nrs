// Package http is the update-ticket use-case's HTTP transport. The body fields
// are pointers so only keys actually sent are forwarded to the use-case (absent
// key == leave unchanged); identity is resolved from the JWT.
package http

import (
	"errors"

	"email-service-app/business/support/_shared/contracts"
	"email-service-app/business/support/tickets/update"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// reqBody is the JSON contract for PUT /api/v1/support/tickets/:id. Every field
// is optional; a nil pointer means the caller did not send that key.
type reqBody struct {
	Status          *string `json:"status"`
	Priority        *string `json:"priority"`
	Category        *string `json:"category"`
	AssignedTo      *string `json:"assigned_to"`
	AssignedToName  *string `json:"assigned_to_name"`
	ResolutionNotes *string `json:"resolution_notes"`
	Rating          *int    `json:"rating"`
}

// Handler adapts PUT /api/v1/support/tickets/:id onto the use-case.
func Handler(uc update.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var b reqBody
		if err := c.BodyParser(&b); err != nil {
			return utils.SendError(c, fiber.StatusBadRequest, "invalid request body")
		}

		actorID := utils.GetUserIRNo(c)
		if actorID == "" {
			actorID = utils.GetUserID(c)
		}

		out, err := uc.Execute(c.UserContext(), update.Input{
			ID:              c.Params("id"),
			Status:          b.Status,
			Priority:        b.Priority,
			Category:        b.Category,
			AssignedTo:      b.AssignedTo,
			AssignedToName:  b.AssignedToName,
			ResolutionNotes: b.ResolutionNotes,
			Rating:          b.Rating,
			ActorID:         actorID,
			ActorName:       utils.GetUserName(c),
		})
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
