package create

import "email-service-app/business/_cores/models"

// Input is the new-tag payload (plain fields, no tags).
type Input struct {
	OwnerID     string
	Name        string
	Color       string
	Description string
}

// Output is the persisted tag (with its generated ID/timestamps).
type Output struct {
	Tag models.Tag
}
