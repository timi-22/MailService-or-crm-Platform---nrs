package models

import "strings"

// SMTP TLS modes — the canonical values stored on a credential's tls_mode and
// understood by the SMTP transport. Kept here as domain truths so the use-cases
// and the persistence default share one definition.
const (
	SmtpTLSNone     = "NONE"
	SmtpTLSStartTLS = "STARTTLS"
	SmtpTLSSSL      = "SSL"
)

// SmtpCredential is the domain twin of the smtp_credentials row: a sender
// address a user can dispatch emails from.
//
// The frontend only ever sees id, user_id, sender_name, address, reply_to,
// sent_count, is_default. The server-connection fields (mail_server, port,
// tls_mode, username, password) are state the use-cases need to test + persist a
// credential, but carry json:"-" so they never reach the wire — byte-identical
// to the legacy model.
type SmtpCredential struct {
	BaseModel
	UserID string `json:"user_id"`
	// OfficeID is the owning user's office, denormalised so the office/region/
	// national view scope filters the sender directory without joining users.
	OfficeID   int    `json:"office_id"`
	SenderName string `json:"sender_name"`
	Address    string `json:"address"`
	ReplyTo    string `json:"reply_to,omitempty"`
	SentCount  int    `json:"sent_count"`
	IsDefault  bool   `json:"is_default"`
	// Server config — never serialised to the frontend.
	MailServer string `json:"-"`
	Port       int    `json:"-"`
	TLSMode    string `json:"-"`
	Username   string `json:"-"`
	Password   string `json:"-"`
}

// NormaliseTLSMode coerces free-form input to one of the three canonical TLS
// modes, defaulting to STARTTLS — the exact rule the legacy service applied.
func NormaliseTLSMode(mode string) string {
	switch strings.ToUpper(strings.TrimSpace(mode)) {
	case "SSL":
		return SmtpTLSSSL
	case "NONE":
		return SmtpTLSNone
	default:
		return SmtpTLSStartTLS
	}
}

// DefaultPort returns the conventional submission port for a TLS mode:
// 465 (SSL), 25 (NONE), 587 (STARTTLS / default).
func DefaultPort(tlsMode string) int {
	switch tlsMode {
	case SmtpTLSSSL:
		return 465
	case SmtpTLSNone:
		return 25
	default:
		return 587
	}
}
