// Package contracts declares the deliverability feature's OWNED read port — the
// interface its list use-case depends on, expressed purely in domain terms. The
// concrete adapter is the same EmailDeliverabilityRepo the worker writes failures
// through (Get / RecordFailure); here it is read back for the Email Deliverability
// admin page, so neither side imports the other's package.
package contracts

import (
	"context"
	"errors"

	"email-service-app/business/_cores/models"
)

// ErrEntryNotFound is returned when a delete targets an address that isn't in the ledger,
// so the admin page can tell "already gone" apart from a real failure.
var ErrEntryNotFound = errors.New("deliverability entry not found")

// Reader is the read port behind the Email Deliverability page. List returns one page
// of ledger rows (newest failure first) plus the total match count, optionally filtered
// by a search term that matches the email address OR the recipient id — the page is
// searchable by either (all ids are strings). The ledger is keyed globally by address
// (no office column), so there is no coverage scope here.
type Reader interface {
	List(ctx context.Context, search string, page, limit int) ([]models.DeliverabilityEntry, int64, error)
}

// Remover is the write port behind the admin's "delete address" action. Delete is keyed
// by the address — the ledger's natural key — and normalises it the same way the gate and
// the failure upsert do, so the caller can pass the address exactly as the list shows it.
// A delete that hits no row returns ErrEntryNotFound.
type Remover interface {
	Delete(ctx context.Context, email string) error
}
