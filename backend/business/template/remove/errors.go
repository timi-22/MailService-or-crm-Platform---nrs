package remove

import "errors"

var (
	// ErrNotFound — no template matched the id. 404.
	ErrNotFound = errors.New("template not found")
	// ErrForbidden — a delete was attempted on a protected system template. 403.
	ErrForbidden = errors.New("system templates cannot be deleted")
)
