package update

import "email-service-app/business/_cores/models"

// Input is the partial contact update. Pointer fields are nil when the caller
// omitted the key, so only supplied fields overwrite the stored record.
type Input struct {
	ID string

	OwnerID          *string
	FullName         *string
	Email            *string
	Phone            *string
	TIN              *string
	Company          *string
	Title            *string
	TaxOffice        *string
	State            *string
	Address          *string
	ContactType      *string
	Status           *string
	PreferredChannel *string
	Tags             *[]string
	Summary          *string

	ActorID  string
	ActorTag string
}

// Output is the updated contact.
type Output struct {
	Contact models.Contact
}
