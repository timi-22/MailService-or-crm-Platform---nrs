package http

import (
	"strings"

	"email-service-app/business/crm/contacts/list"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler serves GET /api/v1/crm/contacts — the org-wide shared contact book.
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

		var tags []string
		if raw := strings.TrimSpace(c.Query("tags", "")); raw != "" {
			for _, t := range strings.Split(raw, ",") {
				if t = strings.TrimSpace(t); t != "" {
					tags = append(tags, t)
				}
			}
		}

		out, err := uc.Execute(c.UserContext(), list.Input{
			OwnerID:     "", // org-wide: the whole team shares contacts
			Search:      c.Query("search", ""),
			Status:      c.Query("status", ""),
			ContactType: c.Query("contact_type", ""),
			State:       c.Query("state", ""),
			TaxOffice:   c.Query("tax_office", ""),
			Channel:     c.Query("channel", ""),
			Tags:        tags,
			Page:        page,
			Limit:       limit,
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}

		totalPages := 0
		if limit > 0 {
			totalPages = int((out.Total + int64(limit) - 1) / int64(limit))
		}
		return utils.SendSuccessWithPagination(c, out.Contacts, &utils.PaginationMeta{
			Page:       out.Page,
			Limit:      out.Limit,
			Total:      out.Total,
			TotalPages: totalPages,
		})
	}
}
