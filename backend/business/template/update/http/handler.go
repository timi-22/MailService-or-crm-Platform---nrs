package http

import (
	"errors"

	"email-service-app/business/template/update"
	"email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

type req struct {
	Name    string   `json:"name"`
	Subject string   `json:"subject"`
	Body    string   `json:"body"`
	Scope   string   `json:"scope"`
	Tags    []string `json:"tags"`
}

// Handler adapts PUT /api/v1/templates/:id onto the use-case.
func Handler(uc update.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var r req
		if err := c.BodyParser(&r); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "Invalid request body"})
		}
		out, err := uc.Execute(c.UserContext(), update.Input{
			ID:           c.Params("id"),
			Name:         r.Name,
			Subject:      r.Subject,
			Body:         r.Body,
			Scope:        r.Scope,
			Tags:         r.Tags,
			IsSuperAdmin: utils.GetIsSuperAdmin(c),
		})
		switch {
		case err == nil:
		case errors.Is(err, update.ErrNotFound):
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"success": false, "message": "template not found"})
		case errors.Is(err, update.ErrForbiddenEdit):
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"success": false, "message": "only super admins can edit system templates"})
		case errors.Is(err, update.ErrForbiddenSystemScope):
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"success": false, "message": "only super admins can set system scope"})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		}
		return c.JSON(fiber.Map{"success": true, "message": "Updated", "template": out.Template})
	}
}
