package http

import (
	"strings"

	domain "email-service-app/business/_cores/models"
	"email-service-app/business/deliverability/list"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/deliverability onto the ledger read use-case. The query
// carries an optional search term (q — matches the email address OR the recipient id)
// and the page window (page >= 1, limit clamped to [1,200], default 50). The envelope is
// {success, items, total, suppress_threshold}: items is the page (newest failure first),
// total the full match count (so the FE can paginate), and suppress_threshold echoes the
// failure-count cutoff so the FE can explain why a row is badged suppressed. Each item is
// reshaped to snake_case with a derived `suppressed` flag (failure_count > threshold).
func Handler(uc list.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		page := c.QueryInt("page", 1)
		if page < 1 {
			page = 1
		}
		limit := c.QueryInt("limit", 50)
		if limit < 1 || limit > 200 {
			limit = 50
		}

		out, err := uc.Execute(c.UserContext(), list.Input{
			Search: strings.TrimSpace(c.Query("q", "")),
			Page:   page,
			Limit:  limit,
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}

		items := make([]fiber.Map, 0, len(out.Entries))
		for _, e := range out.Entries {
			items = append(items, fiber.Map{
				"email_address":  e.EmailAddress,
				"recipient_id":   e.RecipientID,
				"recipient_type": e.RecipientType,
				"failure_count":  e.FailureCount,
				"last_reason":    e.LastReason,
				"last_failed_at": e.LastFailedAt,
				"created_at":     e.CreatedAt,
				"suppressed":     e.Suppressed(),
			})
		}
		return c.JSON(fiber.Map{
			"success":            true,
			"items":              items,
			"total":              out.Total,
			"suppress_threshold": domain.DeliverabilitySuppressThreshold,
		})
	}
}
