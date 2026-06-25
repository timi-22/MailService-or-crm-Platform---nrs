package grouped

import "email-service-app/business/_cores/models"

// Input is the parsed request for the subject-grouped past-emails view. Scope is
// the caller's reachable-office set, so the grouping spans the office's sends
// within coverage.
type Input struct {
	Scope models.OfficeScope
}

// Output carries the groups in first-seen subject order.
type Output struct {
	Groups []LogGroup
}

// LogGroup bundles every log sharing one subject — the legacy shape verbatim.
type LogGroup struct {
	Subject     string            `json:"subject"`
	FromAddress string            `json:"from_address"`
	Sent        int               `json:"sent"`
	Delivered   int               `json:"delivered"`
	Logs        []models.EmailLog `json:"logs"`
}
