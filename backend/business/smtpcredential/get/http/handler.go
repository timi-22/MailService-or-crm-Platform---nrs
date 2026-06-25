package http

import (
	"errors"

	"email-service-app/business/smtpcredential/get"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/dashboard/email-addresses/:id onto the use-case.
// Errors use the standard SendError envelope (404 not found, 403 not authorised)
// to match the legacy controller; success returns the bare {success,data} shape.
func Handler(uc get.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext(), get.Input{
			ID:     c.Params("id"),
			UserID: utils.GetUserID(c),
		})
		switch {
		case err == nil:
		case errors.Is(err, get.ErrNotAuthorised):
			return utils.SendError(c, fiber.StatusForbidden, err.Error())
		default:
			return utils.SendError(c, fiber.StatusNotFound, err.Error())
		}
		return c.JSON(fiber.Map{"success": true, "data": out.Credential})
	}
}
