package summary

import "email-service-app/business/_cores/models"

// Input is the parsed request for the past-emails summary counts. Scope is the
// caller's reachable-office set, so the tally spans the office's sends within
// coverage.
type Input struct {
	Scope models.OfficeScope
}

// Output carries the outcome tally keyed by status (sent, delivered, bounced,
// failed, viewed, clicked).
type Output struct {
	Summary map[string]int
}
