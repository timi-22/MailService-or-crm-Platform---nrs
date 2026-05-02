// internal/controllers/campaign/campaign.go
package campaign_controller

import (
	"strconv"

	campaign_service "email-service-app/internal/services/campaign"
	"email-service-app/pkg/utils"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type Controller struct {
	logger  *zap.Logger
	service *campaign_service.Service
}

func New(logger *zap.Logger, svc *campaign_service.Service) *Controller {
	return &Controller{logger: logger, service: svc}
}

// List — GET /api/v1/campaigns
func (c *Controller) List(ctx *fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Query("limit", "20"))
	if page < 1 { page = 1 }
	if limit < 1 || limit > 200 { limit = 20 }

	campaigns, total, err := c.service.ListForUser(ctx.Context(), utils.GetUserID(ctx), page, limit)
	if err != nil {
		return utils.SendError(ctx, fiber.StatusInternalServerError, err.Error())
	}
	return utils.SendSuccessWithPagination(ctx, campaigns, &utils.PaginationMeta{
		Page: page, Limit: limit, Total: total,
		TotalPages: int((total + int64(limit) - 1) / int64(limit)),
	})
}

// Get — GET /api/v1/campaigns/:id
func (c *Controller) Get(ctx *fiber.Ctx) error {
	campaign, err := c.service.GetByID(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return utils.SendError(ctx, fiber.StatusNotFound, err.Error())
	}
	return utils.SendSuccess(ctx, campaign)
}
