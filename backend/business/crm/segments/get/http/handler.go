package http

import (
	"errors"

	"email-service-app/business/crm/_shared/contracts"
	"email-service-app/business/crm/segments/get"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler serves GET /api/v1/crm/segments/:id — load a single segment.
func Handler(uc get.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext(), get.Input{ID: c.Params("id")})
		if err != nil {
			if errors.Is(err, contracts.ErrSegmentNotFound) {
				return utils.SendError(c, fiber.StatusNotFound, err.Error())
			}
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return utils.SendSuccess(c, out.Segment)
	}
}
