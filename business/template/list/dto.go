package list

import "email-service-app/business/_cores/models"

// Input is the list use-case's request boundary — plain fields, no JSON tags
// and no fiber. The HTTP transport resolves the caller's user id (from the auth
// locals) and the ?scope query into this struct.
type Input struct {
	UserID string
	Scope  string
}

// Output is the list result. Templates is nil (not an empty slice) when no rows
// match — the transport serializes that as the original did.
type Output struct {
	Templates []models.EmailTemplate
}
