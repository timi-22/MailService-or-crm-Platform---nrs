// Package get is the "get one credential by id" use-case behind
// GET /api/v1/dashboard/email-addresses/:id. It enforces ownership: a credential
// belonging to another user is refused with ErrNotAuthorised. Secrets are
// stripped by json:"-" on serialisation.
package get

import (
	"context"

	"email-service-app/business/smtpcredential/_shared/contracts"
)

type UseCase struct {
	Repo contracts.Repo
}

func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	cred, err := uc.Repo.FindByID(ctx, in.ID)
	if err != nil {
		return Output{}, ErrNotFound
	}
	if cred.UserID != in.UserID {
		return Output{}, ErrNotAuthorised
	}
	return Output{Credential: cred}, nil
}
