// Package accountdelete is the "delete my account" use-case. It is a soft delete:
// the typed confirmation must begin with the exact required prefix, then the row
// is flagged deleted (the confirmation stored for audit), the user:deleted Redis
// flag is set, and the current access token is blacklisted so the session ends.
package accountdelete

import (
	"context"
	"strings"

	"email-service-app/business/identity/_shared/contracts"
)

// confirmationPrefix is the exact opening the typed statement must have; the IR
// number follows it.
const confirmationPrefix = "YES, DELETE MY ACCOUNT. IR NO. IS "

type UseCase struct {
	Users    contracts.UserRepo
	Sessions contracts.Sessions
}

func (uc UseCase) Execute(ctx context.Context, in Input) error {
	if !strings.HasPrefix(in.Confirmation, confirmationPrefix) || len(in.Confirmation) <= len(confirmationPrefix) {
		return ErrBadConfirmation
	}

	// Soft-delete in DB — stores the typed confirmation string for audit.
	if err := uc.Users.SoftDelete(ctx, in.UserID, in.Confirmation); err != nil {
		return err
	}

	// Set the Redis deleted flag (auth middleware blocks further requests) and
	// blacklist the current access token so this session ends immediately.
	uc.Sessions.MarkDeleted(ctx, in.UserID, in.AccessToken)
	return nil
}
