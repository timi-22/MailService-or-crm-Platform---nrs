// internal/controllers/sse/sse.go
package sse_controller

import (
	sse_service "email-service-app/internal/services/sse"
	"email-service-app/pkg/utils"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type Controller struct {
	logger  *zap.Logger
	service *sse_service.Service
}

func New(logger *zap.Logger, svc *sse_service.Service) *Controller {
	return &Controller{logger: logger, service: svc}
}

// Stream — GET /api/v1/send-email/stream/:job_id
// Opens an SSE connection for real-time dispatch progress.
// The job_id was returned by /send-email/dispatch.
func (c *Controller) Stream(ctx *fiber.Ctx) error {
	jobID := ctx.Params("job_id")
	if jobID == "" {
		return utils.SendError(ctx, fiber.StatusBadRequest, "job_id is required")
	}
	userID := utils.GetUserID(ctx)
	return c.service.Stream(ctx, jobID, userID)
}
