package add

import "errors"

var (
	// ErrUseTestAndAdd rejects an Email·SMTP submission here: those senders are
	// created through the smtpcredential test-and-add path, which verifies the
	// server before persisting. Only the HTTP-gateway channels register through this
	// slice.
	ErrUseTestAndAdd = errors.New("Email (SMTP) senders must be added through the test-and-add flow")

	ErrAddressRequired     = errors.New("address is required")
	ErrDisplayNameRequired = errors.New("display_name is required")
)
