// Package list is the read use-case behind the Email Deliverability admin page —
// GET /api/v1/deliverability. It returns one page of the suppression ledger (newest
// failure first) plus the total match count, optionally narrowed by a search term that
// matches the email address OR the recipient id. The ledger is keyed globally by
// address (no office column), so there is no coverage scope: every admin who can reach
// the page sees the whole ledger.
package list

import (
	"context"

	"email-service-app/business/deliverability/_shared/contracts"
)

// UseCase is the ledger read use-case. Ledger is the OWNED read port (contracts.Reader),
// satisfied by the same EmailDeliverabilityRepo the worker writes failures through — the
// page reads back what the send pipeline records.
type UseCase struct {
	Ledger contracts.Reader
}

// Execute pulls one page of ledger rows. It is a thin pass-through: the handler has
// already clamped page/limit and trimmed the search term, so this just hands the query
// to the read port and wraps the result in the Output the handler renders.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	entries, total, err := uc.Ledger.List(ctx, in.Search, in.Page, in.Limit)
	if err != nil {
		return Output{}, err
	}
	return Output{Entries: entries, Total: total}, nil
}
