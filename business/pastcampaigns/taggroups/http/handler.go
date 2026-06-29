// Package http is the Past Campaigns tag-groups HTTP transport — a thin Fiber
// adapter that returns the tag groups in the standard success envelope.
package http

import (
	"email-service-app/business/pastcampaigns/taggroups"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/past-campaigns/tag-groups onto the use-case.
func Handler(uc taggroups.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext(), taggroups.Input{})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return utils.SendSuccess(c, out.Groups)
	}
}
