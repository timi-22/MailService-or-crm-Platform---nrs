package detail

import "email-service-app/business/pastcampaigns/_shared/contracts"

// Input addresses one log row: Channel selects the source table (email_logs vs
// message_logs), ID is the row id within it.
type Input struct {
	Channel string
	ID      string
}

// Output is the full detail-modal projection (the message exactly as sent).
type Output struct {
	Detail contracts.Detail
}
