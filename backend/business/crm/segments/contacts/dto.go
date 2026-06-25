package contacts

import "email-service-app/business/_cores/models"

// Input is the segment-expansion request: the target segment plus pagination.
type Input struct {
	SegmentID string
	Page      int
	Limit     int
}

// Output carries the page of member contacts plus the total membership count.
type Output struct {
	Contacts []models.Contact
	Total    int64
	Page     int
	Limit    int
}
