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

// EmailLogReader is the read port behind the dashboard's email summary. CountAll
// returns the caller's all-time per-outcome counts in one grouped aggregate —
// the four email cards (sent / delivered / bounced / failed) read straight off it.
type EmailLogReader interface {
	CountAll(ctx context.Context, userID string) (models.DeliveryCounts, error)
}

// MessageLogReader is the read port behind the dashboard's "SMS sent" card.
// CountSentAll returns how many non-email (sms/rcs) messages the caller has
// actually sent — rows that progressed past the queue and did not fail.
type MessageLogReader interface {
	CountSentAll(ctx context.Context, userID string) (int, error)
}
