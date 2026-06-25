package models

import "time"

// MessageLog is the SMS/RCS sibling of EmailLog: one row per individual non-email
// message sent. Email keeps its own richer, SMTP-shaped EmailLog (unchanged); the
// two share the Campaign parent (which now carries a Channel) so a "bulk send" of
// any channel is one campaign, while the per-recipient delivery record lives in
// the table that fits that channel's semantics. Phone numbers — not addresses —
// are the recipient key here, and there is no subject/HTML.
type MessageLog struct {
	BaseModel
	CampaignID string `json:"campaign_id"`
	UserID     string `json:"user_id"`
	// OfficeID is the sending user's office at send time, denormalised so the
	// office/region/national view scope filters without joining users.
	OfficeID    int    `json:"office_id"`
	Channel     string `json:"channel"`      // sms | rcs
	Provider    string `json:"provider"`     // sms_http | rcs_http
	ToAddress   string `json:"to_address"`   // E.164 phone / MSISDN
	Sender      string `json:"sender"`       // sender id / short code / agent id
	ContentType string `json:"content_type"` // sms: "text"; rcs: text|rich_card|carousel
	Preview     string `json:"preview"`      // rendered text (sms) or summary (rcs)

	Status            string     `json:"status"` // queued|sent|delivered|read|failed|undelivered
	ProviderMessageID string     `json:"provider_message_id"`
	Segments          int        `json:"segments"` // sms part count (rcs: 1)
	SentAt            *time.Time `json:"sent_at"`
	DeliveredAt       *time.Time `json:"delivered_at"`
	ReadAt            *time.Time `json:"read_at"`
	Failed            bool       `json:"failed"`
	ErrorReason       string     `json:"error_reason"`
}
