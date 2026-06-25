package create

import "errors"

var (
	// ErrMissingFields — name, subject or body was blank after trimming. 400.
	ErrMissingFields = errors.New("name, subject and body are required")
	// ErrInvalidScope — scope was neither "custom" nor "system". 400.
	ErrInvalidScope = errors.New("scope must be custom or system")
	// ErrSystemForbidden — a non-super-admin asked for a system template. 403.
	ErrSystemForbidden = errors.New("only super admins can create system templates")
	// ErrLimitReached — the global cap on shared custom templates
	// (TEMPLATE_USER_LIMIT, default 300) is full; the caller must delete one
	// before adding another. 409.
	ErrLimitReached = errors.New("template limit reached — please delete one before adding another")
	// ErrInvalidRCS — the rcs channel was selected but the RCS body was nil or
	// failed RCSMessage.Validate. The HTTP adapter maps it to 400. 400.
	ErrInvalidRCS = errors.New("invalid RCS message")
)
