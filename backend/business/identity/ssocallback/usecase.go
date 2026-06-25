// Package ssocallback is the "complete SSO login" use-case. It validates the
// one-time state, exchanges the auth code for a WSO2 access token, fetches the
// caller's identity, finds the pre-invited user (no auto-creation), and issues
// our own JWT pair. In development mode a dev_code_* bypasses WSO2 and signs in
// as the first seeded user. The transport turns the result into the
// /login?token=…&refresh=…&… redirect the frontend consumes.
package ssocallback

import (
	"context"
	"strings"

	domain "email-service-app/business/_cores/models"
	"email-service-app/business/identity/_shared/contracts"
)

type UseCase struct {
	Users    contracts.UserRepo
	SSO      contracts.SSO
	Sessions contracts.Sessions
	// DevMode is injected at wiring time from cfg.App.Mode == "development".
	DevMode bool
}

func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	// Retrieve and immediately delete the verifier (one-time use).
	verifier, ok := uc.Sessions.ConsumeState(ctx, in.State)
	if !ok {
		return Output{}, ErrInvalidState
	}

	// ── Dev-mode bypass — skip WSO2, sign in as the first seeded user ──────
	if uc.DevMode && strings.HasPrefix(in.Code, "dev_code_") {
		user, err := uc.Users.FindFirst(ctx)
		if err != nil {
			return Output{}, ErrNoSeededUser
		}
		return uc.issue(ctx, user)
	}

	// Exchange the auth code for a WSO2 access token.
	accessToken, err := uc.SSO.ExchangeCode(ctx, in.Code, verifier)
	if err != nil {
		return Output{}, ErrCodeExchange
	}

	// Fetch the caller's identity from WSO2.
	ident, err := uc.SSO.GetUserInfo(ctx, accessToken)
	if err != nil || ident.Email == "" {
		return Output{}, ErrUserInfo
	}

	// Find the user in our DB — must be pre-invited, no auto-creation.
	user, err := uc.Users.FindByEmail(ctx, ident.Email)
	if err != nil {
		return Output{}, ErrUserNotFound
	}

	return uc.issue(ctx, user)
}

// issue mints our JWT pair for the resolved user.
func (uc UseCase) issue(ctx context.Context, user domain.User) (Output, error) {
	access, refresh, expiresAt, err := uc.Sessions.Issue(ctx, user)
	if err != nil {
		return Output{}, ErrTokenIssue
	}
	return Output{User: user, Access: access, Refresh: refresh, ExpiresAt: expiresAt}, nil
}
