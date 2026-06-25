package http

import (
	"errors"

	"email-service-app/business/crm/notes/create"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

type request struct {
	Body   string `json:"body"`
	Pinned bool   `json:"pinned"`
}

// Handler serves POST /api/v1/crm/contacts/:id/notes.
func Handler(uc create.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req request
		if err := c.BodyParser(&req); err != nil {
			return utils.SendError(c, fiber.StatusBadRequest, "invalid request body")
		}

		out, err := uc.Execute(c.UserContext(), create.Input{
			ContactID: c.Params("id"),
			Body:      req.Body,
			Pinned:    req.Pinned,
			AuthorID:  utils.GetUserID(c),
			AuthorTag: utils.GetUserName(c),
		})

		switch {
		case err == nil:
			return utils.SendCreated(c, out.Note)
		case errors.Is(err, create.ErrEmptyBody):
			return utils.SendError(c, fiber.StatusBadRequest, "note body is required")
		default:
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
	}
}
