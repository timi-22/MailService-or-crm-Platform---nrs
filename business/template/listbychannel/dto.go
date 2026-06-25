package listbychannel

import "email-service-app/business/_cores/models"

// Input is the by-channel list request boundary — plain fields, no JSON tags.
// The HTTP transport resolves the ?scope / ?channel query params into this struct.
// Custom templates are shared org-wide, so listing is no longer user-scoped.
type Input struct {
	Scope   string
	Channel string
}

// Output is the list result, filtered to a single channel. Templates is nil (not
// an empty slice) when no rows match.
type Output struct {
	Templates []models.EmailTemplate
}
