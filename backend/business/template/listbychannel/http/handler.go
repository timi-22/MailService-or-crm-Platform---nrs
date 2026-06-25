// Package http is the by-channel list use-case's HTTP transport — the thin Fiber
// adapter that resolves the request context and shapes the response body to match
// the legacy list shape ({ success, templates, total }). The use-case it calls
// stays free of fiber.
package http

import (
	"email-service-app/business/template/listbychannel"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/templates/by-channel?scope=&channel= onto the
// use-case. scope defaults to "all"; channel defaults to "email".
func Handler(uc listbychannel.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext(), listbychannel.Input{
			UserID:  utils.GetUserID(c),
			Scope:   c.Query("scope", "all"),
			Channel: c.Query("channel", "email"),
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return c.JSON(fiber.Map{
			"success":   true,
			"templates": out.Templates,
			"total":     len(out.Templates),
		})
	}
}
