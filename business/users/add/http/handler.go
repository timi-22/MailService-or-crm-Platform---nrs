// Package http is the add-user use-case's HTTP transport behind POST
// /api/v1/users. Superadmin-only (gated at the router). 201 on success, 409 on a
// duplicate email, 422 on validation. The wire keys mirror the User model's JSON
// (ir_no, unit, …) so the FE binds one shape across the roster screens.
package http

import (
	"errors"

	"email-service-app/business/users/_shared/contracts"
	"email-service-app/business/users/add"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

type req struct {
	Name         string `json:"name"`
	Email        string `json:"email"`
	IRNumber     string `json:"ir_no"`
	Unit         string `json:"unit"`
	IsSuperAdmin bool   `json:"is_superadmin"`
}

// Handler adapts POST /api/v1/users onto the use-case.
func Handler(uc add.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var b req
		if err := c.BodyParser(&b); err != nil {
			return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
		}
		out, err := uc.Execute(c.UserContext(), add.Input{
			ActorID:      utils.GetUserID(c),
			Name:         b.Name,
			Email:        b.Email,
			IRNumber:     b.IRNumber,
			Unit:         b.Unit,
			IsSuperAdmin: b.IsSuperAdmin,
		})
		if err != nil {
			if errors.Is(err, contracts.ErrDuplicateUser) {
				return utils.SendError(c, fiber.StatusConflict, err.Error())
			}
			return utils.SendError(c, fiber.StatusUnprocessableEntity, err.Error())
		}
		return utils.SendCreated(c, out.User)
	}
}
