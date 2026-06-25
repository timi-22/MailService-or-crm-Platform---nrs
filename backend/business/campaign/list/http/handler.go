// Package http is the campaign list use-case's HTTP transport — it returns the
// standard paginated success envelope, byte-identical to the legacy controller.
package http

import (
	"email-service-app/business/campaign/list"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/campaigns?page=&limit= onto the use-case, scoped to
// the caller. page clamps to >= 1; limit clamps to [1, 200] falling back to 20 —
// matching the legacy controller.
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
			UserID: utils.GetUserID(c),
			Page:   page,
			Limit:  limit,
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return utils.SendSuccessWithPagination(c, out.Campaigns, &utils.PaginationMeta{
			Page: page, Limit: limit, Total: out.Total,
			TotalPages: int((out.Total + int64(limit) - 1) / int64(limit)),
		})
	}
}
