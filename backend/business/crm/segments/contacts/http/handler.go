package http

import (
	"errors"

	"email-service-app/business/crm/_shared/contracts"
	"email-service-app/business/crm/segments/contacts"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler serves GET /api/v1/crm/segments/:id/contacts — the expanded member
// list for a saved audience (static frozen list or live dynamic query).
func Handler(uc contacts.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		page := c.QueryInt("page", 1)
		if page < 1 {
			page = 1
		}
		limit := c.QueryInt("limit", 20)
		if limit < 1 {
			limit = 20
		}
		if limit > 100 {
			limit = 100
		}

		out, err := uc.Execute(c.UserContext(), contacts.Input{
			SegmentID: c.Params("id"),
			Page:      page,
			Limit:     limit,
		})
		if err != nil {
			if errors.Is(err, contracts.ErrSegmentNotFound) {
				return utils.SendError(c, fiber.StatusNotFound, err.Error())
			}
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}

		totalPages := 0
		if out.Limit > 0 {
			totalPages = int((out.Total + int64(out.Limit) - 1) / int64(out.Limit))
		}
		return utils.SendSuccessWithPagination(c, out.Contacts, &utils.PaginationMeta{
			Page:       out.Page,
			Limit:      out.Limit,
			Total:      out.Total,
			TotalPages: totalPages,
		})
	}
}
