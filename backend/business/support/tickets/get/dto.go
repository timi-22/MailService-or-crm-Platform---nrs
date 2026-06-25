package get

import "email-service-app/business/_cores/models"

// Input identifies the ticket to load.
type Input struct {
	ID string
}

// Output carries the resolved ticket aggregate.
type Output struct {
	Ticket models.Ticket
}
