package update

import "email-service-app/business/_cores/models"

// Input carries the authenticated user's id, the target credential id, and the
// (all-optional) fields to change. A blank Password means "keep the existing
// stored password".
type Input struct {
	UserID     string
	CredID     string
	SenderName string
	Address    string
	ReplyTo    string
	MailServer string
	Port       int
	TLSMode    string
	Username   string
	Password   string
	IsDefault  bool
}

// Output carries the saved credential, the connection-test description (empty
// when no re-test was needed), and whether the password was changed.
type Output struct {
	Credential      models.SmtpCredential
	TestResult      string
	PasswordChanged bool
}
