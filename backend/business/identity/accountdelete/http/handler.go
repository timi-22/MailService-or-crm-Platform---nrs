package http

import (
	"errors"
	"strings"

	"email-service-app/business/identity/accountdelete"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

type req struct {
	Confirmation string `json:"confirmation"`
}

// Handler adapts DELETE /api/v1/profile/delete onto the use-case.
func Handler(uc accountdelete.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var b req
		if err := c.BodyParser(&b); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "Invalid request body"})
		}
		if b.Confirmation == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "Confirmation statement is required"})
		}

		err := uc.Execute(c.UserContext(), accountdelete.Input{
			UserID:       utils.GetUserID(c),
			AccessToken:  strings.TrimPrefix(c.Get("Authorization"), "Bearer "),
			Confirmation: b.Confirmation,
		})
		switch {
		case err == nil:
		case errors.Is(err, accountdelete.ErrBadConfirmation):
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"message": `Statement must begin with "YES, DELETE MY ACCOUNT. IR NO. IS " followed by your IR number.`,
			})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": "Failed to delete account"})
		}

		return c.JSON(fiber.Map{
			"success": true,
			"message": "Account deletion recorded. You will be logged out.",
			"logged":  true,
		})
	}
}
