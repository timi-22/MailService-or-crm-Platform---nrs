package models

import "time"

// EmailLog — one row per individual email sent. Created (status "queued") by the
// dispatch use-case, then updated by the SMTP worker as it processes each
// recipient. The field names are the frontend/API contract verbatim
// (from_address, to_address, sent_at, …). This is the pure domain twin.
type EmailLog struct {
	BaseModel
	CampaignID string `json:"campaign_id"`
	UserID     string `json:"user_id"`
	// OfficeID is the sending user's office at send time, denormalised onto the row
	// so the office/region/national view scope can filter past-emails without
	// joining users. Stamped at write time; 0 means unknown/legacy.
	OfficeID int `json:"office_id"`
	// Channel/Provider default to email/smtp; the email pipeline never sets them
	// to anything else, so existing rows and the wire contract are unchanged. They
	// exist so a single unified "messages" view can join email_logs with the
	// SMS/RCS message_logs without a schema fork on the read side.
	Channel       string     `json:"channel"`
	Provider      string     `json:"provider"`
	FromAddress   string     `json:"from_address"`
	ReplyTo       string     `json:"reply_to"`
	ToAddress     string     `json:"to_address"`
	Subject       string     `json:"subject"`
	HasAttachment bool       `json:"has_attachment"`
	SentAt        *time.Time `json:"sent_at"`
	DeliveredAt   *time.Time `json:"delivered_at"`
	ViewedAt      *time.Time `json:"viewed_at"`
	ClickedAt     *time.Time `json:"clicked_at"`
	Status        string     `json:"status"` // sent|delivered|viewed|clicked|bounced|failed|deferred
	Delivered     bool       `json:"delivered"`
	Bounced       bool       `json:"bounced"`
	Failed        bool       `json:"failed"`
	Viewed        bool       `json:"viewed"`
	Clicked       bool       `json:"clicked"`
	ErrorReason   string     `json:"error_reason"`
	SMTPCode      int        `json:"smtp_code"`
}
