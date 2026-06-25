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

	// Recipient identity for the deliverability ledger. RecipientID is the taxpayer
	// / staff / consultant id (a string in every id space) and RecipientType tags
	// which id space it is (models.RecipientTaxpayer / RecipientStaff /
	// RecipientConsultant). The worker stamps them onto the suppression row it upserts
	// after a failed send, so the ledger records who the dead address belonged to.
	RecipientID   string
	RecipientType string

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

	// PublishWithDelay enqueues a job for FIRST delivery after `delay` — the mechanism
	// behind a scheduled send. The broker owns the wait (a TTL holding queue that
	// dead-letters back onto the main queue when the delay elapses), so a producer or
	// worker restart can never drop a scheduled job. A delay <= 0 is equivalent to
	// Publish. When the job finally lands, the worker runs the normal path — including
	// the deliverability gate — so suppression is evaluated at real send time, not
	// schedule time.
	PublishWithDelay(ctx context.Context, job EmailJob, delay time.Duration) error
}
