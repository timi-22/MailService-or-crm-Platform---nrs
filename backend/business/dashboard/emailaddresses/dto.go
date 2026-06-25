package emailaddresses

import "email-service-app/business/_cores/models"

// Input is the parsed request for the top-senders widget. UserID + IsSuperAdmin
// come from the authenticated identity; Limit is the clamped row cap.
type Input struct {
	UserID       string
	IsSuperAdmin bool
	Limit        int
}

// Output carries the top senders (a user's own, or the global ranking for a
// superadmin). A nil slice serialises as JSON null — byte-identical to the
// legacy widget when a user has no credentials.
type Output struct {
	Addresses []models.SmtpCredential
}
