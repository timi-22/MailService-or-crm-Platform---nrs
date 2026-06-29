// Package http is the Past Campaigns tag drill-down HTTP transport. The tag rides
// as a ?tag= query param (free-text tags don't belong in a path segment); it
// returns the standard paginated envelope of the tag's campaigns.
package http

import (
	"math"
	"strings"

	"email-service-app/business/pastcampaigns/bytag"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/past-campaigns/by-tag?tag=&page=&limit= onto the
// use-case. tag is required; page clamps to >= 1; limit clamps to [1,1000] → 50.
func Handler(uc bytag.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		tag := strings.TrimSpace(c.Query("tag"))
		if tag == "" {
			return utils.SendError(c, fiber.StatusBadRequest, "tag is required")
		}
		page := c.QueryInt("page", 1)
		if page < 1 {
			page = 1
		}
		limit := utils.ClampPageSize(c.QueryInt("limit", 50))

		out, err := uc.Execute(c.UserContext(), bytag.Input{
			Tag:   tag,
			Page:  page,
			Limit: limit,
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}

		totalPages := 0
		if limit > 0 {
			totalPages = int(math.Ceil(float64(out.Total) / float64(limit)))
		}
		return utils.SendSuccessWithPagination(c, out.Campaigns, &utils.PaginationMeta{
			Page: page, Limit: limit, Total: out.Total, TotalPages: totalPages,
		})
	}
}
