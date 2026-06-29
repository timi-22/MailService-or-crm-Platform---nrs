package add

import "email-service-app/business/_cores/models"

// Input is the admin's submission for registering a NON-SMTP sender. Email·SMTP
// senders are not created here — they own the smtpcredential test-and-add path,
// which probes the server before persisting. UserID comes from the auth claims.
type Input struct {
	UserID      string
	Channel     string
	Provider    string
	Address     string
	DisplayName string
	ReplyTo     string
}

// Output carries the saved (inactive) sender plus the admin-facing warning that
// the channel is not yet usable.
type Output struct {
	Sender  models.Sender
	Warning string
}
