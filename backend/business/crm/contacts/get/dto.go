package get

import "email-service-app/business/_cores/models"

// Input identifies the contact to load.
type Input struct {
	ID string
}

// Output carries the loaded contact.
type Output struct {
	Contact models.Contact
}
