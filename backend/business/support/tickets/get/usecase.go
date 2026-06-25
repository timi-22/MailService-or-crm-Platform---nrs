// Package get is the "fetch one ticket" use-case behind
// GET /api/v1/support/tickets/:id. Pure application logic depending only on the
// support ticket read port.
package get

import (
	"context"

	"email-service-app/business/support/_shared/contracts"
)

// UseCase loads a single ticket by id.
type UseCase struct {
	Repo contracts.TicketRepo
}

// Execute returns the ticket, or contracts.ErrTicketNotFound when absent.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	t, err := uc.Repo.FindByID(ctx, in.ID)
	if err != nil {
		return Output{}, err
	}
	return Output{Ticket: t}, nil
}
