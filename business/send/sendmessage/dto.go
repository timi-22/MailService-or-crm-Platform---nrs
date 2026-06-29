package sendmessage

import "email-service-app/business/_cores/models"

// Input is the SMS/RCS dispatch request boundary — plain fields, no JSON tags
// and no fiber. The HTTP transport resolves the caller's user id (from the auth
// locals) and the request body into this struct. For SMS the plain Text is the
// message body; for RCS the typed RCS payload carries the structured content.
type Input struct {
	UserID string
	// Tag is the free-text campaign tag/title (wizard step 1); stamped on the campaign
	// and every message_logs row so Past Campaigns can group/search by it.
	Tag         string
	Channel     string // sms | rcs
	Provider    string // sms_http | rcs_http (defaulted from channel when blank)
	Sender      string // sender id / short code / agent id
	ContentType string
	Text        string
	RCS         *models.RCSMessage
	Recipients  []Recipient
	JobID       string
}

// Recipient is one row of the SMS/RCS audience: the E.164 phone (recipient key)
// plus its serial_number, denormalised onto message_logs so Past Campaigns can
// search by recipient serial without a join.
type Recipient struct {
	Phone  string `json:"phone"`         // E.164 phone / MSISDN
	Serial string `json:"serial_number"` // recipient serial (Past Campaigns search)
}

// Output mirrors the email dispatch result: the job id, the recipient total, the
// SSE URL the caller connects to for real-time progress, and the persisted
// campaign id (so the caller can read back that batch's per-recipient message
// logs via GET /api/v1/messages?campaign_id=).
type Output struct {
	JobID      string
	Total      int
	SSEURL     string
	CampaignID string
}
