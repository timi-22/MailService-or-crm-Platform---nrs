package get

import "email-service-app/business/_cores/models"

// Input is the target segment ID to load.
type Input struct {
	ID string
}

// Output is the loaded segment.
type Output struct {
	Segment models.Segment
}
