package claims

import "strings"

// coverage.go holds the access-breadth resolvers that turn a caller's Coverage
// level into a concrete office-id set. They mirror debt-mgt-service's coverage.go
// but speak this service's flat int office_id (not a nested Office struct), and
// there is no taxpayer/staff split here — every caller is a Taxpayer-Services
// officer. Handlers and repositories use GetOfficeIDs / HasAccessToOffice to scope
// both who a caller may send to and which rows they may view.

// IsOffice reports OFFICE coverage — the caller is clamped to their own office_id.
func (c *Claims) IsOffice() bool {
	return strings.EqualFold(c.Coverage, CoverageOffice)
}

// IsRegional reports REGIONAL coverage — the caller reaches the fixed office set
// carried on the token (RegionalOffices).
func (c *Claims) IsRegional() bool {
	return strings.EqualFold(c.Coverage, CoverageRegional)
}

// IsNational reports NATIONAL coverage — the caller reaches every office.
func (c *Claims) IsNational() bool {
	return strings.EqualFold(c.Coverage, CoverageNational)
}

// GetOfficeIDs resolves the caller's coverage into the concrete office-id set they
// may reach. The contract is deliberately three-valued:
//
//   - NATIONAL → nil. nil means "no office filter" (every office); callers MUST
//     distinguish nil (all) from an empty slice (none) before applying a WHERE.
//   - REGIONAL → the office set on the token. An empty/absent list yields an empty
//     slice (reaches nothing — fails closed) rather than nil (everything).
//   - OFFICE / unknown → the caller's own office_id, or an empty slice when the
//     office is unknown (zero) so an unidentified caller fails closed to no offices.
func (c *Claims) GetOfficeIDs() []int {
	switch {
	case c.IsNational():
		return nil
	case c.IsRegional():
		if len(c.RegionalOffices) == 0 {
			return []int{}
		}
		out := make([]int, 0, len(c.RegionalOffices))
		for _, id := range c.RegionalOffices {
			if id > 0 {
				out = append(out, id)
			}
		}
		return out
	default: // OFFICE, or any unrecognised coverage — clamp to own office.
		if c.OfficeID <= 0 {
			return []int{}
		}
		return []int{c.OfficeID}
	}
}

// HasAccessToOffice reports whether the caller may reach the given office. NATIONAL
// always may; everyone else is checked against their resolved office set.
func (c *Claims) HasAccessToOffice(officeID int) bool {
	if c.IsNational() {
		return true
	}
	for _, id := range c.GetOfficeIDs() {
		if id == officeID {
			return true
		}
	}
	return false
}
