package repositories

import (
	"context"

	domain "email-service-app/business/_cores/models"
	"email-service-app/business/audit/_shared/contracts"
	"email-service-app/infrastructure/database/postgres/mappers"
	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
)

// AuditRepo is the GORM-backed adapter for the audit feature's read port. It
// speaks the domain model on its surface and keeps GORM types out of the
// use-cases. The write side lives in internal_services/audit_log (it satisfies
// the cross-cutting ports.AuditWriter), so this repo is read-only.
type AuditRepo struct {
	db *gorm.DB
}

// Compile-time proof the adapter satisfies the business-owned read port.
var _ contracts.AuditRepo = (*AuditRepo)(nil)

// NewAuditRepo adopts a live gorm handle (reached through the wrapper's embedded
// DB at the composition root).
func NewAuditRepo(db *gorm.DB) *AuditRepo {
	return &AuditRepo{db: db}
}

// List returns audit rows newest-first, optionally filtered by action prefix and
// actor, with a clamped page size.
func (r *AuditRepo) List(ctx context.Context, q contracts.AuditQuery) ([]domain.AuditLog, error) {
	limit := q.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	offset := q.Offset
	if offset < 0 {
		offset = 0
	}

	tx := r.db.WithContext(ctx).Model(&pmodels.AuditLog{})
	if q.Action != "" {
		tx = tx.Where("action LIKE ?", q.Action+"%")
	}
	if q.Actor != "" {
		tx = tx.Where("actor_id = ?", q.Actor)
	}

	var rows []pmodels.AuditLog
	if err := tx.Order("at DESC").Limit(limit).Offset(offset).Find(&rows).Error; err != nil {
		return nil, err
	}
	return mappers.AuditLogsToDomain(rows), nil
}
