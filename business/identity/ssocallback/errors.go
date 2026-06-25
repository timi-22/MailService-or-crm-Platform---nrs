package ssocallback

import "errors"

// Each error maps to a /login?error=<code> redirect the frontend understands.
var (
	// ErrInvalidState — state missing/expired in Redis. → invalid_state
	ErrInvalidState = errors.New("invalid or expired state")
	// ErrNoSeededUser — dev-mode bypass found no user in the DB. → no_seeded_user
	ErrNoSeededUser = errors.New("no seeded user")
	// ErrCodeExchange — WSO2 token exchange failed. → code_exchange_failed
	ErrCodeExchange = errors.New("code exchange failed")
	// ErrUserInfo — userinfo fetch failed or returned no email. → userinfo_failed
	ErrUserInfo = errors.New("userinfo fetch failed")
	// ErrUserNotFound — no pre-invited account for the SSO email. → user_not_found
	ErrUserNotFound = errors.New("user not found")
	// ErrTokenIssue — JWT issuance failed. → token_issue_failed
	ErrTokenIssue = errors.New("token issuance failed")
)
