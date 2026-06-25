package messages

import "email-service-app/business/_cores/models"

// Input is the message-log list request boundary — plain fields, no JSON tags.
// The HTTP transport resolves the ?campaign_id, ?page and ?limit query params
// into this struct.
type Input struct {
	CampaignID string
	Page       int
	Limit      int
}

// Output is one page of a campaign's SMS/RCS message logs plus the grand total
// (for pagination metadata).
type Output struct {
	Logs  []models.MessageLog
	Total int64
}
