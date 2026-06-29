package metrics

import "time"

// Input is the parsed request for the dashboard summary view — just the
// authenticated user. The summary is all-time (no look-back window): the
// date-range toggle was removed in favour of lifetime totals.
type Input struct {
	UserID string
}

// Output is the campaign-framed dashboard payload behind GET /api/v1/dashboard/metrics:
// { headline, top_campaigns, recent_activity }. Framed around campaigns, not raw email
// plumbing — the headline leads with the campaign tally and send/deliver/click figures,
// then the two campaign-centric lists.
type Output struct {
	Headline     Headline       `json:"headline"`
	TopCampaigns []TopCampaign  `json:"top_campaigns"`
	Recent       []ActivityItem `json:"recent_activity"`
}

// Headline is the all-time campaign-framed summary: how many campaigns the user has run,
// the send/deliver/click volume across them, and the SMS send volume. DeliveryRate and
// ClickRate are two-decimal percentages over Sent (the common denominator), so the FE can
// read "of everything sent, X% delivered and Y% clicked".
type Headline struct {
	Campaigns    int     `json:"campaigns"`
	Sent         int     `json:"sent"`
	Delivered    int     `json:"delivered"`
	Clicked      int     `json:"clicked"`
	SMSSent      int     `json:"sms_sent"`
	DeliveryRate float64 `json:"delivery_rate"`
	ClickRate    float64 `json:"click_rate"`
}

// TopCampaign is one row of the "top campaigns by deliverability" list: a campaign plus
// its sent/delivered counts and the derived delivery rate it was ranked on.
type TopCampaign struct {
	ID           string  `json:"id"`
	Tag          string  `json:"campaign_tag"`
	Subject      string  `json:"subject"`
	Channel      string  `json:"channel"`
	Sent         int     `json:"sent"`
	Delivered    int     `json:"delivered"`
	DeliveryRate float64 `json:"delivery_rate"`
}

// ActivityItem is one row of the "recent activity" feed: a recently created campaign with
// its progress (sent_count / total) and lifecycle status.
type ActivityItem struct {
	ID        string    `json:"id"`
	Tag       string    `json:"campaign_tag"`
	Subject   string    `json:"subject"`
	Channel   string    `json:"channel"`
	Status    string    `json:"status"`
	SentCount int       `json:"sent_count"`
	Total     int       `json:"total"`
	CreatedAt time.Time `json:"created_at"`
}
