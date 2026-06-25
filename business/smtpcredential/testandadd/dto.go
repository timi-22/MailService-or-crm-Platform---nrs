package testandadd

import "email-service-app/business/_cores/models"

// Input is the authenticated user's id plus the submitted sender/server fields.
type Input struct {
	UserID string
	// OfficeID is the creating actor's own office, stamped onto the credential so
	// the coverage-scoped sender list ("my office's senders") can filter by office.
	// Filled by the transport from the auth claims; 0 when none.
	OfficeID   int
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
