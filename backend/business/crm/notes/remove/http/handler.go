package http

import (
	"email-service-app/business/crm/notes/remove"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler serves DELETE /api/v1/crm/notes/:id.
func Handler(uc remove.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Params("id")
		if err := uc.Execute(c.UserContext(), remove.Input{ID: id}); err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return utils.SendSuccess(c, fiber.Map{"id": id})
	}
}
