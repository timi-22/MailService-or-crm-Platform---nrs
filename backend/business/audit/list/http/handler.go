// Package http is the audit-list use-case's HTTP transport — the thin Fiber
// adapter that parses the query, delegates to the pure use-case, and shapes the
// response ({ success, logs, total }). It is the sanctioned framework-touching
// layer; the use-case it calls stays free of fiber.
package http

import (
	"email-service-app/business/audit/list"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/audit?action=&actor=&limit=&offset= onto the
// use-case.
func Handler(uc list.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext(), list.Input{
			Action: c.Query("action"),
			Actor:  c.Query("actor"),
			Limit:  c.QueryInt("limit", 50),
			Offset: c.QueryInt("offset", 0),
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return c.JSON(fiber.Map{
			"success": true,
			"logs":    out.Logs,
			"total":   len(out.Logs),
		})
	}
}
