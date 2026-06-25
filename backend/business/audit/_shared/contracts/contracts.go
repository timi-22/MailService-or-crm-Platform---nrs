// Package contracts declares the audit feature's OWNED read port. The audit
// slice only READS the trail; writing is a cross-cutting concern any feature
// performs through business/_cores/ports.AuditWriter. Nothing here may import
// gorm, fiber, redis, or anything under infrastructure/.
package contracts

import (
	"context"

	"email-service-app/business/_cores/models"
)

// AuditQuery filters the audit list. All fields are optional; the repo sorts by
// `at` DESC (newest first) and bounds the page size.
type AuditQuery struct {
	Action string // optional action prefix filter ("template" matches "template.*")
	Actor  string // optional actor_id exact filter
	Limit  int    // page size (repo clamps to a sane default + max)
	Offset int    // rows to skip (simple offset pagination)
}

// AuditRepo is the read port for the audit trail. The concrete adapter maps it
// onto GORM + the persistence twin.
type AuditRepo interface {
	List(ctx context.Context, q AuditQuery) ([]models.AuditLog, error)
}
