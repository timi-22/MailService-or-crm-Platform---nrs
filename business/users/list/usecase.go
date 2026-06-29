// Package list is the "list user roster" use-case behind GET /api/v1/users.
// Superadmin-only (gated at the router). Pure application logic over the users
// Manager port; the HTTP layer clamps the page window and attaches metadata.
package list

import (
	"context"

	"email-service-app/business/users/_shared/contracts"
)

// UseCase wires the users read+write port. Constructed once at boot, reused per
// request (holds no per-request state).
type UseCase struct {
	Manager contracts.Manager
}

func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	users, total, err := uc.Manager.List(ctx, contracts.Query{
		Search: in.Search,
		Page:   in.Page,
		Limit:  in.Limit,
	})
	if err != nil {
		return Output{}, err
	}
	return Output{Users: users, Total: total}, nil
}
