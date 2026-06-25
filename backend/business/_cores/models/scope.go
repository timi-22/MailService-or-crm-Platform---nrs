package models

// OfficeScope is the access boundary a coverage level resolves to: the set of
// offices whose rows a caller may read or target. It is pure data — a handler
// builds it from the request's claims (NATIONAL → National=true; REGIONAL/OFFICE →
// National=false with the reachable OfficeIDs) and passes it down through a query
// DTO; the repository translates it into a WHERE on the denormalised office_id
// column the view tables carry.
//
// The two fields are deliberately distinct so "every office" is never confused
// with "no office": National=true applies no filter (all offices), whereas
// National=false with an empty OfficeIDs must fail closed to zero rows. Callers
// must never widen a scope from a query parameter — it is the server-enforced
// ceiling, mirroring the resolve endpoint's office clamp.
type OfficeScope struct {
	National  bool  `json:"-"`
	OfficeIDs []int `json:"-"`
}

// Unrestricted reports whether the scope imposes no office filter (NATIONAL
// coverage — every office is visible).
func (s OfficeScope) Unrestricted() bool { return s.National }
