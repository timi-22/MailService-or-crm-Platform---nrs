package refresh

import "errors"

// These messages are surfaced verbatim as the 401 body message (the transport
// returns err.Error()), so they are kept byte-identical to the original service.
var (
	ErrInvalidRefresh = errors.New("invalid refresh token")
	ErrNotRecognised  = errors.New("refresh token not recognised. Please sign in again")
	ErrUserGone       = errors.New("user not found or account deleted")
)
