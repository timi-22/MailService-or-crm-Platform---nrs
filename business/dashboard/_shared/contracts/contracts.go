// Package contracts declares the dashboard feature's OWNED read ports — the
// interfaces its summary use-case depends on, expressed purely in domain terms
// (business/_cores/models) with no persistence or transport types. The same
// infrastructure adapters that back the send feature satisfy these (one adapter,
// many ports); the dashboard never imports send or infrastructure.
package contracts

import (
	"context"

	"email-service-app/business/_cores/models"
)

// EmailLogReader is the read port behind the dashboard's headline metrics. CountAll
// returns the caller's all-time send/deliver/click counts in one grouped aggregate —
// the headline cards and the derived delivery / click rates read straight off it.
type EmailLogReader interface {
	CountAll(ctx context.Context, userID string) (models.DeliveryCounts, error)
}

// MessageLogReader is the read port behind the dashboard's "SMS sent" figure.
// CountSentAll returns how many non-email (sms/rcs) messages the caller has
// actually sent — rows that progressed past the queue and did not fail.
type MessageLogReader interface {
	CountSentAll(ctx context.Context, userID string) (int, error)
}

// CampaignReader is the read port behind the dashboard's campaign-framed sections:
// CountByUser is the headline campaign tally, TopByDeliverability ranks the caller's
// email campaigns by delivery rate (delivered / sent, highest first), and RecentByUser
// is the newest-campaign-first activity feed. Satisfied by the same CampaignRepo the
// send and campaign features use (one adapter, many ports); the dashboard imports
// neither feature.
type CampaignReader interface {
	CountByUser(ctx context.Context, userID string) (int, error)
	TopByDeliverability(ctx context.Context, userID string, limit int) ([]models.CampaignDeliverability, error)
	RecentByUser(ctx context.Context, userID string, limit int) ([]models.Campaign, error)
}
