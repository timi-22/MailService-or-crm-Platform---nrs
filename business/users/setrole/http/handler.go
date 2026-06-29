// Package http is the promote/demote use-case's HTTP transport behind PUT
// /api/v1/users/:id/role. Superadmin-only (gated at the router). Body:
// {is_superadmin}. 404 on a miss, 400 on self-demotion.
package http

import (
	"errors"

	"email-service-app/business/users/_shared/contracts"
	"email-service-app/business/users/setrole"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

type req struct {
	IsSuperAdmin bool `json:"is_superadmin"`
}

// Handler adapts PUT /api/v1/users/:id/role onto the use-case.
func Handler(uc setrole.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var b req
		if err := c.BodyParser(&b); err != nil {
			return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
		}
		out, err := uc.Execute(c.UserContext(), setrole.Input{
			ActorID:      utils.GetUserID(c),
			UserID:       c.Params("id"),
			IsSuperAdmin: b.IsSuperAdmin,
		})
		if err != nil {
			switch {
			case errors.Is(err, contracts.ErrUserNotFound):
				return utils.SendError(c, fiber.StatusNotFound, err.Error())
			case errors.Is(err, setrole.ErrCannotDemoteSelf):
				return utils.SendError(c, fiber.StatusBadRequest, err.Error())
			default:
				return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
			}
		}
		return utils.SendSuccess(c, out.User)
	}
}
