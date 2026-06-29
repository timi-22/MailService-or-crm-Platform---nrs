// Package http is the delete-sender use-case's HTTP transport — the thin Fiber
// adapter behind DELETE /api/v1/senders/:id. Admin-only (gated at the router). A
// miss maps to 404; success returns a plain confirmation. :id is a SENDER
// directory id (distinct from the credential id the SMTP edit routes carry).
package http

import (
	"errors"

	"email-service-app/business/senders/_shared/contracts"
	sendersdelete "email-service-app/business/senders/delete"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts DELETE /api/v1/senders/:id onto the use-case.
func Handler(uc sendersdelete.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := uc.Execute(c.UserContext(), sendersdelete.Input{SenderID: c.Params("id")})
		if err != nil {
			if errors.Is(err, contracts.ErrSenderNotFound) {
				return utils.SendError(c, fiber.StatusNotFound, err.Error())
			}
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return c.JSON(fiber.Map{"success": true, "message": "Sender deleted."})
	}
}
