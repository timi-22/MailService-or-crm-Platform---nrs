package http

import (
	"email-service-app/business/identity/profileupdate"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

type req struct {
	Rank      string `json:"rank"`
	Unit      string `json:"unit"`
	TaxOffice string `json:"tax_office"`
	IsHead    string `json:"is_head"`
}

// Handler adapts PUT /api/v1/profile/update onto the use-case. The response
// echoes the submitted values merged with the claims already on the request,
// exactly as the original inline handler did.
func Handler(uc profileupdate.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var b req
		if err := c.BodyParser(&b); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "Invalid request body"})
		}

		userID := utils.GetUserID(c)
		if err := uc.Execute(c.UserContext(), profileupdate.Input{
			UserID:    userID,
			Rank:      b.Rank,
			Unit:      b.Unit,
			TaxOffice: b.TaxOffice,
			IsHead:    b.IsHead,
		}); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": "Failed to update profile"})
		}

		return c.JSON(fiber.Map{
			"success": true,
			"message": "Profile updated successfully",
			"data": fiber.Map{
				"id":            userID,
				"name":          utils.GetUserName(c),
				"email":         utils.GetUserEmail(c),
				"rank":          b.Rank,
				"is_head":       b.IsHead,
				"unit":          b.Unit,
				"tax_office":    b.TaxOffice,
				"is_superadmin": utils.GetIsSuperAdmin(c),
				"ir_no":         utils.GetUserIRNo(c),
			},
		})
	}
}
