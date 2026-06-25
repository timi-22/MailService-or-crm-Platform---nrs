// Package list is the "list / filter tickets" use-case behind
// GET /api/v1/support/tickets. Pure application logic depending only on the
// support ticket read port; the HTTP layer attaches pagination metadata.
package list

import (
	"context"

	"email-service-app/business/support/_shared/contracts"
)

// UseCase returns one filtered page of the ticket queue.
type UseCase struct {
	Repo contracts.TicketRepo
}

// Execute fetches the page plus the unpaged total behind the filter.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	tickets, total, err := uc.Repo.List(ctx, contracts.TicketQuery{
		Status:     in.Status,
		Priority:   in.Priority,
		Category:   in.Category,
		Channel:    in.Channel,
		AssignedTo: in.AssignedTo,
		ContactID:  in.ContactID,
		Search:     in.Search,
		Page:       in.Page,
		Limit:      in.Limit,
	})
	if err != nil {
		return Output{}, err
	}
	return Output{Tickets: tickets, Total: total}, nil
}
