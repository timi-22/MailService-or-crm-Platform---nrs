package contracts

import (
	"context"
	"errors"

	"email-service-app/business/_cores/models"
)

// ErrLogNotFound is returned by the retry read ports when no row matches the id.
var ErrLogNotFound = errors.New("log not found")

// ErrNotFailed is returned by the retry use-case when the targeted row is not in a
// FAILED state — only failed sends may be retried.
var ErrNotFailed = errors.New("only failed rows can be retried")

// EmailLogRetryRepo is the retry use-case's view of one email_logs row: load it by
// id to rebuild the send job, then reset it to queued so the worker reprocesses it.
// Backed by the same EmailLogRepo adapter that dispatch + the worker use.
type EmailLogRetryRepo interface {
	// FindByID loads one email log by primary key; a miss returns ErrLogNotFound.
	FindByID(ctx context.Context, id string) (models.EmailLog, error)
	// ResetForRetry clears the failure outcome and returns the row to "queued".
	ResetForRetry(ctx context.Context, id string) error
}

// MessageLogRetryRepo is the SMS/RCS sibling of EmailLogRetryRepo.
type MessageLogRetryRepo interface {
	FindByID(ctx context.Context, id string) (models.MessageLog, error)
	ResetForRetry(ctx context.Context, id string) error
}

// CampaignFinder loads a campaign by id — the retry use-case reads the parent to
// resolve the sender credential the failed row was sent through. A send-owned port
// (features never import the campaign feature's), satisfied by the CampaignRepo
// adapter; the use-case tolerates any error as "credential unknown".
type CampaignFinder interface {
	FindByID(ctx context.Context, id string) (models.Campaign, error)
}
