package get

import "email-service-app/business/_cores/models"

// Input is the parsed request for a single campaign fetch.
type Input struct {
	ID string
}

// Output carries the resolved campaign.
type Output struct {
	Campaign models.Campaign
}
