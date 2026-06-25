package http

import (
	"strings"

	"email-service-app/business/send/searchrecipients"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/send-email/search-recipients onto the use-case. The
// success envelope is the legacy {success, recipients, total} shape, and the
// query bounds (limit 1..200, default 20) are clamped here in transport.
func Handler(uc searchrecipients.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		limit := c.QueryInt("limit", 20)
		if limit < 1 || limit > 200 {
			limit = 20
		}
		out, err := uc.Execute(c.UserContext(), searchrecipients.Input{
			Query: strings.TrimSpace(c.Query("q", "")),
			Limit: limit,
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return c.JSON(fiber.Map{
			"success":    true,
			"recipients": out.Recipients,
			"total":      len(out.Recipients),
		})
	}
}
