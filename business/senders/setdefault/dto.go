package setdefault

import "email-service-app/business/_cores/models"

// Input identifies the sender to promote and the optional reply-to to set with it.
// A blank ReplyTo leaves the existing reply-to untouched.
type Input struct {
	SenderID string
	ReplyTo  string
}

// Output carries the freshly-promoted default sender.
type Output struct {
	Sender models.Sender
}
