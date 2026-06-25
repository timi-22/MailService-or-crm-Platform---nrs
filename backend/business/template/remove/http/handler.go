package http

import (
	"errors"

	"email-service-app/business/template/remove"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts DELETE /api/v1/templates/:id onto the use-case.
func Handler(uc remove.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := uc.Execute(c.UserContext(), remove.Input{
			ID: c.Params("id"),
		})
		switch {
		case err == nil:
		case errors.Is(err, remove.ErrNotFound):
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"success": false, "message": "template not found"})
		case errors.Is(err, remove.ErrForbidden):
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"success": false, "message": "system templates cannot be deleted"})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		}
		return c.JSON(fiber.Map{"success": true, "message": "Deleted"})
	}
}
