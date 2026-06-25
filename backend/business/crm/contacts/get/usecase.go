package get

import (
	"context"

	"email-service-app/business/crm/_shared/contracts"
)

// UseCase loads a single contact by ID.
type UseCase struct {
	Repo contracts.ContactRepo
}

// Execute returns the contact or contracts.ErrContactNotFound on a miss.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	contact, err := uc.Repo.FindByID(ctx, in.ID)
	if err != nil {
		return Output{}, err
	}
	return Output{Contact: contact}, nil
}
