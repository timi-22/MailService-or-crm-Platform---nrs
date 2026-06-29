// Package http is the Past Campaigns option-lists HTTP transport — a thin Fiber
// adapter that returns the filter dropdowns in the standard success envelope.
package http

import (
	"email-service-app/business/pastcampaigns/options"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/past-campaigns/options onto the use-case.
func Handler(uc options.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext(), options.Input{})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return utils.SendSuccess(c, out.Options)
	}
}
