package list

import "email-service-app/business/_cores/models"

// Input is the parsed request for the senders directory list. Channel/Provider
// are the optional filters selecting one transport's picker (email/smtp,
// email/mailgun, sms, rcs).
type Input struct {
	Channel  string
	Provider string
}

// Output carries the directory rows, default-first then most-used.
type Output struct {
	Senders []models.Sender
}
