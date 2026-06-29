package models

// CampaignDeliverability is one campaign's email delivery aggregate — the read shape
// behind the dashboard's "top campaigns by deliverability" ranking. Sent counts the
// campaign's dispatched email rows (sent_at set); Delivered is the delivered-flag
// subtotal. The rate itself is derived for display by the use-case (Delivered / Sent),
// so this carries only the raw counts. SMS/RCS campaigns have no email_logs and so never
// appear here — deliverability is an email-only concept.
type CampaignDeliverability struct {
	CampaignID string
	Tag        string
	Subject    string
	Channel    string
	Sent       int
	Delivered  int
}
