package logs

import "email-service-app/business/_cores/models"

// Input is the parsed request for the past-emails log table. Scope is the
// caller's reachable-office set (from the auth claims), so the page lists the
// office's sends within coverage rather than just the caller's own.
type Input struct {
	Scope models.OfficeScope
	Page  int
	Limit int
}

// Output carries one page of raw logs plus the total row count; the HTTP layer
// reshapes each row into the frontend's mock-compatible form.
type Output struct {
	Logs  []models.EmailLog
	Total int64
}
