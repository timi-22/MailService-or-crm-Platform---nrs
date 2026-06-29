// Package http is the user-roster list use-case's HTTP transport behind GET
// /api/v1/users?search=&page=&limit=. Superadmin-only (gated at the router). page
// clamps to >= 1; limit clamps to [1, 1000] falling back to 50 (the NRS page-size
// ladder caps at 1000 rows per fetch).
package http

import (
	"email-service-app/business/users/list"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/users onto the use-case.
func Handler(uc list.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		page := c.QueryInt("page", 1)
		if page < 1 {
			page = 1
		}
		limit := utils.ClampPageSize(c.QueryInt("limit", 50))
		out, err := uc.Execute(c.UserContext(), list.Input{
			Search: c.Query("search"),
			Page:   page,
			Limit:  limit,
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return utils.SendSuccessWithPagination(c, out.Users, &utils.PaginationMeta{
			Page: page, Limit: limit, Total: out.Total,
			TotalPages: int((out.Total + int64(limit) - 1) / int64(limit)),
		})
	}
}
