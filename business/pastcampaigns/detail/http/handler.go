// Package http is the Past Campaigns detail-modal HTTP transport — a thin Fiber
// adapter that reads the :channel + :id path params, delegates to the use-case and
// maps a missing row to 404.
package http

import (
	"errors"

	"email-service-app/business/pastcampaigns/_shared/contracts"
	"email-service-app/business/pastcampaigns/detail"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/past-campaigns/logs/:channel/:id onto the use-case.
func Handler(uc detail.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext(), detail.Input{
			Channel: c.Params("channel"),
			ID:      c.Params("id"),
		})
		switch {
		case err == nil:
			return utils.SendSuccess(c, out.Detail)
		case errors.Is(err, contracts.ErrLogNotFound):
			return utils.SendError(c, fiber.StatusNotFound, "log not found")
		default:
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
	}
}
