package sendmessage

import "errors"

var (
	// ErrInvalidRCS — the RCS channel was selected but the payload was nil or
	// failed RCSMessage.Validate. The HTTP adapter maps it to 400 and surfaces
	// the carried reason. 400.
	ErrInvalidRCS = errors.New("invalid RCS message")
	// ErrEmptyText — the SMS channel was selected but no text body was supplied. 400.
	ErrEmptyText = errors.New("text is required")
	// ErrNoRecipients — the recipient list was empty. 400.
	ErrNoRecipients = errors.New("no recipients")
	// ErrInvalidChannel — channel was neither "sms" nor "rcs". 400.
	ErrInvalidChannel = errors.New("channel must be sms or rcs")
)
