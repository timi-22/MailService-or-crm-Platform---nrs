// Package http is the template query-details use-case's HTTP transport. The
// use-case already returns the full { success, fields } map, so the handler just
// serialises it — byte-identical to the legacy controller.
package http

import (
	"email-service-app/business/template/querydetails"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/templates/meta/query-details onto the use-case.
func Handler(uc querydetails.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.JSON(uc.Execute())
	}
}
