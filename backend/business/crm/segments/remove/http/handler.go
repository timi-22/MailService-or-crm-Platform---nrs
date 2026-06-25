package http

import (
	"errors"

	"email-service-app/business/crm/_shared/contracts"
	"email-service-app/business/crm/segments/remove"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler serves DELETE /api/v1/crm/segments/:id — delete a saved audience.
func Handler(uc remove.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Params("id")

		out, err := uc.Execute(c.UserContext(), remove.Input{ID: id})
		if err != nil {
			if errors.Is(err, contracts.ErrSegmentNotFound) {
				return utils.SendError(c, fiber.StatusNotFound, err.Error())
			}
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}

		return utils.SendSuccess(c, fiber.Map{"id": out.ID})
	}
}
