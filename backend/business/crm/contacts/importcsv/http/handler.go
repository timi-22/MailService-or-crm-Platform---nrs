package http

import (
	"email-service-app/business/crm/contacts/importcsv"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

type rowReq struct {
	FullName    string `json:"full_name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	TIN         string `json:"tin"`
	Company     string `json:"company"`
	Title       string `json:"title"`
	TaxOffice   string `json:"tax_office"`
	State       string `json:"state"`
	ContactType string `json:"contact_type"`
	Status      string `json:"status"`
}

type request struct {
	Contacts []rowReq `json:"contacts"`
}

// Handler serves POST /api/v1/crm/contacts/import.
func Handler(uc importcsv.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req request
		if err := c.BodyParser(&req); err != nil {
			return utils.SendError(c, fiber.StatusBadRequest, "invalid request body")
		}

		rows := make([]importcsv.Row, 0, len(req.Contacts))
		for _, r := range req.Contacts {
			rows = append(rows, importcsv.Row{
				FullName:    r.FullName,
				Email:       r.Email,
				Phone:       r.Phone,
				TIN:         r.TIN,
				Company:     r.Company,
				Title:       r.Title,
				TaxOffice:   r.TaxOffice,
				State:       r.State,
				ContactType: r.ContactType,
				Status:      r.Status,
			})
		}

		out, err := uc.Execute(c.UserContext(), importcsv.Input{
			Rows:     rows,
			ActorTag: utils.GetUserName(c),
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return utils.SendSuccess(c, fiber.Map{"imported": out.Imported})
	}
}
