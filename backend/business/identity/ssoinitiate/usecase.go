// Package ssoinitiate is the "begin SSO login" use-case. It generates a PKCE
// pair + state, stores the verifier under the state (one-time, 5-minute TTL via
// the Sessions port), and returns the WSO2 authorisation URL for the transport
// to redirect to. In development mode it skips WSO2 entirely: it stores a dummy
// verifier and returns a redirect straight to our own callback, which then signs
// in as the first seeded user.
package ssoinitiate

import (
	"context"
	"fmt"
	"time"

	"email-service-app/business/identity/_shared/contracts"
)

type UseCase struct {
	SSO      contracts.SSO
	Sessions contracts.Sessions
	// DevMode is injected at wiring time from cfg.App.Mode == "development" so the
	// use-case never reads infrastructure config itself.
	DevMode bool
}

// Execute returns the URL the browser should be redirected to.
func (uc UseCase) Execute(ctx context.Context) (Output, error) {
	// ── Dev-mode bypass — no WSO2 needed ──────────────────────────────────
	if uc.DevMode {
		state := fmt.Sprintf("dev_state_%d", time.Now().UnixNano())
		_ = uc.Sessions.SaveState(ctx, state, "dev_verifier")
		return Output{RedirectURL: fmt.Sprintf(
			"/api/v1/auth/sso/callback?code=dev_code_%d&state=%s",
			time.Now().UnixMilli(), state,
		)}, nil
	}

	verifier, challenge, err := uc.SSO.GeneratePKCE()
	if err != nil {
		return Output{}, ErrInitFailed
	}

	state := uc.SSO.GenerateState()
	if err := uc.Sessions.SaveState(ctx, state, verifier); err != nil {
		return Output{}, ErrInitFailed
	}

	return Output{RedirectURL: uc.SSO.BuildAuthURL(state, challenge)}, nil
}
