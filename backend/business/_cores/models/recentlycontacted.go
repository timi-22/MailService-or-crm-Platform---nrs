package models

import "time"

// RecentlyContacted is one pre-aggregated row per (initiating user, recipient
// email): the last time that user emailed that recipient and a running tally of
// how many emails they have sent them. It is a fast, denormalised view over the
// per-recipient email_logs history — the send/dispatch path upserts one row per
// recipient as it writes each email_logs row, so the aggregate and the log always
// move together. RecipientTaxID mirrors the recipient's TIN
// (params->>'2ndparam') and is nil when that recipient has no TIN on file. This
// is the pure domain twin.
type RecentlyContacted struct {
	BaseModel
	UserID string `json:"user_id"`
	// OfficeID is the initiating user's office, denormalised so the
	// office/region/national view scope filters without joining users.
	OfficeID        int       `json:"office_id"`
	RecipientEmail  string    `json:"recipient_email"`
	RecipientTaxID  *string   `json:"recipient_tax_id,omitempty"`
	LastContactedAt time.Time `json:"last_contacted_at"`
	SentCount       int       `json:"sent_count"`
}
