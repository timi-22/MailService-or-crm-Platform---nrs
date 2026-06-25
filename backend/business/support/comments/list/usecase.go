// Package list is the "fetch a ticket's conversation thread" use-case behind
// GET /api/v1/support/tickets/:id/comments. Pure application logic depending
// only on the ticket-comment read port; the thread is returned oldest-first and
// staff-only internal notes are filtered out unless explicitly requested.
package list

import (
	"context"

	"email-service-app/business/support/_shared/contracts"
)

// UseCase returns a ticket's comment thread.
type UseCase struct {
	Repo contracts.TicketCommentRepo
}

// Execute fetches the thread for the ticket, honouring the internal-notes filter.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	comments, err := uc.Repo.ListByTicket(ctx, in.TicketID, in.IncludeInternal)
	if err != nil {
		return Output{}, err
	}
	return Output{Comments: comments}, nil
}
