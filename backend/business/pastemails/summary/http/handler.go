// Package http is the past-emails summary use-case's HTTP transport. It returns
// the plain { success, summary } shape (not the standard envelope) — byte-
// identical to the legacy controller.
package http

import (
	domain "email-service-app/business/_cores/models"
	"email-service-app/business/pastemails/summary"
	"email-service-app/infrastructure/claims/useclaims"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/past-emails/summary onto the use-case.
func Handler(uc summary.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext(), summary.Input{Scope: domain.OfficeScope{National: useclaims.IsNational(c), OfficeIDs: useclaims.OfficeIDs(c)}})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return c.JSON(fiber.Map{"success": true, "summary": out.Summary})
	}
}
