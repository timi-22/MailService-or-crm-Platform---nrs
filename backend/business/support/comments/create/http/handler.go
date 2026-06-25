// Package http is the create-comment use-case's HTTP transport. It parses the
// comment body, resolves the author's identity from the JWT, and returns the
// standard created envelope.
package http

import (
	"errors"

	"email-service-app/business/support/comments/create"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// reqBody is the JSON contract for POST /api/v1/support/tickets/:id/comments.
type reqBody struct {
	Body       string `json:"body"`
	IsInternal bool   `json:"is_internal"`
}

// Handler adapts POST /api/v1/support/tickets/:id/comments onto the use-case.
func Handler(uc create.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var b reqBody
		if err := c.BodyParser(&b); err != nil {
			return utils.SendError(c, fiber.StatusBadRequest, "invalid request body")
		}

		authorID := utils.GetUserIRNo(c)
		if authorID == "" {
			authorID = utils.GetUserID(c)
		}

		out, err := uc.Execute(c.UserContext(), create.Input{
			TicketID:   c.Params("id"),
			Body:       b.Body,
			IsInternal: b.IsInternal,
			AuthorID:   authorID,
			AuthorName: utils.GetUserName(c),
		})
		switch {
		case err == nil:
		case errors.Is(err, create.ErrMissingBody):
			return utils.SendError(c, fiber.StatusBadRequest, "comment body is required")
		default:
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return utils.SendCreated(c, out.Comment)
	}
}
