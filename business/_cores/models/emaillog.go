package models

import "time"

// Email send-lifecycle statuses — the three macro-states of a per-recipient row.
// QUEUED is written by the dispatch use-case; the worker moves the row to SENT on a
// successful send or FAILED on a delivery failure / suppression. The richer SMTP
// outcomes (deferred / bounced_hard / rejected …) are still recorded verbatim on the
// status column with their flags, but these three are the states the recipient log
// surfaces and reasons hang off of.
const (
	EmailStatusQueued = "queued"
	EmailStatusSent   = "sent"
	EmailStatusFailed = "failed"
)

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
	Channel     string `json:"channel"`
	Provider    string `json:"provider"`
	FromAddress string `json:"from_address"`
	ReplyTo     string `json:"reply_to"`
	ToAddress   string `json:"to_address"`
	Subject     string `json:"subject"`
	// Body is the ACTUAL email sent to this recipient — the template body after the
	// per-recipient taxpayer merge (@name, @taxid, …). Stored so the recipient log
	// shows the exact message delivered (the pre-merge template lives on the campaign).
	Body          string     `json:"body"`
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

// DeliveryCounts is an all-time aggregate of one user's per-recipient email
// outcomes — the raw material behind the dashboard summary cards. Sent counts
// every dispatched row (sent_at set); Delivered/Bounced/Failed are the
// boolean-flag subtotals. Computed by a single grouped query, never by
// materialising rows.
type DeliveryCounts struct {
	Sent      int
	Delivered int
	Bounced   int
	Failed    int
}
