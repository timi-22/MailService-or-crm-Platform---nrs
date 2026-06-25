package dispatch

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

	// Recipients is the raw per-recipient maps from the request: each carries at
	// least "email" and may override "subject"/"body" and supply merge params
	// (either flat "1stparam" keys or a nested "params" map).
	Recipients []map[string]interface{}

	// AttachmentIDs reference rows from the upload-attachments endpoint; the
	// use-case links them to the campaign and rides them along on every job.
	AttachmentIDs []string
}

type Output struct {
	JobID  string
	Total  int
	SSEURL string
}
