package bytag

import (
	"email-service-app/business/pastcampaigns/_shared/contracts"
)

// Input is the tag drill-down request: the selected tag and the page window.
type Input struct {
	Tag   string
	Page  int
	Limit int
}

// Output is one page of the tag's campaigns plus the total count.
type Output struct {
	Campaigns []contracts.CampaignSummary
	Total     int64
}
