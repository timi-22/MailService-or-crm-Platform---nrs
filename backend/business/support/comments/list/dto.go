package list

import "email-service-app/business/_cores/models"

// Input identifies the ticket whose thread to load and whether staff-only
// internal notes should be included (taxpayer-facing view sets this false).
type Input struct {
	TicketID        string
	IncludeInternal bool
}

// Output carries the ordered comment thread.
type Output struct {
	Comments []models.TicketComment
}
