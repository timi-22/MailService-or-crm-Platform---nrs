// Package remove is the "remove a user" use-case behind DELETE /api/v1/users/:id.
// Superadmin-only (gated at the router). Removal is a SOFT delete — the row stays
// for audit, deleted_account flips true, and the account can no longer sign in. An
// admin may not remove themselves here.
package remove

import (
	"context"
	"strings"

	"email-service-app/business/users/_shared/contracts"
)

// defaultMessage is stamped on the row when the admin gives no explicit reason.
const defaultMessage = "Account removed by an administrator."

// UseCase wires the users write port. Constructed once at boot, reused per request
// (holds no per-request state).
type UseCase struct {
	Manager contracts.Manager
}

func (uc UseCase) Execute(ctx context.Context, in Input) error {
	if in.UserID == in.ActorID {
		return ErrCannotRemoveSelf
	}
	msg := strings.TrimSpace(in.Message)
	if msg == "" {
		msg = defaultMessage
	}
	return uc.Manager.Remove(ctx, in.UserID, msg)
}
