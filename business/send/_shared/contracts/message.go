package contracts

import (
	"context"
	"time"

	"email-service-app/business/_cores/models"
)

// MessageJob is the send feature's OWNED dispatch message for the NON-email
// channels (SMS, RCS) — the sibling of EmailJob. The dispatch use-case builds one
// per recipient and hands it to the MessageQueue port; the infra queue wrapper
// maps it onto the message.send wire envelope. Email keeps its richer EmailJob; a
// MessageJob carries either a plain Text (SMS) or a typed RCS payload.
type MessageJob struct {
	JobID        string
	CampaignID   string
	MessageLogID string
	UserID       string

	Channel  string // sms | rcs
	Provider string // sms_http | rcs_http
	To       string // E.164 phone / MSISDN
	Sender   string // sender id / short code / agent id

	ContentType string // sms: "text"; rcs: text|rich_card|carousel
	Text        string // SMS body, or the RCS text bubble / fallback
	RCS         *models.RCSMessage

	RetryCount int
	MaxRetries int
	CreatedAt  time.Time
}

// MessageQueue is the publish port the SMS/RCS dispatch use-case depends on. The
// concrete adapter (the infra rabbitmq wrapper) serialises the job onto the
// message.send queue, leaving the existing email.send queue untouched.
type MessageQueue interface {
	PublishMessage(ctx context.Context, job MessageJob) error
}

// MessageLogRepo is the persistence port for the per-recipient SMS/RCS delivery
// rows. Dispatch creates one row per recipient (status "queued"); the worker
// updates it as the gateway reports back.
type MessageLogRepo interface {
	// CreateBatch bulk-inserts one chunk of queued message-log rows (the dispatch
	// producer feeds it ≤20,000 at a time), minting each row's id back onto the
	// slice element. The adapter sub-batches the INSERT to respect the database's
	// per-statement parameter limit.
	CreateBatch(ctx context.Context, logs []*models.MessageLog) error

	// RecordResult updates a row after a send attempt: terminal status, the
	// gateway's message id, segment count, the failed flag and any error reason.
	RecordResult(ctx context.Context, id, status, providerMessageID string, segments int, failed bool, errReason string) error

	// ListByCampaign returns one page of a campaign's message logs (newest first)
	// plus the total, for the campaign detail view.
	ListByCampaign(ctx context.Context, campaignID string, page, limit int) ([]models.MessageLog, int64, error)
}
