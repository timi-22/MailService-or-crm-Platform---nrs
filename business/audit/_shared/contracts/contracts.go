// Package contracts declares the audit feature's OWNED read port. The audit
// slice only READS the trail; writing is a cross-cutting concern any feature
// performs through business/_cores/ports.AuditWriter. Nothing here may import
// gorm, fiber, redis, or anything under infrastructure/.
package contracts

import (
	"context"
	"time"

	"email-service-app/business/_cores/models"
)

// AuditQuery filters the audit list. All fields are optional; the repo sorts by
// (`at`, `id`) DESC (newest first) and bounds the page size. Pagination is keyset,
// not offset: BeforeAt/BeforeID carry the position of the last row the caller has
// already seen, and the repo returns the next page strictly older than it.
type AuditQuery struct {
	Action   string    // optional action prefix filter ("template" matches "template.*")
	Actor    string    // optional actor_id exact filter
	Limit    int       // page size (repo clamps to [1, 1000], default 50)
	BeforeAt time.Time // keyset cursor: the `at` of the last row already seen (zero = first page)
	BeforeID string    // keyset cursor: the `id` tiebreaker paired with BeforeAt
}

// AuditRepo is the read port for the audit trail. The concrete adapter maps it
// onto GORM + the persistence twin.
type AuditRepo interface {
	List(ctx context.Context, q AuditQuery) ([]models.AuditLog, error)
}
