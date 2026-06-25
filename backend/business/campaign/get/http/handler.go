// Package http is the campaign get use-case's HTTP transport.
package http

import (
	"email-service-app/business/campaign/get"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/campaigns/:id onto the use-case. A missing campaign
// is a 404 carrying the legacy "campaign not found" message; a hit returns the
// standard success envelope.
func Handler(uc get.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext(), get.Input{ID: c.Params("id")})
		if err != nil {
			return utils.SendError(c, fiber.StatusNotFound, err.Error())
		}
		return utils.SendSuccess(c, out.Campaign)
	}
}
