package update

import "errors"

var (
	// ErrNotFound — no template matched the id. 404.
	ErrNotFound = errors.New("template not found")
	// ErrForbiddenEdit — a non-super-admin tried to edit a system template. 403.
	ErrForbiddenEdit = errors.New("only super admins can edit system templates")
	// ErrForbiddenSystemScope — a non-super-admin tried to set system scope. 403.
	ErrForbiddenSystemScope = errors.New("only super admins can set system scope")
)
