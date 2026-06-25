// Package http is the message-log list use-case's HTTP transport — the thin
// Fiber adapter that resolves the query params, delegates to the pure use-case
// and shapes the paginated response. The use-case it calls stays free of fiber.
package http

import (
	"strconv"

	"email-service-app/business/send/messages"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/messages?campaign_id=&page=&limit= onto the
// use-case, returning the standard paginated success envelope.
func Handler(uc messages.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		campaignID := c.Query("campaign_id")
		if campaignID == "" {
			return utils.SendError(c, fiber.StatusBadRequest, "campaign_id is required")
		}

		page, _ := strconv.Atoi(c.Query("page", "1"))
		if page < 1 {
			page = 1
		}
		limit, _ := strconv.Atoi(c.Query("limit", "20"))
		if limit < 1 {
			limit = 20
		}

		out, err := uc.Execute(c.UserContext(), messages.Input{
			CampaignID: campaignID,
			Page:       page,
			Limit:      limit,
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}

		totalPages := int((out.Total + int64(limit) - 1) / int64(limit))
		return utils.SendSuccessWithPagination(c, out.Logs, &utils.PaginationMeta{
			Page:       page,
			Limit:      limit,
			Total:      out.Total,
			TotalPages: totalPages,
		})
	}
}
