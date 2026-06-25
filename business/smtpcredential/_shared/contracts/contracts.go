// Package contracts declares the smtpcredential feature's OWNED ports — the
// interfaces its use-cases depend on, expressed purely in domain terms
// (business/_cores/models) with no persistence, transport, or SDK types.
//
// Per the dependency rule, business defines these abstractions and
// infrastructure provides the concrete adapters: the Repo is satisfied by
// infrastructure/database/postgres/repositories, the Tester by
// infrastructure/internal_services/smtp. Nothing here may import gorm, fiber, or
// the go-mail client.
package contracts

import (
	"context"
	"errors"

	"email-service-app/business/_cores/models"
)

// ErrCredentialNotFound is the boundary error a Repo read returns when no row
// matches. The adapter maps gorm.ErrRecordNotFound onto it; its message
// ("credential not found") matches the string the legacy service surfaced.
var ErrCredentialNotFound = errors.New("credential not found")

// Repo is the persistence port the credential use-cases need. The concrete
// adapter maps these domain operations onto GORM + the persistence twin.
type Repo interface {
	// FindByID loads one credential by primary key. A miss returns the zero
	// SmtpCredential and ErrCredentialNotFound.
	FindByID(ctx context.Context, id string) (models.SmtpCredential, error)

	// Create inserts a new credential, writing the minted id + timestamps back
	// into c (the persistence twin mints the UUID in a BeforeCreate hook).
	Create(ctx context.Context, c *models.SmtpCredential) error

	// Update persists a full save of c and writes the refreshed timestamps back.
	Update(ctx context.Context, c *models.SmtpCredential) error

	// ClearDefaults sets is_default=false on every credential for the given
	// user, preserving the at-most-one-default-per-user invariant before a new
	// credential is flagged default.
	ClearDefaults(ctx context.Context, userID string) error
}

// Tester is the SMTP-connection probe port. The concrete adapter opens a
// connection, authenticates, and closes it without sending a message, returning
// a human-readable success description or a diagnostic error. Expressed in
// primitives so the port stays free of any go-mail type.
type Tester interface {
	Test(ctx context.Context, server string, port int, username, password, tlsMode string) (string, error)
}

// SenderDirectory is the write port that mirrors a newly-created SMTP credential
// into the unified, office-scoped senders directory, so the sender picker lists
// the credential alongside the other channels (mailgun / sms / rcs). Mirror is
// idempotent: a directory row already matching the credential's
// (channel, provider, address) identity is left untouched. It is best-effort by
// contract — the create path treats a mirror failure as non-fatal (the one-off
// backfill, or the next create, reconciles).
type SenderDirectory interface {
	Mirror(ctx context.Context, s models.Sender) error
}
