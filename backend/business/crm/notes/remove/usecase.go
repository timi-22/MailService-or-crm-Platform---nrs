package remove

import (
	"context"

	"email-service-app/business/crm/_shared/contracts"
)

// UseCase deletes a note by ID.
type UseCase struct {
	Repo contracts.NoteRepo
}

// Execute removes the note.
func (uc UseCase) Execute(ctx context.Context, in Input) error {
	return uc.Repo.Delete(ctx, in.ID)
}
