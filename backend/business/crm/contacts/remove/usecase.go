package remove

import (
	"context"

	"email-service-app/business/crm/_shared/contracts"
)

// UseCase deletes a contact by ID.
type UseCase struct {
	Repo contracts.ContactRepo
}

// Execute removes the contact.
func (uc UseCase) Execute(ctx context.Context, in Input) error {
	return uc.Repo.Delete(ctx, in.ID)
}
