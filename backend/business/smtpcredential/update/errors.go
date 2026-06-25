package update

import "errors"

// ErrNotFound — the credential does not exist (mapped to 404).
// ErrNotAuthorisedEdit — the credential belongs to another user (mapped to 403).
// A failed re-test or save is returned as a wrapped dynamic error (mapped to
// 422). Messages match the legacy service strings.
var (
	ErrNotFound          = errors.New("credential not found")
	ErrNotAuthorisedEdit = errors.New("not authorised to edit this credential")
)
