package models

// This file defines the multi-channel core: the medium a message travels over
// (Channel) and the concrete transport that delivers it (Provider). The platform
// generalises the original email-only pipeline so the SAME campaign/contact/log
// machinery drives email, SMS and RCS — the worker selects a Sender adapter per
// (Channel, Provider) pair from its registry. Existing email/SMTP rows default to
// (email, smtp), so the legacy behaviour is preserved byte-for-byte.

// Channel is the medium a message is delivered over.
type Channel string

const (
	ChannelEmail Channel = "email"
	ChannelSMS   Channel = "sms"
	ChannelRCS   Channel = "rcs"
)

// Provider is the concrete transport for a Channel. Email can go out over SMTP
// (per-user credentials) or Mailgun (org HTTP gateway); SMS and RCS each have a
// single HTTP gateway. A new provider slots in by registering a Sender adapter.
type Provider string

const (
	ProviderSMTP    Provider = "smtp"
	ProviderMailgun Provider = "mailgun"
	ProviderSMSHTTP Provider = "sms_http"
	ProviderRCSHTTP Provider = "rcs_http"
)

// Valid reports whether c is one of the known channels.
func (c Channel) Valid() bool {
	switch c {
	case ChannelEmail, ChannelSMS, ChannelRCS:
		return true
	default:
		return false
	}
}

// String renders the channel as its wire value.
func (c Channel) String() string { return string(c) }

// Valid reports whether p is one of the known providers.
func (p Provider) Valid() bool {
	switch p {
	case ProviderSMTP, ProviderMailgun, ProviderSMSHTTP, ProviderRCSHTTP:
		return true
	default:
		return false
	}
}

// String renders the provider as its wire value.
func (p Provider) String() string { return string(p) }

// NormalizeChannel coerces a raw channel string to a known Channel, defaulting
// to email (the legacy behaviour) when blank or unrecognised.
func NormalizeChannel(raw string) Channel {
	c := Channel(raw)
	if c.Valid() {
		return c
	}
	return ChannelEmail
}

// DefaultProviderFor returns the canonical provider a channel routes through when
// the caller does not pin one explicitly.
func DefaultProviderFor(c Channel) Provider {
	switch c {
	case ChannelSMS:
		return ProviderSMSHTTP
	case ChannelRCS:
		return ProviderRCSHTTP
	default:
		return ProviderSMTP
	}
}

// NormalizeProvider coerces a raw provider string to a known Provider, falling
// back to the channel's default when blank or unrecognised. This is what keeps an
// un-annotated legacy email job routing through SMTP.
func NormalizeProvider(rawProvider string, c Channel) Provider {
	p := Provider(rawProvider)
	if p.Valid() {
		return p
	}
	return DefaultProviderFor(c)
}

// Message lifecycle statuses shared across channels. Email keeps its richer
// SMTP-specific set on EmailLog; these are the canonical states a MessageLog
// (SMS/RCS) moves through.
const (
	MsgStatusQueued      = "queued"
	MsgStatusSent        = "sent"
	MsgStatusDelivered   = "delivered"
	MsgStatusRead        = "read" // RCS read receipts
	MsgStatusFailed      = "failed"
	MsgStatusUndelivered = "undelivered"
)
