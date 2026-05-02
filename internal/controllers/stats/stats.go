// internal/controllers/stats/stats.go
package stats_controller

import (
	"strconv"
	"time"

	stats_service "email-service-app/internal/services/stats"
	"email-service-app/pkg/utils"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type Controller struct {
	logger  *zap.Logger
	service *stats_service.Service
}

func New(logger *zap.Logger, svc *stats_service.Service) *Controller {
	return &Controller{logger: logger, service: svc}
}

// Metrics — GET /api/v1/dashboard/metrics?days=30
func (c *Controller) Metrics(ctx *fiber.Ctx) error {
	days, _ := strconv.Atoi(ctx.Query("days", "30"))
	if days < 1 || days > 365 {
		days = 30
	}
	data, err := c.service.Metrics(ctx.Context(), utils.GetUserID(ctx), days)
	if err != nil {
		return utils.SendError(ctx, fiber.StatusInternalServerError, err.Error())
	}
	return utils.SendSuccess(ctx, data)
}

// EmailAddresses — GET /api/v1/dashboard/email-addresses?limit=5
func (c *Controller) EmailAddresses(ctx *fiber.Ctx) error {
	limit, _ := strconv.Atoi(ctx.Query("limit", "5"))
	if limit < 1 || limit > 50 {
		limit = 5
	}
	userID := utils.GetUserID(ctx)
	isSuperAdmin := utils.GetIsSuperAdmin(ctx)
	data, err := c.service.EmailAddresses(ctx.Context(), userID, isSuperAdmin, limit)
	if err != nil {
		return utils.SendError(ctx, fiber.StatusInternalServerError, err.Error())
	}
	return utils.SendSuccess(ctx, data)
}

// UserProfile — GET /api/v1/dashboard/user-profile
// Returns the user claims already in Fiber locals — no DB round-trip needed.
func (c *Controller) UserProfile(ctx *fiber.Ctx) error {
	return ctx.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"name":       utils.GetUserName(ctx),
			"email":      utils.GetUserEmail(ctx),
			"rank":       utils.GetUserRank(ctx),
			"is_head":    utils.GetUserIsHead(ctx),
			"unit":       utils.GetUserUnit(ctx),
			"tax_office": utils.GetUserTaxOffice(ctx),
		},
	})
}

// EventLogs — GET /api/v1/dashboard/event-logs?limit=20
func (c *Controller) EventLogs(ctx *fiber.Ctx) error {
	limit, _ := strconv.Atoi(ctx.Query("limit", "20"))
	if limit < 1 || limit > 200 {
		limit = 20
	}
	data, err := c.service.EventLogs(ctx.Context(), utils.GetUserID(ctx), limit)
	if err != nil {
		return utils.SendError(ctx, fiber.StatusInternalServerError, err.Error())
	}
	return utils.SendSuccess(ctx, data)
}

// PastEmailLogs — GET /api/v1/past-emails/logs
func (c *Controller) PastEmailLogs(ctx *fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Query("limit", "50"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 50000 {
		limit = 50
	}

	logs, total, err := c.service.PastEmailLogs(ctx.Context(), utils.GetUserID(ctx), page, limit)
	if err != nil {
		return utils.SendError(ctx, fiber.StatusInternalServerError, err.Error())
	}

	// Transform to mock-compatible format.
	// The frontend reads email_id (not id) and timestamp (alias of sent_at).
	out := make([]fiber.Map, 0, len(logs))
	for _, l := range logs {
		entry := fiber.Map{
			"email_id":       l.ID,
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
		// timestamp — alias of sent_at, used by the frontend for display
		if l.SentAt != nil {
			entry["timestamp"] = l.SentAt.Format(time.RFC3339)
		} else {
			entry["timestamp"] = l.CreatedAt.Format(time.RFC3339)
		}
		out = append(out, entry)
	}

	return ctx.JSON(fiber.Map{
		"success": true,
		"logs":    out,
		"total":   total,
	})
}

// PastEmailSummary — GET /api/v1/past-emails/summary
func (c *Controller) PastEmailSummary(ctx *fiber.Ctx) error {
	summary, err := c.service.PastEmailSummary(ctx.Context(), utils.GetUserID(ctx))
	if err != nil {
		return utils.SendError(ctx, fiber.StatusInternalServerError, err.Error())
	}
	return ctx.JSON(fiber.Map{"success": true, "summary": summary})
}

// PastEmailGrouped — GET /api/v1/past-emails/grouped
func (c *Controller) PastEmailGrouped(ctx *fiber.Ctx) error {
	groups, err := c.service.PastEmailGrouped(ctx.Context(), utils.GetUserID(ctx))
	if err != nil {
		return utils.SendError(ctx, fiber.StatusInternalServerError, err.Error())
	}
	return ctx.JSON(fiber.Map{"success": true, "groups": groups, "total": len(groups)})
}

// parseDate is a helper that returns a default if parsing fails.
func parseDate(s, def string) time.Time {
	if s != "" {
		if t, err := time.Parse("2006-01-02", s); err == nil {
			return t
		}
	}
	t, _ := time.Parse("2006-01-02", def)
	return t
}
