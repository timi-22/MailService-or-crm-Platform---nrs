package http

import (
	"email-service-app/business/_cores/models"
	"email-service-app/business/send/resolvebytaxids"
	"email-service-app/infrastructure/claims/useclaims"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// MaxTaxIDs caps one paste/upload resolve. The FE parses the CSV/TXT and posts the
// IDs as JSON, dropping blanks; this is the backstop so a runaway file can't fan out
// into an unbounded IN (...) lookup.
const MaxTaxIDs = 1000

// Handler adapts POST /api/v1/send-email/taxpayers/by-taxids onto the resolve-by-IDs
// use-case. Body: {"taxids": ["...", ...]}. The use-case looks each up in the local
// cache and PRUNES against the caller's coverage (a non-national officer only keeps
// taxpayers in their reachable offices). The envelope is
// {success, taxpayers, total, exempted, requested, message} — exempted lists every
// dropped ID with a reason (not_found / out_of_coverage) and message summarises the
// split, so the FE can show "N of M resolved" and echo the offending IDs back.
func Handler(uc resolvebytaxids.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req struct {
			TaxIDs []string `json:"taxids"`
		}
		if err := c.BodyParser(&req); err != nil {
			return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
		}
		if len(req.TaxIDs) == 0 {
			return utils.SendError(c, fiber.StatusBadRequest, "taxids is required")
		}
		if len(req.TaxIDs) > MaxTaxIDs {
			return utils.SendError(c, fiber.StatusBadRequest, "Too many tax IDs (max 1000 per request)")
		}

		out, err := uc.Execute(c.UserContext(), resolvebytaxids.Input{
			TaxIDs:     req.TaxIDs,
			Reachable:  useclaims.OfficeIDs(c),
			IsNational: useclaims.IsNational(c),
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}

		taxpayers := out.Taxpayers
		if taxpayers == nil {
			taxpayers = []models.Taxpayer{} // render [] not null for the FE
		}
		exempted := out.Exempted
		if exempted == nil {
			exempted = []resolvebytaxids.ExemptedTaxID{}
		}
		return c.JSON(fiber.Map{
			"success":   true,
			"taxpayers": taxpayers,
			"total":     len(taxpayers),
			"exempted":  exempted,
			"requested": out.Requested,
			"message":   out.Message,
		})
	}
}
