package accountdelete

import "errors"

// ErrBadConfirmation — the typed statement did not begin with the required
// prefix (or had nothing after it). The transport maps this to a 400 with the
// exact guidance message.
var ErrBadConfirmation = errors.New("invalid confirmation statement")
