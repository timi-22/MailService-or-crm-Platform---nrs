package list

import (
	"time"

	"email-service-app/business/_cores/models"
)

// Input is the parsed, transport-free request for the audit list. BeforeAt/BeforeID
// are the decoded keyset cursor (zero = first page); the HTTP layer owns encoding.
type Input struct {
	Action   string
	Actor    string
	Limit    int
	BeforeAt time.Time
	BeforeID string
}

// Output carries the page of audit rows back to the HTTP layer.
type Output struct {
	Logs []models.AuditLog
}
