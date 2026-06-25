package http

import (
	"errors"

	"email-service-app/business/crm/tags/create"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

type createRequest struct {
	Name        string `json:"name"`
	Color       string `json:"color"`
	Description string `json:"description"`
}

// Handler serves POST /api/v1/crm/tags — create a tag.
func Handler(uc create.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req createRequest
		if err := c.BodyParser(&req); err != nil {
			return utils.SendError(c, fiber.StatusBadRequest, "invalid request body")
		}

		out, err := uc.Execute(c.UserContext(), create.Input{
			OwnerID:     "", // org-wide: the whole team shares tags
			Name:        req.Name,
			Color:       req.Color,
			Description: req.Description,
		})
		if err != nil {
			if errors.Is(err, create.ErrMissingName) {
				return utils.SendError(c, fiber.StatusBadRequest, err.Error())
			}
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}

		return utils.SendCreated(c, out.Tag)
	}
}
