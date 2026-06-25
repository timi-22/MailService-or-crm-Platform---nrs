package list

import "email-service-app/business/_cores/models"

// Input is the resolved consultant filter + pagination.
type Input struct {
	OwnerID   string
	Search    string
	Status    string
	State     string
	TaxOffice string
	Page      int
	Limit     int
}

// Output carries the page of consultants plus the total matching count.
type Output struct {
	Consultants []models.Consultant
	Total       int64
	Page        int
	Limit       int
}
