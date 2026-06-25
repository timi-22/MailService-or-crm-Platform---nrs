package create

import "email-service-app/business/_cores/models"

// Input is the parsed "raise a ticket" request. Identity (creator IR/name) is
// resolved at the HTTP boundary and passed in, keeping the use-case pure.
type Input struct {
	ContactID    string
	ContactName  string
	ContactEmail string
	ContactPhone string
	TIN          string
	TaxOffice    string

	Subject     string
	Description string
	Category    string
	Priority    string
	Channel     string

	// Identity of the raiser, lifted from the JWT by the handler.
	CreatedBy     string
	CreatedByName string
}

// Output carries the freshly persisted ticket aggregate.
type Output struct {
	Ticket models.Ticket
}
