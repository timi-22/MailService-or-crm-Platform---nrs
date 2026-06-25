package list

import (
	"context"

	"email-service-app/business/crm/_shared/contracts"
)

// UseCase reads a contact's timeline (most-recent activity, capped by limit).
type UseCase struct {
	Reader contracts.ActivityReader
}

// Execute returns the contact's activity feed.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	as, err := uc.Reader.ListByContact(ctx, in.ContactID, in.Limit)
	if err != nil {
		return Output{}, err
	}
	return Output{Activities: as}, nil
}
