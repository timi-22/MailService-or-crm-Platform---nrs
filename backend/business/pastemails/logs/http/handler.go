// Package http is the past-emails logs use-case's HTTP transport. It owns the
// mock-compatible row reshaping the frontend depends on: email_id aliases the row
// id, timestamp aliases sent_at (RFC3339), and the response is the plain
// { success, logs, total } shape (not the standard envelope) — byte-identical to
// the legacy controller.
package http

import (
	"time"

	domain "email-service-app/business/_cores/models"
	"email-service-app/business/pastemails/logs"
	utils "email-service-app/infrastructure/helpers"
	"email-service-app/infrastructure/claims/useclaims"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/past-emails/logs?page=&limit= onto the use-case.
// page clamps to >= 1; limit clamps to [1, 50000] falling back to 50 — matching
// the legacy controller.
func Handler(uc logs.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		page := c.QueryInt("page", 1)
		limit := c.QueryInt("limit", 50)
		if page < 1 {
			page = 1
		}
		if limit < 1 || limit > 50000 {
			limit = 50
		}

		out, err := uc.Execute(c.UserContext(), logs.Input{
			Scope: domain.OfficeScope{National: useclaims.IsNational(c), OfficeIDs: useclaims.OfficeIDs(c)},
			Page:  page,
			Limit: limit,
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}

		// Transform to mock-compatible format. The frontend reads email_id (not
		// id) and timestamp (alias of sent_at).
		rows := make([]fiber.Map, 0, len(out.Logs))
		for _, l := range out.Logs {
			entry := fiber.Map{
				"email_id":       l.ID,
				"office_id":      l.OfficeID,
				"from_address":   l.FromAddress,
				"reply_to":       l.ReplyTo,
				"to_address":     l.ToAddress,
				"subject":        l.Subject,
				"has_attachment": l.HasAttachment,
				"sent_at":        l.SentAt,
				"delivered_at":   l.DeliveredAt,
				"viewed_at":      l.ViewedAt,
				"clicked_at":     l.ClickedAt,
				"status":         l.Status,
				"delivered":      l.Delivered,
				"bounced":        l.Bounced,
				"failed":         l.Failed,
				"viewed":         l.Viewed,
				"clicked":        l.Clicked,
				"error_reason":   l.ErrorReason,
				"smtp_code":      l.SMTPCode,
			}
			// timestamp — alias of sent_at, used by the frontend for display.
			if l.SentAt != nil {
				entry["timestamp"] = l.SentAt.Format(time.RFC3339)
			} else {
				entry["timestamp"] = l.CreatedAt.Format(time.RFC3339)
			}
			rows = append(rows, entry)
		}

		return c.JSON(fiber.Map{
			"success": true,
			"logs":    rows,
			"total":   out.Total,
		})
	}
}
