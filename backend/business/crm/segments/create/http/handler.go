package http

import (
	"errors"

	"email-service-app/business/crm/segments/create"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

type filterRequest struct {
	Tags        []string `json:"tags"`
	State       string   `json:"state"`
	TaxOffice   string   `json:"tax_office"`
	ContactType string   `json:"contact_type"`
	Status      string   `json:"status"`
	Channel     string   `json:"channel"`
	Search      string   `json:"search"`
}

type createRequest struct {
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Type        string        `json:"type"`
	Filter      filterRequest `json:"filter"`
	MemberIDs   []string      `json:"member_ids"`
}

// Handler serves POST /api/v1/crm/segments — create a saved audience.
func Handler(uc create.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req createRequest
		if err := c.BodyParser(&req); err != nil {
			return utils.SendError(c, fiber.StatusBadRequest, "invalid request body")
		}

		out, err := uc.Execute(c.UserContext(), create.Input{
			OwnerID:     "", // org-wide: the whole team shares segments
			Name:        req.Name,
			Description: req.Description,
			Type:        req.Type,
			Filter: create.Filter{
				Tags:        req.Filter.Tags,
				State:       req.Filter.State,
				TaxOffice:   req.Filter.TaxOffice,
				ContactType: req.Filter.ContactType,
				Status:      req.Filter.Status,
				Channel:     req.Filter.Channel,
				Search:      req.Filter.Search,
			},
			MemberIDs: req.MemberIDs,
		})
		if err != nil {
			if errors.Is(err, create.ErrMissingName) || errors.Is(err, create.ErrInvalidType) {
				return utils.SendError(c, fiber.StatusBadRequest, err.Error())
			}
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}

		return utils.SendCreated(c, out.Segment)
	}
}
