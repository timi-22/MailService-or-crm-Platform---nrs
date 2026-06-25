package contracts

import (
	"context"
	"time"
)

// EmailJob is the send feature's OWNED dispatch message — everything the worker
// needs to send one recipient's email, expressed in plain domain terms. The
// dispatch use-case builds one per recipient and hands it to the EmailQueue
// port; the infra queue wrapper maps it onto its wire envelope. Business never
// imports the wire form, so this struct is the boundary the rule is enforced at.
type EmailJob struct {
	JobID      string
	CampaignID string
	EmailLogID string

	ToEmail string

	FromEmail string
	FromName  string
	ReplyTo   string

	Subject  string
	HTMLBody string

	// Provider selects the email transport: "smtp" (default, per-user credentials
	// in the SMTP* fields below) or "mailgun" (org HTTP gateway). Blank == smtp, so
	// legacy jobs route through SMTP unchanged.
	Provider string

	SMTPServer   string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	TLSMode      string

	Attachments []EmailAttachment

	RetryCount int
	MaxRetries int
	CreatedAt  time.Time
}

// EmailAttachment is the object-store reference carried inside an EmailJob so the
// worker can stream the bytes at send time.
type EmailAttachment struct {
	FileID    string
	Bucket    string
	ObjectKey string
	FileName  string
	Size      int64
}

// EmailQueue is the publish port the dispatch use-case depends on. The concrete
// adapter (the infra rabbitmq wrapper) serialises the job and enqueues it.
type EmailQueue interface {
	Publish(ctx context.Context, job EmailJob) error
}
