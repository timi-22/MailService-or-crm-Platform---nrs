package list

import (
	"context"

	"email-service-app/business/crm/_shared/contracts"
)

// UseCase lists every note attached to a contact.
type UseCase struct {
	Repo contracts.NoteRepo
}

// Execute returns the contact's notes.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	ns, err := uc.Repo.ListByContact(ctx, in.ContactID)
	if err != nil {
		return Output{}, err
	}
	return Output{Notes: ns}, nil
}
