// Package stats is the "ticket queue board header" use-case behind
// GET /api/v1/support/tickets/stats. Pure application logic depending only on
// the support ticket read port; it returns the per-state counts the board
// renders above the ticket list.
package stats

import (
	"context"

	"email-service-app/business/support/_shared/contracts"
)

// UseCase aggregates the ticket queue into per-state counts.
type UseCase struct {
	Repo contracts.TicketRepo
}

// Execute returns the live ticket queue statistics.
func (uc UseCase) Execute(ctx context.Context, _ Input) (Output, error) {
	s, err := uc.Repo.Stats(ctx)
	if err != nil {
		return Output{}, err
	}
	return Output{Stats: s}, nil
}
