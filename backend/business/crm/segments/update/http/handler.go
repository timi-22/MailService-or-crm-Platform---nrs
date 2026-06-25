package http

import (
	"errors"

	"email-service-app/business/crm/_shared/contracts"
	"email-service-app/business/crm/segments/update"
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

type updateRequest struct {
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Type        string        `json:"type"`
	Filter      filterRequest `json:"filter"`
	MemberIDs   []string      `json:"member_ids"`
}

// Handler serves PUT /api/v1/crm/segments/:id — update a saved audience.
func Handler(uc update.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req updateRequest
		if err := c.BodyParser(&req); err != nil {
			return utils.SendError(c, fiber.StatusBadRequest, "invalid request body")
		}

		out, err := uc.Execute(c.UserContext(), update.Input{
			ID:          c.Params("id"),
			Name:        req.Name,
			Description: req.Description,
			Type:        req.Type,
			Filter: update.Filter{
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
			if errors.Is(err, contracts.ErrSegmentNotFound) {
				return utils.SendError(c, fiber.StatusNotFound, err.Error())
			}
			if errors.Is(err, update.ErrInvalidType) {
				return utils.SendError(c, fiber.StatusBadRequest, err.Error())
			}
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}

		return utils.SendSuccess(c, out.Segment)
	}
}
