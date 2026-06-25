package http

import (
	"errors"

	"email-service-app/business/_cores/models"
	"email-service-app/business/template/create"
	"email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

type req struct {
	Name    string             `json:"name"`
	Subject string             `json:"subject"`
	Body    string             `json:"body"`
	Scope   string             `json:"scope"`
	Channel string             `json:"channel"`
	RCSBody *models.RCSMessage `json:"rcs_body"`
	Tags    []string           `json:"tags"`
}

// Handler adapts POST /api/v1/templates onto the use-case.
func Handler(uc create.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var r req
		if err := c.BodyParser(&r); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "Invalid request body"})
		}
		out, err := uc.Execute(c.UserContext(), create.Input{
			Name:         r.Name,
			Subject:      r.Subject,
			Body:         r.Body,
			Scope:        r.Scope,
			Channel:      r.Channel,
			RCSBody:      r.RCSBody,
			Tags:         r.Tags,
			UserID:       utils.GetUserID(c),
			UserName:     utils.GetUserName(c),
			IsSuperAdmin: utils.GetIsSuperAdmin(c),
		})
		switch {
		case err == nil:
		case errors.Is(err, create.ErrInvalidRCS):
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": err.Error()})
		case errors.Is(err, create.ErrMissingFields):
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "name, subject and body are required"})
		case errors.Is(err, create.ErrInvalidScope):
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "scope must be personal or system"})
		case errors.Is(err, create.ErrSystemForbidden):
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"success": false, "message": "Only super admins can create system templates"})
		case errors.Is(err, create.ErrLimitReached):
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"success": false, "message": "Template limit reached. Delete an existing template before creating a new one."})
		default:
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{"success": true, "message": "Template created", "template": out.Template})
	}
}
