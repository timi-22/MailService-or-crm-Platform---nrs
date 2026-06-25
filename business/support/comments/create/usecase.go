// Package create is the "post a comment on a ticket" use-case behind
// POST /api/v1/support/tickets/:id/comments. It validates the body, stamps the
// staff author, and appends the entry to the thread. Pure application logic
// depending only on the ticket-comment write port.
package create

import (
	"context"

	"email-service-app/business/_cores/models"
	"email-service-app/business/support/_shared/contracts"
)

// UseCase appends a comment to a ticket's thread.
type UseCase struct {
	Repo contracts.TicketCommentRepo
}

// Execute validates and persists the comment, authored by the calling staff member.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	if in.Body == "" {
		return Output{}, ErrMissingBody
	}

	cm := models.TicketComment{
		TicketID:   in.TicketID,
		AuthorID:   in.AuthorID,
		AuthorName: in.AuthorName,
		AuthorType: "staff",
		Body:       in.Body,
		IsInternal: in.IsInternal,
	}

	if err := uc.Repo.Create(ctx, &cm); err != nil {
		return Output{}, err
	}

	return Output{Comment: cm}, nil
}
