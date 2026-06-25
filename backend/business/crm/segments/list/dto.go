package list

import "email-service-app/business/_cores/models"

// Input is the resolved owner scope for the segment listing.
type Input struct {
	OwnerID string
}

// Output carries the saved audiences.
type Output struct {
	Segments []models.Segment
}
