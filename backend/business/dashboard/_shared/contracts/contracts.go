// Package contracts declares the dashboard feature's OWNED read ports — the
// interfaces its stats use-cases depend on, expressed purely in domain terms
// (business/_cores/models) with no persistence or transport types. The same
// infrastructure adapters that back the send feature satisfy these (one adapter,
// many ports); the dashboard never imports send or infrastructure.
package contracts

import (
	"context"
	"time"

	"email-service-app/business/_cores/models"
)

// EmailLogReader is the read port behind the metrics + event-logs views.
// ListSince feeds the rolling metrics aggregation; RecentEvents feeds the
// activity panel. Both return rows newest-sent first.
type EmailLogReader interface {
	ListSince(ctx context.Context, userID string, since time.Time) ([]models.EmailLog, error)
	RecentEvents(ctx context.Context, userID string, limit int) ([]models.EmailLog, error)
}

// SenderReader is the read port behind the dashboard's top-senders widget. A
// normal user sees only their own credentials ranked by send volume; a
// superadmin sees the global ranking.
type SenderReader interface {
	TopSendersByUser(ctx context.Context, userID string, limit int) ([]models.SmtpCredential, error)
	TopSendersGlobal(ctx context.Context, limit int) ([]models.SmtpCredential, error)
}
