package create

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

// Input is the new-segment payload.
type Input struct {
	OwnerID     string
	Name        string
	Description string
	Type        string
	Filter      Filter
	MemberIDs   []string
}

// Output is the persisted segment (with its generated ID/timestamps).
type Output struct {
	Segment models.Segment
}
