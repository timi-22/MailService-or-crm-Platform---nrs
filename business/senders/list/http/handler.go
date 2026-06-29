// Package http is the senders-directory list use-case's HTTP transport — the
// thin Fiber adapter that reads the channel/provider filters and shapes the
// {success, senders} envelope (matching the legacy send-email/senders shape). The
// use-case it calls stays free of fiber.
package http

import (
	"email-service-app/business/senders/list"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/senders?channel=&provider= onto the use-case. The
// list is filtered by the optional channel/provider that selects the smtp /
// mailgun / sms / rcs picker.
func Handler(uc list.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext(), list.Input{
			Channel:  c.Query("channel"),
			Provider: c.Query("provider"),
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return c.JSON(fiber.Map{"success": true, "senders": out.Senders})
	}
}
