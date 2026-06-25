package create

import "errors"

var (
	// ErrMissingFields — name, subject or body was blank after trimming. 400.
	ErrMissingFields = errors.New("name, subject and body are required")
	// ErrInvalidScope — scope was neither "personal" nor "system". 400.
	ErrInvalidScope = errors.New("scope must be personal or system")
	// ErrSystemForbidden — a non-super-admin asked for a system template. 403.
	ErrSystemForbidden = errors.New("only super admins can create system templates")
	// ErrLimitReached — the global user-template cap (TEMPLATE_USER_LIMIT) is
	// full; no further personal templates may be created until some are deleted. 409.
	ErrLimitReached = errors.New("user template limit reached")
	// ErrInvalidRCS — the rcs channel was selected but the RCS body was nil or
	// failed RCSMessage.Validate. The HTTP adapter maps it to 400. 400.
	ErrInvalidRCS = errors.New("invalid RCS message")
)
