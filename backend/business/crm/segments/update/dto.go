package update

import "email-service-app/business/_cores/models"

// Filter is the resolved dynamic-segment query (plain fields, no tags).
type Filter struct {
	Tags        []string
	State       string
	TaxOffice   string
	ContactType string
	Status      string
	Channel     string
	Search      string
}

// Input is the segment mutation payload: the target ID plus the new field values.
type Input struct {
	ID          string
	Name        string
	Description string
	Type        string
	Filter      Filter
	MemberIDs   []string
}

// Output is the updated segment.
type Output struct {
	Segment models.Segment
}
