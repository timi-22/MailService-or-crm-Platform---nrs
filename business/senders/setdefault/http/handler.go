// Package http is the set-default use-case's HTTP transport — the thin Fiber
// adapter behind PUT /api/v1/senders/:id/default. Admin-only (gated at the
// router). :id is a SENDER directory id (distinct from the credential id the SMTP
// edit routes carry). A miss maps to 404, a non-active sender to 400.
package http

import (
	"errors"

	"email-service-app/business/senders/_shared/contracts"
	"email-service-app/business/senders/setdefault"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

type req struct {
	ReplyTo string `json:"reply_to"`
}

// Handler adapts PUT /api/v1/senders/:id/default onto the use-case.
func Handler(uc setdefault.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var b req
		// Body is optional (reply-to only); a parse failure just means no reply-to.
		_ = c.BodyParser(&b)

		out, err := uc.Execute(c.UserContext(), setdefault.Input{
			SenderID: c.Params("id"),
			ReplyTo:  b.ReplyTo,
		})
		if err != nil {
			switch {
			case errors.Is(err, contracts.ErrSenderNotFound):
				return utils.SendError(c, fiber.StatusNotFound, err.Error())
			case errors.Is(err, setdefault.ErrSenderNotActive):
				return utils.SendError(c, fiber.StatusBadRequest, err.Error())
			default:
				return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
			}
		}

		return c.JSON(fiber.Map{
			"success": true,
			"message": "Default sender updated.",
			"data":    out.Sender,
		})
	}
}
