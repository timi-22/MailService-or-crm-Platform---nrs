package http

import (
	"email-service-app/business/crm/tags/list"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler serves GET /api/v1/crm/tags — the org-wide tag catalogue.
func Handler(uc list.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext(), list.Input{
			OwnerID: "", // org-wide: the whole team shares tags
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return utils.SendSuccess(c, out.Tags)
	}
}
