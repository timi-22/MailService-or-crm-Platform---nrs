// Package http is the template preview use-case's HTTP transport. The optional
// { date_format } body selects the sample date rendering; the response echoes the
// (defaulted) format alongside the sample map — byte-identical to the legacy
// controller, including the unconditional 200 even on a malformed body.
package http

import (
	"email-service-app/business/template/preview"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts POST /api/v1/templates/preview onto the use-case.
func Handler(uc preview.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var body struct {
			DateFormat string `json:"date_format"`
		}
		_ = c.BodyParser(&body)
		sample := uc.Execute(body.DateFormat)
		df := body.DateFormat
		if df == "" {
			df = "02 Jan 2006"
		}
		return c.JSON(fiber.Map{
			"success":     true,
			"sample_data": sample,
			"date_format": df,
		})
	}
}
