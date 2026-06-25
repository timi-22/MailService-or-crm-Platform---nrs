package http

import (
	"email-service-app/business/crm/directory/list"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler serves GET /api/v1/crm/directory — the unified contacts directory: the
// synced taxpayer roll (taxpayer_details) plus the curated consultant table, each
// row type-tagged (taxpayer | consultant). Read-only; filters mirror the per-source
// lists (search / type / status / state / tax_office).
func Handler(uc list.UseCase) fiber.Handler {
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

		out, err := uc.Execute(c.UserContext(), list.Input{
			Search:    c.Query("search", ""),
			Type:      c.Query("type", ""),
			Status:    c.Query("status", ""),
			State:     c.Query("state", ""),
			TaxOffice: c.Query("tax_office", ""),
			Page:      page,
			Limit:     limit,
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}

		totalPages := 0
		if limit > 0 {
			totalPages = int((out.Total + int64(limit) - 1) / int64(limit))
		}
		return utils.SendSuccessWithPagination(c, out.Entries, &utils.PaginationMeta{
			Page:       out.Page,
			Limit:      out.Limit,
			Total:      out.Total,
			TotalPages: totalPages,
		})
	}
}
