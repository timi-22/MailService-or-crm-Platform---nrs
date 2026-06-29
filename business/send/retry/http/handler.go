// Package http is the retry HTTP transport: POST
// /api/v1/past-campaigns/retry/:channel/:id re-queues one FAILED log row. The
// channel + id ride as path segments (mirroring the detail route); the body is
// empty. A row that is not failed returns 409; an unknown id returns 404.
package http

import (
	"errors"

	"email-service-app/business/send/_shared/contracts"
	"email-service-app/business/send/retry"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts the retry route onto the use-case.
func Handler(uc retry.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Params("id")
		if id == "" {
			return utils.SendError(c, fiber.StatusBadRequest, "id is required")
		}
		err := uc.Execute(c.UserContext(), retry.Input{
			Channel: c.Params("channel"),
			LogID:   id,
		})
		switch {
		case errors.Is(err, contracts.ErrLogNotFound):
			return utils.SendError(c, fiber.StatusNotFound, "log not found")
		case errors.Is(err, contracts.ErrNotFailed):
			return utils.SendError(c, fiber.StatusConflict, "only failed rows can be retried")
		case err != nil:
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return utils.SendSuccess(c, fiber.Map{"id": id, "status": "queued"})
	}
}
