package get

import "errors"

// ErrNotFound — no credential matched the id (or the read failed); the adapter
// maps it to 404. ErrNotAuthorised — the credential belongs to another user;
// mapped to 403. Messages match the legacy service strings.
var (
	ErrNotFound      = errors.New("credential not found")
	ErrNotAuthorised = errors.New("not authorised")
)
