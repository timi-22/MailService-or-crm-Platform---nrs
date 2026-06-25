package http

import (
	"errors"

	"email-service-app/business/crm/_shared/contracts"
	"email-service-app/business/crm/contacts/update"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

type request struct {
	OwnerID          *string   `json:"owner_id"`
	FullName         *string   `json:"full_name"`
	Email            *string   `json:"email"`
	Phone            *string   `json:"phone"`
	TIN              *string   `json:"tin"`
	Company          *string   `json:"company"`
	Title            *string   `json:"title"`
	TaxOffice        *string   `json:"tax_office"`
	State            *string   `json:"state"`
	Address          *string   `json:"address"`
	ContactType      *string   `json:"contact_type"`
	Status           *string   `json:"status"`
	PreferredChannel *string   `json:"preferred_channel"`
	Tags             *[]string `json:"tags"`
	Summary          *string   `json:"summary"`
}

// Handler serves PUT /api/v1/crm/contacts/:id.
func Handler(uc update.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req request
		if err := c.BodyParser(&req); err != nil {
			return utils.SendError(c, fiber.StatusBadRequest, "invalid request body")
		}

		out, err := uc.Execute(c.UserContext(), update.Input{
			ID:               c.Params("id"),
			OwnerID:          req.OwnerID,
			FullName:         req.FullName,
			Email:            req.Email,
			Phone:            req.Phone,
			TIN:              req.TIN,
			Company:          req.Company,
			Title:            req.Title,
			TaxOffice:        req.TaxOffice,
			State:            req.State,
			Address:          req.Address,
			ContactType:      req.ContactType,
			Status:           req.Status,
			PreferredChannel: req.PreferredChannel,
			Tags:             req.Tags,
			Summary:          req.Summary,
			ActorID:          utils.GetUserID(c),
			ActorTag:         utils.GetUserName(c),
		})

		switch {
		case err == nil:
			return utils.SendSuccess(c, out.Contact)
		case errors.Is(err, contracts.ErrContactNotFound):
			return utils.SendError(c, fiber.StatusNotFound, "contact not found")
		case errors.Is(err, update.ErrMissingFields):
			return utils.SendError(c, fiber.StatusBadRequest, "full_name is required")
		default:
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
	}
}
