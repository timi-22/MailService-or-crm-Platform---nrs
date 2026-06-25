package sendmessage

import "email-service-app/business/_cores/models"

// Input is the SMS/RCS dispatch request boundary — plain fields, no JSON tags
// and no fiber. The HTTP transport resolves the caller's user id (from the auth
// locals) and the request body into this struct. For SMS the plain Text is the
// message body; for RCS the typed RCS payload carries the structured content.
type Input struct {
	UserID string
	// OfficeID is the sending actor's own office, stamped onto the campaign and
	// every message_logs row so the coverage-scoped message view can filter by
	// office. Filled by the transport from the auth claims; 0 when none.
	OfficeID    int
	Channel     string // sms | rcs
	Provider    string // sms_http | rcs_http (defaulted from channel when blank)
	Sender      string // sender id / short code / agent id
	ContentType string
	Text        string
	RCS         *models.RCSMessage
	Recipients  []string // E.164 phone numbers / MSISDNs
	JobID       string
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
