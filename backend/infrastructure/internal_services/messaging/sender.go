// Package messaging is the multi-channel send abstraction for the NON-email
// channels (SMS, RCS). It is the sibling of the smtp adapter: where smtp.Send
// delivers one email and returns a stable SendResult, a messaging.Sender delivers
// one SMS/RCS message and returns a stable MessageResult the worker persists onto
// a MessageLog row.
//
// The worker holds a Registry of Senders keyed by (channel, provider) and selects
// one per job, so a new transport slots in by registering an adapter — no worker
// branch. Adapters live in sibling packages (sms, rcs); the email-over-HTTP
// provider (mailgun) stays on the email SendResult type instead, since it shares
// the SMTP pipeline's result vocabulary.
package messaging

import (
	"context"

	"email-service-app/business/_cores/models"
)

// MessageRequest is the channel-agnostic send request the worker hands to a
// Sender. It carries either a plain Text (SMS, or the RCS text bubble / fallback)
// or a typed RCS payload; each adapter reads only the fields its transport needs.
type MessageRequest struct {
	Channel     string // sms | rcs
	Provider    string // sms_http | rcs_http
	To          string // E.164 phone / MSISDN
	Sender      string // sender id / short code / agent id (blank → adapter default)
	ContentType string // sms: "text"; rcs: text|rich_card|carousel
	Text        string // SMS body, or the RCS text bubble / SMS fallback
	RCS         *models.RCSMessage
}

// MessageResult is the stable outcome the worker persists onto a MessageLog row,
// mirroring smtp.SendResult for the email path. A clean provider rejection comes
// back with Failed=true and a nil error from Send; a transient transport fault
// comes back with a non-nil error so the worker may schedule a retry.
type MessageResult struct {
	Status            string // queued|sent|delivered|read|failed|undelivered
	ProviderMessageID string // gateway id, for later delivery-receipt correlation
	Segments          int    // SMS billing segments (RCS is per-message → 1)
	Failed            bool
	ErrorText         string
}

// Sender delivers one message over a concrete channel/provider transport. Every
// gateway adapter implements it; the worker selects one from the Registry per job.
// Implementations never panic.
type Sender interface {
	// Send delivers one message and returns the outcome. A non-nil error signals a
	// transient transport fault the worker may retry; a clean provider rejection is
	// returned as a MessageResult with Failed=true and a nil error.
	Send(ctx context.Context, req MessageRequest) (MessageResult, error)

	// Channel and Provider identify the pair this adapter serves, so the Registry
	// can key on them.
	Channel() string
	Provider() string
}
