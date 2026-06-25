// Package logout is the "end session" use-case. It blacklists the current access
// token (for its remaining TTL) and clears the user's access + refresh keys, so
// in-flight requests with the old token are rejected. The frontend clears its
// own localStorage after the 200.
package logout

import (
	"context"

	"email-service-app/business/identity/_shared/contracts"
)

type UseCase struct {
	Sessions contracts.Sessions
}

func (uc UseCase) Execute(ctx context.Context, in Input) error {
	if in.UserID != "" && in.AccessToken != "" {
		uc.Sessions.Logout(ctx, in.UserID, in.AccessToken)
	}
	return nil
}
