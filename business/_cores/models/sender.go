package models

// Sender is the unified sender directory: one row per outbound identity across
// every channel — email over SMTP or Mailgun, SMS, and RCS. It generalises the
// email-only smtp_credentials into a single office-scoped catalogue, so the four
// "view senders" surfaces (smtp / mailgun / phone / rcs) all list and filter from
// one table, scoped by the caller's office coverage.
//
// The transport SECRET is deliberately NOT stored here. For an SMTP sender the
// secret stays in smtp_credentials and is referenced by CredentialID; the
// HTTP-gateway channels (mailgun / sms / rcs) authenticate with org-level
// credentials drawn from config, so their sender rows only carry the routing
// identity. This is the pure domain twin (json tags only).
type Sender struct {
	BaseModel
	UserID   string `json:"user_id"`
	OfficeID int    `json:"office_id"`
	Channel  string `json:"channel"`  // email | sms | rcs
	Provider string `json:"provider"` // smtp | mailgun | sms_http | rcs_http
	// Address is the channel-specific sender identity: the from-address (email),
	// the sender id / short code (sms), or the RCS agent id.
	Address     string `json:"address"`
	DisplayName string `json:"display_name"`
	ReplyTo     string `json:"reply_to,omitempty"`
	// CredentialID references the smtp_credentials row holding this sender's SMTP
	// secret; empty for the HTTP-gateway channels that use org-level config.
	CredentialID string `json:"credential_id,omitempty"`
	IsDefault    bool   `json:"is_default"`
	Status       string `json:"status"` // active | disabled
	SentCount    int    `json:"sent_count"`
}

// Sender lifecycle statuses — an active sender is offered in the picker; a
// disabled one is retained for history but never selected for a new send.
const (
	SenderActive   = "active"
	SenderDisabled = "disabled"
)
