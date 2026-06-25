package http

import (
	"email-service-app/business/template/get"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/templates/:id onto the use-case.
func Handler(uc get.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext(), get.Input{ID: c.Params("id")})
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"success": false, "message": "Not found"})
		}
		return c.JSON(fiber.Map{"success": true, "template": out.Template})
	}
}
