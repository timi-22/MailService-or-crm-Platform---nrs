// Package contracts declares the deliverability feature's OWNED read port — the
// interface its list use-case depends on, expressed purely in domain terms. The
// concrete adapter is the same EmailDeliverabilityRepo the worker writes failures
// through (Get / RecordFailure); here it is read back for the Email Deliverability
// admin page, so neither side imports the other's package.
package contracts

import (
	"context"

	"email-service-app/business/_cores/models"
)

// Reader is the read port behind the Email Deliverability page. List returns one page
// of ledger rows (newest failure first) plus the total match count, optionally filtered
// by a search term that matches the email address OR the recipient id — the page is
// searchable by either (all ids are strings). The ledger is keyed globally by address
// (no office column), so there is no coverage scope here.
type Reader interface {
	List(ctx context.Context, search string, page, limit int) ([]models.DeliverabilityEntry, int64, error)
}
