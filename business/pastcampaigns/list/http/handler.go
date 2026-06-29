// Package http is the Past Campaigns list use-case's HTTP transport: it parses the
// whitelisted query string into the read filter and returns the standard paginated
// envelope (data = the unified log page, pagination = page/limit/total/totalPages).
package http

import (
	"math"
	"strings"
	"time"

	"email-service-app/business/pastcampaigns/_shared/contracts"
	"email-service-app/business/pastcampaigns/list"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/past-campaigns/logs onto the use-case. Query params:
// search, actor (IR number), campaign_tag, channel, provider, sender, status,
// date | date_from | date_to (YYYY-MM-DD), sort_by (serial|actor), sort_dir
// (asc|desc), page, limit. page clamps to >= 1; limit clamps to [1,1000] → 50.
func Handler(uc list.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		page := c.QueryInt("page", 1)
		if page < 1 {
			page = 1
		}
		limit := utils.ClampPageSize(c.QueryInt("limit", 50))

		f := contracts.Filter{
			Search:     strings.TrimSpace(c.Query("search")),
			ActorIR:    strings.TrimSpace(c.Query("actor")),
			Tag:        strings.TrimSpace(c.Query("campaign_tag")),
			CampaignID: strings.TrimSpace(c.Query("campaign_id")),
			Channel:    strings.TrimSpace(c.Query("channel")),
			Provider:   strings.TrimSpace(c.Query("provider")),
			Sender:     strings.TrimSpace(c.Query("sender")),
			Status:     strings.TrimSpace(c.Query("status")),
			SortBy:     strings.TrimSpace(c.Query("sort_by")),
			SortDir:    strings.TrimSpace(c.Query("sort_dir")),
			Page:       page,
			Limit:      limit,
		}
		f.DateFrom, f.DateTo = parseDateRange(c)

		out, err := uc.Execute(c.UserContext(), list.Input{Filter: f})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}

		totalPages := 0
		if limit > 0 {
			totalPages = int(math.Ceil(float64(out.Total) / float64(limit)))
		}
		return utils.SendSuccessWithPagination(c, out.Logs, &utils.PaginationMeta{
			Page: page, Limit: limit, Total: out.Total, TotalPages: totalPages,
		})
	}
}

// parseDateRange reads the optional date filter as a single day (date=YYYY-MM-DD →
// that whole day) or an explicit [date_from, date_to] range (each YYYY-MM-DD,
// inclusive of the end day). Unparseable / absent values yield nil bounds.
func parseDateRange(c *fiber.Ctx) (*time.Time, *time.Time) {
	if day := strings.TrimSpace(c.Query("date")); day != "" {
		if d, err := time.Parse("2006-01-02", day); err == nil {
			from := d
			to := d.Add(24*time.Hour - time.Nanosecond)
			return &from, &to
		}
	}
	var from, to *time.Time
	if v := strings.TrimSpace(c.Query("date_from")); v != "" {
		if d, err := time.Parse("2006-01-02", v); err == nil {
			from = &d
		}
	}
	if v := strings.TrimSpace(c.Query("date_to")); v != "" {
		if d, err := time.Parse("2006-01-02", v); err == nil {
			end := d.Add(24*time.Hour - time.Nanosecond)
			to = &end
		}
	}
	return from, to
}
