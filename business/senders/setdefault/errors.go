package setdefault

import "errors"

// ErrSenderNotActive guards the default slot: only a server-verified, active
// Email·SMTP sender may be the default, since the HTTP-gateway channels are
// saved untested (disabled) and cannot actually send yet.
var ErrSenderNotActive = errors.New("only an active Email (SMTP) sender can be set as default")
