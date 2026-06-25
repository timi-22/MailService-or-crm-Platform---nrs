package create

import "email-service-app/business/_cores/models"

// Input is the new-contact payload plus the acting staff member's identity.
type Input struct {
	OwnerID          string
	FullName         string
	Email            string
	Phone            string
	TIN              string
	Company          string
	Title            string
	TaxOffice        string
	State            string
	Address          string
	ContactType      string
	Status           string
	PreferredChannel string
	Tags             []string
	Summary          string

	ActorID  string
	ActorTag string
}

// Output is the persisted contact (with its generated ID/timestamps).
type Output struct {
	Contact models.Contact
}
