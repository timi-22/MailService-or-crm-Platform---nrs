package dispatch

import (
	"time"
)

type Input struct {
	UserID string

	SenderID      string
	SenderAddress string
	ReplyTo       string
	// Tag is the free-text campaign tag/title (wizard step 1); stamped on the campaign
	// and every email_logs row so Past Campaigns can group/search by it.
	Tag     string
	Subject string
	Body    string
	Mode    string // "single" | "bulk"
	JobID   string
	Total   int

	// Recipients is the already-resolved, de-duplicated audience. Each carries a
	// free-text serial number (stamped onto the deliverability ledger as the recipient
	// id) and the destination email address. The WYSIWYG composer produces the final
	// subject/body, so the same message ships to every address — there is no
	// per-recipient merge.
	Recipients []Recipient

	// ScheduledAt, when set to a future instant, defers first delivery to that time
	// via a broker delay; nil (or a past instant) sends immediately.
	ScheduledAt *time.Time

	// AttachmentIDs reference rows from the upload-attachments endpoint; the
	// use-case links them to the campaign and rides them along on every job.
	AttachmentIDs []string
}

// Recipient is one resolved send target: a free-text serial number (recorded as the
// recipient id on the deliverability ledger) and the destination email address.
type Recipient struct {
	Serial string `json:"serial_number"`
	Email  string `json:"email"`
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
