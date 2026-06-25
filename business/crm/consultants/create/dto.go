package create

import "email-service-app/business/_cores/models"

// Input is the new-consultant payload plus the acting staff member's identity.
type Input struct {
	OwnerID   string
	FullName  string
	Email     string
	Phone     string
	TIN       string
	Firm      string
	Title     string
	TaxOffice string
	State     string
	Address   string
	Status    string
	Summary   string

	ActorID  string
	ActorTag string
}

// Output is the persisted consultant (with its generated ID/timestamps).
type Output struct {
	Consultant models.Consultant
}
