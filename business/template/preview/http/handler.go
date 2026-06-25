// Package http is the template preview use-case's HTTP transport. The use-case returns
// the taxpayer merge-variable sample map; the handler just serialises it as
// { success, sample_data }. The legacy { date_format } body is gone — dates are no
// longer a merge variable, so there is nothing to format.
package http

import (
	"email-service-app/business/template/preview"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts POST /api/v1/templates/preview onto the use-case.
func Handler(uc preview.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"success":     true,
			"sample_data": uc.Execute(),
		})
	}
}
