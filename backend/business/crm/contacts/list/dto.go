package list

import "email-service-app/business/_cores/models"

// Input is the resolved contact filter + pagination (plain fields, no tags).
type Input struct {
	OwnerID     string
	Search      string
	Status      string
	ContactType string
	State       string
	TaxOffice   string
	Channel     string
	Tags        []string
	Page        int
	Limit       int
}

// Output carries the page of contacts plus the total matching count.
type Output struct {
	Contacts []models.Contact
	Total    int64
	Page     int
	Limit    int
}
