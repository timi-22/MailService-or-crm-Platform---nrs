package http

import (
	"errors"
	"fmt"
	"strings"

	"email-service-app/business/identity/invite"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

type req struct {
	Name         string `json:"name"`
	Email        string `json:"email"`
	TaxOffice    string `json:"tax_office"`
	Rank         string `json:"rank"`
	Unit         string `json:"unit"`
	IsHead       string `json:"is_head"`
	IsSuperAdmin bool   `json:"is_superadmin"`
}

// Handler adapts POST /api/v1/profile/invite onto the use-case.
func Handler(uc invite.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var b req
		if err := c.BodyParser(&b); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "Invalid request body"})
		}
		if strings.TrimSpace(b.Name) == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "Name is required"})
		}
		if strings.TrimSpace(b.Email) == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "Email address is required"})
		}
		if strings.TrimSpace(b.TaxOffice) == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "Tax office is required"})
		}

		out, err := uc.Execute(c.UserContext(), invite.Input{
			Name:              b.Name,
			Email:             b.Email,
			TaxOffice:         b.TaxOffice,
			Rank:              b.Rank,
			Unit:              b.Unit,
			IsHead:            b.IsHead,
			IsSuperAdmin:      b.IsSuperAdmin,
			ActorID:           utils.GetUserID(c),
			ActorIsSuperAdmin: utils.GetIsSuperAdmin(c),
		})
		switch {
		case err == nil:
		case errors.Is(err, invite.ErrAlreadyExists):
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"success": false, "message": "A user with this email already exists"})
		case errors.Is(err, invite.ErrReactivateFailed):
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": "Failed to reactivate user"})
		default: // invite.ErrCreateFailed and any unexpected error
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": "Failed to create user"})
		}

		if out.Reactivated {
			return c.Status(fiber.StatusCreated).JSON(fiber.Map{
				"success": true,
				"message": fmt.Sprintf("Account for %s has been reactivated. They can sign in via SSO.", out.Email),
			})
		}
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"success": true,
			"message": fmt.Sprintf("Invitation sent to %s. They will receive SSO login instructions.", out.Email),
			"data":    out.User,
		})
	}
}
