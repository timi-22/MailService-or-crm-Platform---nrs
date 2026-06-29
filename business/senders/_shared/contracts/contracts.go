// Package contracts declares the senders feature's OWNED read port — the
// interface its list use-case depends on, in pure domain terms
// (business/_cores/models) with no persistence or transport types. The unified
// senders directory (smtp / mailgun / sms / rcs) is channel/provider-filtered;
// the concrete adapter lives in
// infrastructure/database/postgres/repositories and is shared with the
// smtpcredential feature's credential-create mirror without either importing the
// other.
package contracts

import (
	"context"
	"errors"

	"email-service-app/business/_cores/models"
)

// ErrSenderNotFound is the boundary error the Manager returns when no directory
// row matches the id. Use-cases match it with errors.Is to map onto a 404.
var ErrSenderNotFound = errors.New("sender not found")

// ErrDuplicateSender is returned by Add when a row already exists on the
// (channel, provider, address) identity.
var ErrDuplicateSender = errors.New("a sender with this identity already exists")

// Query filters the senders directory list. Channel and Provider are optional
// equality filters that select one transport's view — email/smtp, email/mailgun,
// sms, rcs. An empty Channel or Provider means "any".
type Query struct {
	Channel  string
	Provider string
}

// Repo is the read port behind the senders directory list view.
type Repo interface {
	// List returns the directory rows, filtered by the optional channel/provider,
	// ordered default-first then most-used.
	List(ctx context.Context, q Query) ([]models.Sender, error)
}

// Manager is the write port behind admin sender management: register a non-SMTP
// sender (saved inactive), read one row back, set the single default
// (with its reply-to), and delete a sender. The concrete adapter is the same
// SendersRepo that backs the read port; Email·SMTP senders are still added through
// the smtpcredential test-and-add path (which probes the server first).
type Manager interface {
	// Get loads one directory row by id. A miss returns ErrSenderNotFound.
	Get(ctx context.Context, senderID string) (models.Sender, error)

	// Add inserts a new directory row and returns it with the minted id/timestamps.
	// A clash on the (channel, provider, address) identity returns ErrDuplicateSender.
	Add(ctx context.Context, s models.Sender) (models.Sender, error)

	// SetDefault makes senderID the single default (clearing the others) and, when
	// replyTo is non-empty, updates its reply-to. Any linked SMTP credential is kept
	// in lock-step. A miss returns ErrSenderNotFound.
	SetDefault(ctx context.Context, senderID, replyTo string) (models.Sender, error)

	// Delete removes the directory row (and its linked SMTP credential, if any). A
	// miss returns ErrSenderNotFound.
	Delete(ctx context.Context, senderID string) error
}
