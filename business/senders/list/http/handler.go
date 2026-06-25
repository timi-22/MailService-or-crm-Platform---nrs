// Package http is the senders-directory list use-case's HTTP transport — the
// thin Fiber adapter that builds the office scope from the auth claims, reads the
// channel/provider filters and shapes the {success, senders} envelope (matching
// the legacy send-email/senders shape). The use-case it calls stays free of fiber.
package http

import (
	domain "email-service-app/business/_cores/models"
	"email-service-app/business/senders/list"
	"email-service-app/infrastructure/claims/useclaims"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/senders?channel=&provider= onto the use-case. The
// list is scoped to the caller's reachable offices (coverage) and filtered by the
// optional channel/provider that selects the smtp / mailgun / sms / rcs picker.
func Handler(uc list.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext(), list.Input{
			Scope:    domain.OfficeScope{National: useclaims.IsNational(c), OfficeIDs: useclaims.OfficeIDs(c)},
			Channel:  c.Query("channel"),
			Provider: c.Query("provider"),
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return c.JSON(fiber.Map{"success": true, "senders": out.Senders})
	}
}
