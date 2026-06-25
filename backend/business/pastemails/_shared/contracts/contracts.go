// Package contracts declares the pastemails feature's OWNED read port — the
// interface its logs / summary / grouped use-cases depend on, expressed purely in
// domain terms. All three views derive from the same office-scoped, newest-first
// listing; the concrete adapter is shared with the send + dashboard features.
package contracts

import (
	"context"

	"email-service-app/business/_cores/models"
)

// EmailLogReader is the read port behind the past-emails views. List returns one
// page of logs (newest sent_at first) plus the total row count, scoped to the
// caller's reachable offices: a NATIONAL scope sees every office, OFFICE/REGIONAL
// only the offices on the token. This is the coverage boundary the Taxpayer
// Services dept views through — a user sees their whole office's sends, not just
// their own.
type EmailLogReader interface {
	List(ctx context.Context, scope models.OfficeScope, page, limit int) ([]models.EmailLog, int64, error)
}
