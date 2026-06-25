// Package contracts declares the campaign feature's OWNED read port — the
// interface its list / get use-cases depend on, expressed purely in domain terms.
// The concrete adapter is the same CampaignRepo the send feature writes through;
// neither feature imports the other.
package contracts

import (
	"context"
	"errors"

	"email-service-app/business/_cores/models"
)

// ErrCampaignNotFound is returned by FindByID when no campaign matches the id;
// the get use-case normalises every lookup failure to it, and the HTTP layer maps
// it to 404 carrying this exact message (legacy parity).
var ErrCampaignNotFound = errors.New("campaign not found")

// Repo is the campaign feature's read port. ListForUser paginates a user's
// campaigns newest-queued first; FindByID loads one by primary key.
type Repo interface {
	ListForUser(ctx context.Context, userID string, page, limit int) ([]models.Campaign, int64, error)
	FindByID(ctx context.Context, id string) (models.Campaign, error)
}
