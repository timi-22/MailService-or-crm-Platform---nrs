// Package contracts declares the senders feature's OWNED read port — the
// interface its list use-case depends on, in pure domain terms
// (business/_cores/models) with no persistence or transport types. The unified
// senders directory (smtp / mailgun / sms / rcs) is office-scoped and
// channel/provider-filtered; the concrete adapter lives in
// infrastructure/database/postgres/repositories and is shared with the
// smtpcredential feature's credential-create mirror without either importing the
// other.
package contracts

import (
	"context"

	"email-service-app/business/_cores/models"
)

// Query filters the senders directory list. Scope is the caller's reachable-
// office set (the coverage boundary the picker reads through); Channel and
// Provider are optional equality filters that select one transport's view —
// email/smtp, email/mailgun, sms, rcs. An empty Channel or Provider means "any".
type Query struct {
	Scope    models.OfficeScope
	Channel  string
	Provider string
}

// Repo is the read port behind the senders directory list view.
type Repo interface {
	// List returns the directory rows within the query's office scope, filtered by
	// the optional channel/provider, ordered default-first then most-used.
	List(ctx context.Context, q Query) ([]models.Sender, error)
}
