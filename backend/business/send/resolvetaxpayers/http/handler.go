package http

import (
	"strconv"
	"strings"

	"email-service-app/business/_cores/models"
	"email-service-app/business/send/_shared/contracts"
	"email-service-app/business/send/resolvetaxpayers"
	"email-service-app/infrastructure/claims/useclaims"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/send-email/taxpayers onto the resolve use-case. The
// filter rides the query string: office_ids + state_ids (comma-separated; state_id
// is still accepted for a single state), tin, q, and the except_office_ids /
// except_state_ids / except_taxids exclusions. The envelope is {success, taxpayers,
// total} — taxpayers is the page, total the full match count (so the FE can offer
// "add all N" even when the page is smaller). limit defaults to 50 (preview); the FE
// passes a large limit to pull the whole audience for a send. total is always present,
// so a truncated page is visible.
func Handler(uc resolvetaxpayers.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		limit := c.QueryInt("limit", 50)
		if limit < 1 || limit > 5000 {
			limit = 50
		}
		offset := c.QueryInt("offset", 0)
		if offset < 0 {
			offset = 0
		}

		// Coverage scoping: a NATIONAL officer may target any office, so their
		// requested office_ids stand (empty = all offices). A non-national officer
		// is clamped to their reachable set — OFFICE to their own office, REGIONAL
		// to the offices on their token: an empty request defaults to that whole
		// set, a non-empty request is intersected with it (offices outside coverage
		// are dropped). The [0] fallback fails closed — a non-national caller never
		// widens to "all offices" via an empty list.
		officeIDs := parseIDs(c.Query("office_ids", ""))
		if !useclaims.IsNational(c) {
			reachable := useclaims.OfficeIDs(c)
			if len(officeIDs) == 0 {
				officeIDs = reachable
			} else {
				officeIDs = intersectIDs(officeIDs, reachable)
			}
			if len(officeIDs) == 0 {
				officeIDs = []int{0}
			}
		}

		// state_ids (comma list) is the multi-state selector; fall back to a single
		// state_id for the simple preview. except_* carve specific offices / states /
		// tax IDs back out of the selected set.
		stateIDs := parseIDs(c.Query("state_ids", ""))
		if len(stateIDs) == 0 {
			if sid := c.QueryInt("state_id", 0); sid > 0 {
				stateIDs = []int{sid}
			}
		}

		out, err := uc.Execute(c.UserContext(), resolvetaxpayers.Input{
			Filter: contracts.TaxpayerQuery{
				OfficeIDs:       officeIDs,
				StateIDs:        stateIDs,
				TIN:             strings.TrimSpace(c.Query("tin", "")),
				Search:          strings.TrimSpace(c.Query("q", "")),
				ExceptOfficeIDs: parseIDs(c.Query("except_office_ids", "")),
				ExceptStateIDs:  parseIDs(c.Query("except_state_ids", "")),
				ExceptTaxIDs:    parseStrs(c.Query("except_taxids", "")),
				Limit:           limit,
				Offset:          offset,
			},
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}

		taxpayers := out.Taxpayers
		if taxpayers == nil {
			taxpayers = []models.Taxpayer{} // render [] not null for the FE
		}
		return c.JSON(fiber.Map{
			"success":   true,
			"taxpayers": taxpayers,
			"total":     out.Total,
		})
	}
}

// intersectIDs returns the elements of want that also appear in have, preserving
// want's order and dropping duplicates. It is the coverage clamp for a non-national
// caller: requested office_ids ∩ reachable offices. A nil/empty have yields an empty
// result (the caller then fails closed to []int{0}).
func intersectIDs(want, have []int) []int {
	if len(want) == 0 || len(have) == 0 {
		return nil
	}
	allowed := make(map[int]struct{}, len(have))
	for _, id := range have {
		allowed[id] = struct{}{}
	}
	out := make([]int, 0, len(want))
	seen := make(map[int]struct{}, len(want))
	for _, id := range want {
		if _, ok := allowed[id]; !ok {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

// parseIDs splits a comma-separated office-id list, dropping blanks and non-positive
// / non-numeric entries (e.g. "78,90,178").
func parseIDs(s string) []int {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		if n, err := strconv.Atoi(strings.TrimSpace(p)); err == nil && n > 0 {
			out = append(out, n)
		}
	}
	return out
}

// parseStrs splits a comma-separated string list (e.g. except_taxids), trimming each
// entry and dropping blanks. Tax IDs are opaque strings, so no numeric coercion.
func parseStrs(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
