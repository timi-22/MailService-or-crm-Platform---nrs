package sse

import (
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// StreamHandler adapts GET /api/v1/send-email/stream/:job_id onto Service.Stream.
// The job_id was handed to the client by the dispatch endpoint; the user id comes
// from the auth middleware. A missing job_id is a 400. Kept here (next to the
// service) so the router wires one factory rather than an inline closure.
func StreamHandler(s *Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		jobID := c.Params("job_id")
		if jobID == "" {
			return utils.SendError(c, fiber.StatusBadRequest, "job_id is required")
		}
		return s.Stream(c, jobID, utils.GetUserID(c))
	}
}
