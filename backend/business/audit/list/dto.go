package list

import "email-service-app/business/_cores/models"

// Input is the parsed, transport-free request for the audit list.
type Input struct {
	Action string
	Actor  string
	Limit  int
	Offset int
}

// Output carries the page of audit rows back to the HTTP layer.
type Output struct {
	Logs []models.AuditLog
}
