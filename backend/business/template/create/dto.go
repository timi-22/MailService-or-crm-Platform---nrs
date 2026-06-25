package create

import "email-service-app/business/_cores/models"

// Input carries the create request plus the authenticated actor's identity
// (resolved by the transport from the auth locals).
type Input struct {
	Name    string
	Subject string
	Body    string
	Scope   string
	// Channel selects the template medium. Blank defaults to "email" so existing
	// callers are unaffected. "sms" uses Body as the text (subject optional);
	// "rcs" carries the typed payload in RCSBody (subject/body optional).
	Channel      string
	RCSBody      *models.RCSMessage
	Tags         []string
	UserID       string
	UserName     string
	IsSuperAdmin bool
}

type Output struct {
	Template models.EmailTemplate
}
