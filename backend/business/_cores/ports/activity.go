package ports

import (
	"context"

	"email-service-app/business/_cores/models"
)

// ActivityRecorder is the cross-cutting timeline-write port. Like AuditWriter it
// is best-effort and fire-and-forget — the CRM and support features emit an
// Activity as a side effect of a mutation (contact created, message sent, ticket
// raised, …), and a write failure must never fail the caller's request. The
// concrete adapter is the GORM ActivityRepo under infrastructure/.
type ActivityRecorder interface {
	Record(ctx context.Context, a models.Activity)
}
