// Package contracts declares the recentlycontacted feature's OWNED read port —
// the interface its list use-case depends on, expressed purely in domain terms
// (business/_cores/models) with no persistence or transport types. The write side
// of the aggregate lives behind the send feature's own RecentlyContactedRepo port
// (the dispatch path populates it); this read port is satisfied by the same
// infrastructure adapter without either feature importing the other.
package contracts

import (
	"context"

	"email-service-app/business/_cores/models"
)

// RecentlyContactedQuery filters the recently-contacted list. Scope is the
// caller's reachable-office set (from the auth claims) — the coverage boundary
// the list reads through, so a user sees their whole office's contacts within
// coverage rather than only their own. Limit/Offset paginate, newest-contact
// first.
type RecentlyContactedQuery struct {
	Scope  models.OfficeScope
	Limit  int
	Offset int
}

// RecentlyContactedRepo is the read port behind the recently-contacted list view.
type RecentlyContactedRepo interface {
	// List returns the recently-contacted rows within the query's office scope,
	// most-recent contact first, with a clamped page size.
	List(ctx context.Context, q RecentlyContactedQuery) ([]models.RecentlyContacted, error)
}
