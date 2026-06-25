package create

import "email-service-app/business/_cores/models"

// Input is the new-note payload plus the authoring staff member's identity.
type Input struct {
	ContactID string
	Body      string
	Pinned    bool

	AuthorID  string
	AuthorTag string
}

// Output is the persisted note.
type Output struct {
	Note models.Note
}
