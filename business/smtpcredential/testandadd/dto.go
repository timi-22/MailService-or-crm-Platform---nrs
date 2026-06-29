package testandadd

import "email-service-app/business/_cores/models"

// Input is the authenticated user's id plus the submitted sender/server fields.
type Input struct {
	UserID     string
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

// Output carries the persisted credential (secrets stripped by json:"-") and the
// connection-test description.
type Output struct {
	Credential models.SmtpCredential
	TestResult string
}
