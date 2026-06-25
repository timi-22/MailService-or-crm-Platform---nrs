package models

import "time"

// Campaign — one "Send" button click, created by the dispatch use-case behind
// POST /api/v1/send-email/dispatch. The status lifecycle matches the SSE stream:
// queued → sending → done | failed. JobID is returned in the dispatch response
// and embedded in the SSE URL. This is the pure domain twin (json tags only); the
// gorm-tagged persistence form lives in infrastructure/database/postgres/models.
type Campaign struct {
	BaseModel
	UserID string `json:"user_id"`
	// OfficeID is the creating user's office at send time, denormalised so the
	// office/region/national view scope filters campaigns without joining users.
	OfficeID int `json:"office_id"`
	// Channel/Provider generalise the campaign across email, SMS and RCS. Both
	// default to email/smtp at the persistence layer, so every pre-existing
	// campaign reads back exactly as before this field was added.
	Channel       string     `json:"channel"`
	Provider      string     `json:"provider"`
	SenderID      string     `json:"sender_id"`
	SenderAddress string     `json:"sender_address"`
	ReplyTo       string     `json:"reply_to"`
	Subject       string     `json:"subject"`
	Body          string     `json:"body"`
	Mode          string     `json:"mode"` // "single" | "bulk"
	JobID         string     `json:"job_id"`
	Total         int        `json:"total"`
	SentCount     int        `json:"sent_count"`
	Status        string     `json:"status"`
	HasAttachment bool       `json:"has_attachment"`
	QueuedAt      *time.Time `json:"queued_at"`
	// ScheduledAt, when set, is the future instant this campaign's jobs were deferred
	// to (the dispatch published them with a broker delay). Nil for an immediate send.
	ScheduledAt *time.Time `json:"scheduled_at"`
	CompletedAt *time.Time `json:"completed_at"`
}
