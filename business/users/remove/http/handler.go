// Package http is the remove-user use-case's HTTP transport behind DELETE
// /api/v1/users/:id. Superadmin-only (gated at the router). 404 on a miss, 400 on
// self-removal. The optional body {message} carries the reason stored on the row.
package http

import (
	"errors"

	"email-service-app/business/users/_shared/contracts"
	"email-service-app/business/users/remove"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

type req struct {
	Message string `json:"message"`
}

// Handler adapts DELETE /api/v1/users/:id onto the use-case.
func Handler(uc remove.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var b req
		_ = c.BodyParser(&b) // body optional (reason only)

		err := uc.Execute(c.UserContext(), remove.Input{
			ActorID: utils.GetUserID(c),
			UserID:  c.Params("id"),
			Message: b.Message,
		})
		if err != nil {
			switch {
			case errors.Is(err, contracts.ErrUserNotFound):
				return utils.SendError(c, fiber.StatusNotFound, err.Error())
			case errors.Is(err, remove.ErrCannotRemoveSelf):
				return utils.SendError(c, fiber.StatusBadRequest, err.Error())
			default:
				return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
			}
		}
		return utils.SendSuccess(c, fiber.Map{"message": "User removed."})
	}
}
