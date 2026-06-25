// Package invite is the "invite a user" use-case. A brand-new email creates a
// user (only a super admin may grant super admin); an email that already exists
// is a 409 unless it is a soft-deleted row, in which case it is reactivated and
// its Redis deleted-flag cleared. Invited users can then sign in via SSO.
package invite

import (
	"context"
	"strings"

	domain "email-service-app/business/_cores/models"
	"email-service-app/business/identity/_shared/contracts"
)

type UseCase struct {
	Users    contracts.UserRepo
	Sessions contracts.Sessions
}

func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))

	// Existing row (including soft-deleted) — reactivate or reject.
	if existing, err := uc.Users.FindByEmailIncludingDeleted(ctx, email); err == nil {
		if !existing.DeletedAccount {
			return Output{}, ErrAlreadyExists
		}
		if err := uc.Users.Reactivate(ctx, existing.ID); err != nil {
			return Output{}, ErrReactivateFailed
		}
		// Clear the deleted flag from Redis so the middleware stops blocking them.
		uc.Sessions.ClearDeleted(ctx, existing.ID)
		return Output{Reactivated: true, Email: email}, nil
	}

	// New user — only super admins can grant super admin.
	grantSuperAdmin := in.IsSuperAdmin && in.ActorIsSuperAdmin
	isHead := in.IsHead
	if isHead == "" {
		isHead = "NO"
	}

	newUser := domain.User{
		Name:         strings.ToUpper(strings.TrimSpace(in.Name)),
		Email:        email,
		Rank:         in.Rank,
		IsHead:       strings.ToUpper(isHead),
		Unit:         in.Unit,
		TaxOffice:    in.TaxOffice,
		IsSuperAdmin: grantSuperAdmin,
		CreatedBy:    in.ActorID,
	}
	if err := uc.Users.Create(ctx, &newUser); err != nil {
		if strings.Contains(err.Error(), "unique") || strings.Contains(err.Error(), "duplicate") {
			return Output{}, ErrAlreadyExists
		}
		return Output{}, ErrCreateFailed
	}

	return Output{Reactivated: false, Email: email, User: newUser}, nil
}
