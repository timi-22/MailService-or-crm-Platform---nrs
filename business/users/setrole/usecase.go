// Package setrole is the promote/demote use-case behind PUT /api/v1/users/:id/role.
// Superadmin-only (gated at the router). One parametric endpoint covers both
// directions via is_superadmin; an admin may not demote themselves.
package setrole

import (
	"context"

	"email-service-app/business/users/_shared/contracts"
)

// UseCase wires the users write port. Constructed once at boot, reused per request
// (holds no per-request state).
type UseCase struct {
	Manager contracts.Manager
}

func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	if in.UserID == in.ActorID && !in.IsSuperAdmin {
		return Output{}, ErrCannotDemoteSelf
	}
	user, err := uc.Manager.SetSuperAdmin(ctx, in.UserID, in.IsSuperAdmin)
	if err != nil {
		return Output{}, err
	}
	return Output{User: user}, nil
}
