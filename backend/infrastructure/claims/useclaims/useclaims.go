// Package useclaims is the transport-side access layer over infrastructure/claims, mirroring
// debt-mgt-service's pkg/claims/useclaims. It owns the office Fiber-locals keys
// the auth middleware stamps after gating, plus small typed readers (OfficeID /
// Coverage / IsNational / OfficeIDs) handlers use to scope their work to the
// caller's reachable offices.
//
// Primary authentication — bearer verify + the Redis session/blacklist/deleted
// checks — stays in the infrastructure auth middleware; this package is the office
// half: the gate logic the user asked to "useclaims for ... access". The infra
// middleware imports these keys to write the office scope, so there is a single key
// system and no second token-verification path to drift out of sync.
package useclaims

import (
	"email-service-app/infrastructure/claims"

	"github.com/gofiber/fiber/v2"
)

// Fiber-locals keys — written once by the auth middleware via SetScope after the
// office gate passes, read back by the typed getters below.
const (
	LocalOfficeID  = "user_office_id"
	LocalCoverage  = "user_coverage"
	LocalOfficeIDs = "user_office_ids"
)

// SetScope resolves the caller's coverage into a concrete reachable-office set and
// writes it (with the raw office id + coverage) into Fiber locals. Called by the
// auth middleware right after it verifies the token and clears the gate. Storing
// the *resolved* set here — rather than recomputing per handler — means a handler
// only reads IsNational + OfficeIDs and never needs the raw RegionalOffices list.
func SetScope(c *fiber.Ctx, cl *claims.Claims) {
	c.Locals(LocalOfficeID, cl.OfficeID)
	c.Locals(LocalCoverage, cl.Coverage)
	c.Locals(LocalOfficeIDs, cl.GetOfficeIDs()) // nil for NATIONAL (all offices)
}

// OfficeID reads the caller's own office id from Fiber locals (0 if unset).
func OfficeID(c *fiber.Ctx) int {
	if v := c.Locals(LocalOfficeID); v != nil {
		if n, ok := v.(int); ok {
			return n
		}
	}
	return 0
}

// Coverage reads the caller's coverage from Fiber locals ("" if unset). NATIONAL
// reaches every office; REGIONAL reaches the offices in OfficeIDs; OFFICE reaches
// only its own office_id.
func Coverage(c *fiber.Ctx) string {
	if v := c.Locals(LocalCoverage); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// IsNational reports whether the caller operates at NATIONAL coverage (may reach
// every office, so office filters are skipped).
func IsNational(c *fiber.Ctx) bool {
	return Coverage(c) == claims.CoverageNational
}

// OfficeIDs reads the caller's resolved reachable-office set from Fiber locals.
// For NATIONAL it is nil (no filter — every office); for REGIONAL it is the token's
// office set; for OFFICE it is the caller's single office. An empty (non-nil) slice
// means "no reachable office" and MUST fail closed to no rows. Callers gate on
// IsNational first to tell "all" (nil) apart from "none" ([]).
func OfficeIDs(c *fiber.Ctx) []int {
	if v := c.Locals(LocalOfficeIDs); v != nil {
		if ids, ok := v.([]int); ok {
			return ids
		}
	}
	return nil
}
