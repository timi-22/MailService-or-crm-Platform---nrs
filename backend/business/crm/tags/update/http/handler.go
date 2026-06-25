package http

import (
	"errors"

	"email-service-app/business/crm/_shared/contracts"
	"email-service-app/business/crm/tags/update"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

type updateRequest struct {
	Name        string `json:"name"`
	Color       string `json:"color"`
	Description string `json:"description"`
}

// Handler serves PUT /api/v1/crm/tags/:id — update a tag.
func Handler(uc update.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req updateRequest
		if err := c.BodyParser(&req); err != nil {
			return utils.SendError(c, fiber.StatusBadRequest, "invalid request body")
		}

		out, err := uc.Execute(c.UserContext(), update.Input{
			ID:          c.Params("id"),
			Name:        req.Name,
			Color:       req.Color,
			Description: req.Description,
		})
		if err != nil {
			if errors.Is(err, contracts.ErrTagNotFound) {
				return utils.SendError(c, fiber.StatusNotFound, err.Error())
			}
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}

		return utils.SendSuccess(c, out.Tag)
	}
}
