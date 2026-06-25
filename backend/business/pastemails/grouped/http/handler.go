// Package http is the past-emails grouped use-case's HTTP transport. It returns
// the plain { success, groups, total } shape (total is the group count) — byte-
// identical to the legacy controller.
package http

import (
	domain "email-service-app/business/_cores/models"
	"email-service-app/business/pastemails/grouped"
	utils "email-service-app/infrastructure/helpers"
	"email-service-app/infrastructure/claims/useclaims"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/past-emails/grouped onto the use-case.
func Handler(uc grouped.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext(), grouped.Input{Scope: domain.OfficeScope{National: useclaims.IsNational(c), OfficeIDs: useclaims.OfficeIDs(c)}})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return c.JSON(fiber.Map{"success": true, "groups": out.Groups, "total": len(out.Groups)})
	}
}
