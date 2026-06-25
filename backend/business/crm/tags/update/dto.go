package update

import "email-service-app/business/_cores/models"

// Input is the tag mutation payload: the target ID plus the new field values.
type Input struct {
	ID          string
	Name        string
	Color       string
	Description string
}

// Output is the updated tag.
type Output struct {
	Tag models.Tag
}
