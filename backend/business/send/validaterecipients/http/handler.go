package http

import (
	"email-service-app/business/send/validaterecipients"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts POST /api/v1/send-email/validate-recipients onto the use-case.
// A missing/empty emails array is a 400 with the legacy message; otherwise the
// response is the legacy {success, valid, invalid, valid_count, invalid_count}
// shape (always HTTP 200 — validation outcomes live in the body, not the status).
func Handler(uc validaterecipients.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var body struct {
			Emails []string `json:"emails"`
		}
		if err := c.BodyParser(&body); err != nil || len(body.Emails) == 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"message": "emails array is required",
			})
		}

		out := uc.Execute(c.UserContext(), validaterecipients.Input{Emails: body.Emails})

		return c.JSON(fiber.Map{
			"success":       true,
			"valid":         out.Valid,
			"invalid":       out.Invalid,
			"valid_count":   len(out.Valid),
			"invalid_count": len(out.Invalid),
		})
	}
}
