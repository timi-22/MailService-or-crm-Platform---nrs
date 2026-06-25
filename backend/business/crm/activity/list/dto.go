package list

import "email-service-app/business/_cores/models"

// Input identifies the contact and caps how many events to return.
type Input struct {
	ContactID string
	Limit     int
}

// Output carries the contact's timeline events.
type Output struct {
	Activities []models.Activity
}
