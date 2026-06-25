package list

import "email-service-app/business/_cores/models"

// Input is the parsed request for the campaign list.
type Input struct {
	UserID string
	Page   int
	Limit  int
}

// Output carries one page of campaigns plus the total for pagination metadata. A
// nil slice serialises as JSON null — byte-identical to the legacy list when a
// user has no campaigns.
type Output struct {
	Campaigns []models.Campaign
	Total     int64
}
