// Package http is the create-ticket use-case's HTTP transport. It parses the
// raise-ticket body, resolves the raiser's identity from the JWT, and returns
// the standard created envelope.
package http

import (
	"errors"

	"email-service-app/business/support/tickets/create"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// reqBody is the JSON contract for POST /api/v1/support/tickets.
type reqBody struct {
	ContactID    string `json:"contact_id"`
	ContactName  string `json:"contact_name"`
	ContactEmail string `json:"contact_email"`
	ContactPhone string `json:"contact_phone"`
	TIN          string `json:"tin"`
	TaxOffice    string `json:"tax_office"`
	Subject      string `json:"subject"`
	Description  string `json:"description"`
	Category     string `json:"category"`
	Priority     string `json:"priority"`
	Channel      string `json:"channel"`
}

// Handler adapts POST /api/v1/support/tickets onto the use-case.
func Handler(uc create.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var b reqBody
		if err := c.BodyParser(&b); err != nil {
			return utils.SendError(c, fiber.StatusBadRequest, "invalid request body")
		}

		createdBy := utils.GetUserIRNo(c)
		if createdBy == "" {
			createdBy = utils.GetUserID(c)
		}

		out, err := uc.Execute(c.UserContext(), create.Input{
			ContactID:     b.ContactID,
			ContactName:   b.ContactName,
			ContactEmail:  b.ContactEmail,
			ContactPhone:  b.ContactPhone,
			TIN:           b.TIN,
			TaxOffice:     b.TaxOffice,
			Subject:       b.Subject,
			Description:   b.Description,
			Category:      b.Category,
			Priority:      b.Priority,
			Channel:       b.Channel,
			CreatedBy:     createdBy,
			CreatedByName: utils.GetUserName(c),
		})
		switch {
		case err == nil:
		case errors.Is(err, create.ErrMissingSubject):
			return utils.SendError(c, fiber.StatusBadRequest, "subject is required")
		default:
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return utils.SendCreated(c, out.Ticket)
	}
}
