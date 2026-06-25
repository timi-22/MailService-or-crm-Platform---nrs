package dispatch

import (
	"time"

	"email-service-app/business/_cores/models"
)

type Input struct {
	UserID string
	// OfficeID is the sending actor's own office, stamped onto the campaign, every
	// email_logs row and the recently_contacted aggregate so the coverage-scoped
	// view surfaces ("my office's sends") can filter on it. The transport fills it
	// from the auth claims (useclaims.OfficeID); 0 when the actor has no office.
	OfficeID int

	SenderID      string
	SenderAddress string
	ReplyTo       string
	Subject       string
	Body          string
	Mode          string // "single" | "bulk"
	JobID         string
	Total         int

	// RecipientType tags which id space the recipients live in — taxpayer / staff /
	// consultant (models.Recipient*). Only "taxpayer" is wired today; it rides onto
	// every EmailJob and is stamped on the deliverability ledger so a dead address
	// records who it belonged to. Blank defaults to taxpayer at execute time.
	RecipientType string

	// Recipients is the already-resolved, already-coverage-pruned audience: the
	// taxpayers this send fans out to (from the resolve-by-taxids / filters step).
	// The use-case personalises the subject/body per recipient from these fields via
	// the shared mergevars registry (named @name … @controller).
	Recipients []models.Taxpayer

	// ScheduledAt, when set to a future instant, defers first delivery to that time
	// via a broker delay; nil (or a past instant) sends immediately.
	ScheduledAt *time.Time

	// AttachmentIDs reference rows from the upload-attachments endpoint; the
	// use-case links them to the campaign and rides them along on every job.
	AttachmentIDs []string
}

type Output struct {
	JobID  string
	Total  int
	SSEURL string

	// Scheduled is true when the send was deferred to a future instant; ScheduledAt
	// echoes that instant back so the transport can confirm it to the caller.
	Scheduled   bool
	ScheduledAt *time.Time
}
