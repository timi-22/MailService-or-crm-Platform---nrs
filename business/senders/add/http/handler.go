// Package http is the register-sender use-case's HTTP transport — the thin Fiber
// adapter behind POST /api/v1/senders. Admin-only (gated at the router). A
// successful save returns 201 with the inactive sender and the not-tested warning;
// a duplicate (channel, provider, address) identity maps to 409, validation to 422.
package http

import (
	"errors"

	"email-service-app/business/senders/_shared/contracts"
	"email-service-app/business/senders/add"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

type req struct {
	Channel     string `json:"channel"`
	Provider    string `json:"provider"`
	Address     string `json:"address"`
	DisplayName string `json:"display_name"`
	ReplyTo     string `json:"reply_to"`
}

// Handler adapts POST /api/v1/senders onto the use-case.
func Handler(uc add.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var b req
		if err := c.BodyParser(&b); err != nil {
			return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
		}

		out, err := uc.Execute(c.UserContext(), add.Input{
			UserID:      utils.GetUserID(c),
			Channel:     b.Channel,
			Provider:    b.Provider,
			Address:     b.Address,
			DisplayName: b.DisplayName,
			ReplyTo:     b.ReplyTo,
		})
		if err != nil {
			if errors.Is(err, contracts.ErrDuplicateSender) {
				return utils.SendError(c, fiber.StatusConflict, err.Error())
			}
			return utils.SendError(c, fiber.StatusUnprocessableEntity, err.Error())
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"success": true,
			"message": out.Warning,
			"data":    out.Sender,
		})
	}
}
