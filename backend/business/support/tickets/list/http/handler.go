// Package http is the ticket list use-case's HTTP transport — it returns the
// standard paginated success envelope.
package http

import (
	"email-service-app/business/support/tickets/list"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/support/tickets onto the use-case. page clamps to
// >= 1; limit clamps to [1, 200] falling back to 20.
func Handler(uc list.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		page := c.QueryInt("page", 1)
		limit := c.QueryInt("limit", 20)
		if page < 1 {
			page = 1
		}
		if limit < 1 || limit > 200 {
			limit = 20
		}
		out, err := uc.Execute(c.UserContext(), list.Input{
			Status:     c.Query("status"),
			Priority:   c.Query("priority"),
			Category:   c.Query("category"),
			Channel:    c.Query("channel"),
			AssignedTo: c.Query("assigned_to"),
			ContactID:  c.Query("contact_id"),
			Search:     c.Query("search"),
			Page:       page,
			Limit:      limit,
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return utils.SendSuccessWithPagination(c, out.Tickets, &utils.PaginationMeta{
			Page: page, Limit: limit, Total: out.Total,
			TotalPages: int((out.Total + int64(limit) - 1) / int64(limit)),
		})
	}
}
