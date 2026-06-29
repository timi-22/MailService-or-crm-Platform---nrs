// Package http is the audit-list use-case's HTTP transport — the thin Fiber
// adapter that parses the query, delegates to the pure use-case, and shapes the
// keyset response ({ success, logs, count, next_cursor }). It owns cursor
// encode/decode (a transport concern); the use-case it calls stays free of fiber.
package http

import (
	"email-service-app/business/audit/list"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/audit?action=&actor=&limit=&cursor= onto the
// use-case. cursor is the opaque keyset token from a prior page's next_cursor;
// limit is clamped to [1, 1000]. The frontend turns logs into a CSV export.
func Handler(uc list.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		limit := utils.ClampPageSize(c.QueryInt("limit", utils.DefaultPageSize))
		// A malformed/empty cursor decodes to the zero position → first page.
		beforeAt, beforeID, _ := utils.DecodeCursor(c.Query("cursor"))

		out, err := uc.Execute(c.UserContext(), list.Input{
			Action:   c.Query("action"),
			Actor:    c.Query("actor"),
			Limit:    limit,
			BeforeAt: beforeAt,
			BeforeID: beforeID,
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}

		// A full page implies more rows may follow: emit the last row's cursor so the
		// client can fetch the next page. A short page ends the scan (empty cursor).
		nextCursor := ""
		if len(out.Logs) == limit {
			last := out.Logs[len(out.Logs)-1]
			nextCursor = utils.EncodeCursor(last.At, last.ID)
		}

		return c.JSON(fiber.Map{
			"success":     true,
			"logs":        out.Logs,
			"count":       len(out.Logs),
			"next_cursor": nextCursor,
		})
	}
}
