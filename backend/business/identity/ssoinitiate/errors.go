package ssoinitiate

import "errors"

// ErrInitFailed — PKCE generation or state storage failed. The transport maps
// this to a redirect to /login?error=sso_init_failed.
var ErrInitFailed = errors.New("sso initiation failed")
