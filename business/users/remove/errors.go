package remove

import "errors"

// ErrCannotRemoveSelf blocks an admin from deleting their own account through the
// management screen — a deliberate guard against locking yourself out mid-session.
var ErrCannotRemoveSelf = errors.New("you cannot remove your own account")
