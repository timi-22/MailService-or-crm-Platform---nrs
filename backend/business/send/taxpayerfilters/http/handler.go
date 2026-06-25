package http

import (
	"email-service-app/business/_cores/models"
	"email-service-app/business/send/taxpayerfilters"
	"email-service-app/infrastructure/claims/useclaims"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/send-email/taxpayer-filters onto the filter-options
// use-case. The envelope is {success, offices, states} — both rendered as [] (never
// null) so the FE can bind the dropdowns directly.
func Handler(uc taxpayerfilters.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext())
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}

		offices := out.Offices
		// Coverage scoping mirrors the resolve endpoint's row clamp: a NATIONAL
		// officer sees every office; a non-national one only the offices on their
		// token — OFFICE coverage carries a single office, REGIONAL the whole region.
		if !useclaims.IsNational(c) {
			offices = scopeToOffices(offices, useclaims.OfficeIDs(c))
		}
		if offices == nil {
			offices = []models.TaxpayerOffice{}
		}
		states := out.States
		if states == nil {
			states = []models.TaxpayerState{}
		}
		return c.JSON(fiber.Map{
			"success": true,
			"offices": offices,
			"states":  states,
		})
	}
}

// scopeToOffices keeps only the offices within the caller's reachable set, so a
// non-national user's dropdown can neither display nor offer an office outside their
// coverage. An empty reachable set (unknown/zero coverage) fails closed to no
// options.
func scopeToOffices(all []models.TaxpayerOffice, reachable []int) []models.TaxpayerOffice {
	if len(reachable) == 0 {
		return []models.TaxpayerOffice{}
	}
	allowed := make(map[int]struct{}, len(reachable))
	for _, id := range reachable {
		allowed[id] = struct{}{}
	}
	out := make([]models.TaxpayerOffice, 0, len(reachable))
	for _, o := range all {
		if _, ok := allowed[o.OfficeID]; ok {
			out = append(out, o)
		}
	}
	return out
}
