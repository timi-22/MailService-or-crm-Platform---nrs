// Package http is the dashboard metrics use-case's HTTP transport — the thin
// Fiber adapter that reads the authenticated identity + days window, delegates to
// the pure use-case, and wraps the result in the standard success envelope.
package http

import (
	"email-service-app/business/dashboard/metrics"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/dashboard/metrics?days= onto the use-case. The days
// window is clamped to [1, 365], falling back to 30 — matching the legacy
// controller exactly.
func Handler(uc metrics.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		days := c.QueryInt("days", 30)
		if days < 1 || days > 365 {
			days = 30
		}
		out, err := uc.Execute(c.UserContext(), metrics.Input{
			UserID: utils.GetUserID(c),
			Days:   days,
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return utils.SendSuccess(c, out)
	}
}
