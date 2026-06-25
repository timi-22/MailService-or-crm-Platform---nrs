// Package contracts declares the send feature's OWNED ports — the interfaces its
// dispatch / search / validate / upload use-cases depend on, expressed purely in
// domain terms (business/_cores/models) with no persistence, transport, queue, or
// SDK types.
//
// Per the dependency rule, business defines these abstractions and infrastructure
// provides the concrete adapters. The persistence ports (CampaignRepo,
// EmailLogRepo, RecipientRepo, AttachmentRepo, SenderRepo) are all satisfied by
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

// EmailLogRepo is the persistence port for the per-recipient log rows. Dispatch
// creates one row per recipient; validation counts an address's prior failures.
type EmailLogRepo interface {
	// Create inserts a new email-log row (status "queued") for one recipient.
	Create(ctx context.Context, l *models.EmailLog) error

	// CountNonDelivered returns how many times an address has bounced or failed
	// across every campaign (case-insensitive). The validate use-case flags an
	// address once this reaches the non-delivery threshold.
	CountNonDelivered(ctx context.Context, toAddress string) (int64, error)
}

// RecipientRepo is the read port behind the recipient autocomplete.
type RecipientRepo interface {
	// Search matches recipients by email, name (params->>'1stparam') or TIN
	// (params->>'2ndparam'), ordered by name ascending and capped at limit.
	Search(ctx context.Context, query string, limit int) ([]models.Recipient, error)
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

	// FindBySenderID loads one credential by id. A miss returns (nil, nil) so the
	// caller can fall back to mock/dev sending without treating it as an error.
	FindBySenderID(ctx context.Context, senderID string) (*models.SmtpCredential, error)

	// IncrementSentCount atomically bumps sent_count on a credential.
	IncrementSentCount(ctx context.Context, id string) error
}
