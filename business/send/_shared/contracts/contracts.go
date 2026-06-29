// Package contracts declares the send feature's OWNED ports — the interfaces its
// dispatch / upload use-cases depend on, expressed purely in domain terms
// (business/_cores/models) with no persistence, transport, queue, or SDK types.
//
// Per the dependency rule, business defines these abstractions and infrastructure
// provides the concrete adapters. The persistence ports (CampaignRepo,
// EmailLogRepo, AttachmentRepo, SenderRepo) are all satisfied by
// adapters in infrastructure/database/postgres/repositories. The SenderRepo is
// deliberately a send-owned port distinct from the smtpcredential feature's Repo:
// features never import one another, so the single SmtpCredentialRepo adapter
// satisfies both ports independently.
package contracts

import (
	"context"
	"errors"

	"email-service-app/business/_cores/models"
)

// ErrAttachmentNotFound is the boundary error AttachmentRepo.FindByID returns
// when no row matches. Dispatch tolerates it (an unknown attachment id is simply
// skipped), mirroring the legacy direct-lookup behaviour.
var ErrAttachmentNotFound = errors.New("attachment not found")

// CampaignRepo is the persistence port for the campaign aggregate the dispatch
// use-case creates and annotates.
type CampaignRepo interface {
	// Create inserts a new campaign, writing the minted id + timestamps back
	// into c (the persistence twin mints the UUID in a BeforeCreate hook).
	Create(ctx context.Context, c *models.Campaign) error

	// SetHasAttachment flips the has_attachment flag on an existing campaign
	// once its attachment refs have been resolved.
	SetHasAttachment(ctx context.Context, campaignID string, has bool) error
}

// EmailLogRepo is the persistence port for the per-recipient log rows: the dispatch
// use-case creates one queued row per recipient, which the worker later transitions
// to "sent" / "failed".
type EmailLogRepo interface {
	// CreateBatch bulk-inserts one chunk of queued log rows (the dispatch producer
	// feeds it ≤20,000 at a time), minting each row's id back onto the slice element
	// so the caller can inject per-recipient tracking and reference the id on the
	// queue job. The adapter sub-batches the INSERT to respect the database's
	// per-statement parameter limit.
	CreateBatch(ctx context.Context, logs []*models.EmailLog) error
}

// AttachmentRepo is the persistence port for attachment metadata. Upload writes
// rows; dispatch resolves and links them to the campaign.
type AttachmentRepo interface {
	// Create inserts attachment metadata after the bytes land in object storage.
	Create(ctx context.Context, a *models.Attachment) error

	// FindByCampaign returns every attachment row already linked to a campaign.
	FindByCampaign(ctx context.Context, campaignID string) ([]models.Attachment, error)

	// FindByID loads one attachment by primary key. A miss returns the zero
	// Attachment and ErrAttachmentNotFound.
	FindByID(ctx context.Context, id string) (models.Attachment, error)

	// LinkToCampaign sets campaign_id on a previously uploaded attachment,
	// adopting a pre-upload file into the campaign at dispatch time.
	LinkToCampaign(ctx context.Context, attachmentID, campaignID string) error
}

// SenderRepo is the send feature's view of stored SMTP credentials: the sender
// list, the credential a dispatch resolves by id, and the per-sender send tally.
// Satisfied by the same SmtpCredentialRepo adapter that backs the smtpcredential
// feature, without either feature importing the other.
type SenderRepo interface {
	// ListByUser returns a user's credentials ordered is_default DESC,
	// sent_count DESC (the sender picker order).
	ListByUser(ctx context.Context, userID string) ([]models.SmtpCredential, error)

	// FindBySenderID loads one credential by its smtp_credentials id (the
	// credential_id a directory row points at). A miss returns (nil, nil) so the
	// caller can fall through to the default sender.
	FindBySenderID(ctx context.Context, senderID string) (*models.SmtpCredential, error)

	// IncrementSentCount atomically bumps sent_count on a credential.
	IncrementSentCount(ctx context.Context, id string) error
}

// SenderDirectory is the send feature's view of the unified senders directory
// (the senders table the compose picker lists from). A dispatch names a directory
// id (senders.id); this port turns it into the directory row — which carries the
// credential_id pointing at the smtp_credentials row holding the real server
// config — and supplies the default email sender used when a dispatch names none.
// Satisfied by the same SendersRepo adapter that backs the senders feature, with
// neither feature importing the other.
type SenderDirectory interface {
	// Get loads one directory row by its senders.id. A miss returns a non-nil error.
	Get(ctx context.Context, senderID string) (models.Sender, error)

	// DefaultEmailSender returns the email sender a dispatch falls back to when it
	// names none: the default active email row, or — when none is flagged default —
	// the most-used active one. A miss returns a non-nil error.
	DefaultEmailSender(ctx context.Context) (models.Sender, error)
}
