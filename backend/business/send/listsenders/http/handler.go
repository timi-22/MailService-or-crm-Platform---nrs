package http

import (
	"email-service-app/business/send/listsenders"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/send-email/senders onto the use-case. The success
// envelope is the legacy {success, senders} shape (NOT the generic {success,data}).
func Handler(uc listsenders.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext(), listsenders.Input{
			UserID: utils.GetUserID(c),
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return c.JSON(fiber.Map{"success": true, "senders": out.Senders})
	}
}
