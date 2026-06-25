package list

import "email-service-app/business/_cores/models"

// Input identifies the contact whose notes to list.
type Input struct {
	ContactID string
}

// Output carries the contact's notes.
type Output struct {
	Notes []models.Note
}
