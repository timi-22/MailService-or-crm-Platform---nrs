// Package add is the "register a user" use-case behind POST /api/v1/users.
// Superadmin-only (gated at the router). Pre-registering an email is what lets that
// officer sign in: SSO authenticates anyone the IdP knows, but the app admits only
// emails present in the roster. The new row is active immediately.
package add

import (
	"context"
	"strings"

	"email-service-app/business/_cores/models"
	"email-service-app/business/users/_shared/contracts"
)

// UseCase wires the users write port. Constructed once at boot, reused per request
// (holds no per-request state).
type UseCase struct {
	Manager contracts.Manager
}

func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return Output{}, ErrNameRequired
	}
	email := strings.TrimSpace(strings.ToLower(in.Email))
	if email == "" {
		return Output{}, ErrEmailRequired
	}

	// Office identity (rank, tax office, is_head) is left unset: the persistence
	// default fills is_head='NO', and SSO supplies the real values at first sign-in.
	user := models.User{
		Name:         name,
		Email:        email,
		IRNumber:     strings.TrimSpace(in.IRNumber),
		Unit:         strings.TrimSpace(in.Unit),
		IsSuperAdmin: in.IsSuperAdmin,
		CreatedBy:    in.ActorID,
	}

	saved, err := uc.Manager.Add(ctx, user)
	if err != nil {
		return Output{}, err
	}
	return Output{User: saved}, nil
}
