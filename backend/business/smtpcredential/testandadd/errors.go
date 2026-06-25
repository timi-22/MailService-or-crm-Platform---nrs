package testandadd

import "errors"

// Validation sentinels — their messages are byte-identical to the legacy
// service so the surfaced 422 text is unchanged. The connection-test failure and
// the save failure are returned as wrapped dynamic errors (they carry the
// underlying detail), not sentinels.
var (
	ErrSenderNameRequired = errors.New("sender_name is required")
	ErrAddressRequired    = errors.New("address (from-email) is required")
	ErrMailServerRequired = errors.New("mail_server is required")
	ErrPasswordRequired   = errors.New("smtp_password is required")
	ErrDuplicate          = errors.New("an address with that email already exists")
)
