package list

import "email-service-app/business/_cores/models"

// Input is the resolved directory filter + pagination.
type Input struct {
	Search    string
	Type      string // "" = both sources | taxpayer | consultant
	Status    string
	State     string
	TaxOffice string
	Page      int
	Limit     int
}

// Output carries the page of directory entries plus the total matching count
// across both sources.
type Output struct {
	Entries []models.DirectoryEntry
	Total   int64
	Page    int
	Limit   int
}
