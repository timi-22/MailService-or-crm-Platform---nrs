// Package http is the list use-case's HTTP transport — the thin Fiber adapter
// that resolves the request context, delegates to the pure use-case, and shapes
// the response body exactly as the original controller did
// ({ success, templates, total }). This is the sanctioned framework-touching
// layer: it imports fiber and the response helpers, while the use-case it calls
// stays free of both.
package http

import (
	"email-service-app/business/template/list"
	"email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/templates?scope=all|system|personal onto the
// use-case.
func Handler(uc list.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext(), list.Input{
			UserID: utils.GetUserID(c),
			Scope:  c.Query("scope", "all"),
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
