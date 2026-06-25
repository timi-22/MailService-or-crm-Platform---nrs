package http

import (
	"errors"

	"email-service-app/business/crm/_shared/contracts"
	"email-service-app/business/crm/contacts/remove"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler serves DELETE /api/v1/crm/contacts/:id.
func Handler(uc remove.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Params("id")
		err := uc.Execute(c.UserContext(), remove.Input{ID: id})

		switch {
		case err == nil:
			return utils.SendSuccess(c, fiber.Map{"id": id})
		case errors.Is(err, contracts.ErrContactNotFound):
			return utils.SendError(c, fiber.StatusNotFound, "contact not found")
		default:
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
	}
}
