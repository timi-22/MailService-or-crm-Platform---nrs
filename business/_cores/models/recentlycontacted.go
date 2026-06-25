package models

import "time"

// RecentlyContacted is one pre-aggregated row per (recipient email, recipient TIN),
// GLOBAL across the service: the last time anyone emailed that recipient and a
// running tally of how many emails have been sent to them. TIN is part of the
// identity because one email address can belong to more than one taxpayer, so the
// same address under two different TINs is two distinct rows, not one collapsed
// aggregate; it is not keyed per user, because the list view is office-scoped, so
// two officers contacting the same recipient fold into one row. It is a fast,
// denormalised view over the email_logs history — the send/dispatch path upserts
// one row per recipient as it writes each email_logs row, so the aggregate and the
// log always move together. UserID and OfficeID are denormalised "last contacted by
// / from" the most recent toucher (used for the office view scope), not identity.
// RecipientTaxID mirrors the recipient's TIN (params->>'2ndparam') and is "" when
// that recipient has no TIN on file. This is the pure domain twin.
type RecentlyContacted struct {
	BaseModel
	// UserID / OfficeID — the most recent toucher's id and office, denormalised
	// ("last contacted by / from") so the office/region/national view scope filters
	// without joining users; neither is part of the (email, TIN) identity.
	UserID          string    `json:"user_id"`
	OfficeID        int       `json:"office_id"`
	RecipientEmail  string    `json:"recipient_email"`
	RecipientTaxID  string    `json:"recipient_tax_id"`
	LastContactedAt time.Time `json:"last_contacted_at"`
	SentCount       int       `json:"sent_count"`
}
