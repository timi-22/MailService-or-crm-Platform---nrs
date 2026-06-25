package list

import "email-service-app/business/_cores/models"

// Input is the list use-case's request boundary — plain fields, no JSON tags
// and no fiber. The HTTP transport resolves the ?scope query into this struct.
// Custom templates are shared org-wide, so listing is no longer user-scoped.
type Input struct {
	Scope string
}

// Output is the list result. Templates is nil (not an empty slice) when no rows
// match — the transport serializes that as the original did.
type Output struct {
	Templates []models.EmailTemplate
}
