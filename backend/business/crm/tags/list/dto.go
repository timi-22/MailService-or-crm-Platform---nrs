package list

import "email-service-app/business/_cores/models"

// Input is the resolved owner scope for the tag listing (plain fields, no tags).
type Input struct {
	OwnerID string
}

// Output carries the catalogue of tags.
type Output struct {
	Tags []models.Tag
}
