package http

import (
	"errors"

	"email-service-app/business/crm/_shared/contracts"
	"email-service-app/business/crm/contacts/get"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler serves GET /api/v1/crm/contacts/:id.
func Handler(uc get.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext(), get.Input{ID: c.Params("id")})

		switch {
		case err == nil:
			return utils.SendSuccess(c, out.Contact)
		case errors.Is(err, contracts.ErrContactNotFound):
			return utils.SendError(c, fiber.StatusNotFound, "contact not found")
		default:
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
	}
}
