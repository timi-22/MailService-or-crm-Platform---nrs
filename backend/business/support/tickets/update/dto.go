package update

import "email-service-app/business/_cores/models"

// Input is the parsed "edit a ticket" request. Every mutable field is a pointer
// so the use-case applies ONLY the keys actually present in the request body —
// a nil pointer means "leave unchanged". Identity (the actor's IR number) is
// resolved at the HTTP boundary and passed in, keeping the use-case pure.
type Input struct {
	ID string

	Status          *string
	Priority        *string
	Category        *string
	AssignedTo      *string
	AssignedToName  *string
	ResolutionNotes *string
	Rating          *int

	// Identity of the actor performing the edit, lifted from the JWT.
	ActorID   string
	ActorName string
}

// Output carries the updated ticket aggregate.
type Output struct {
	Ticket models.Ticket
}
