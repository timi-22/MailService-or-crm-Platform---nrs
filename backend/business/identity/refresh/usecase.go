// Package refresh is the "rotate tokens" use-case. It verifies the refresh
// token's signature, confirms it still matches what Redis holds (i.e. it was not
// already rotated away), loads fresh user details, blacklists the old access
// token, and issues a new pair. Tokens go in the JSON body — never cookies.
package refresh

import (
	"context"

	"email-service-app/business/identity/_shared/contracts"
)

type UseCase struct {
	Users    contracts.UserRepo
	Sessions contracts.Sessions
}

func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	// Verify signature + expiry.
	userID, err := uc.Sessions.VerifyRefresh(in.RefreshToken)
	if err != nil {
		return Output{}, ErrInvalidRefresh
	}

	// Confirm it matches what Redis has (not rotated away).
	if !uc.Sessions.MatchRefresh(ctx, userID, in.RefreshToken) {
		return Output{}, ErrNotRecognised
	}

	// Load fresh user details (must still be active).
	user, err := uc.Users.FindByID(ctx, userID)
	if err != nil {
		return Output{}, ErrUserGone
	}

	// Blacklist the old access token, then mint a replacement pair.
	uc.Sessions.RotateAccess(ctx, userID)
	access, refresh, expiresAt, err := uc.Sessions.Issue(ctx, user)
	if err != nil {
		return Output{}, err
	}
	return Output{Access: access, Refresh: refresh, ExpiresAt: expiresAt}, nil
}
