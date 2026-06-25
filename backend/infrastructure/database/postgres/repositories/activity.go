package repositories

import (
	"context"
	"time"

	domain "email-service-app/business/_cores/models"
	"email-service-app/business/_cores/ports"
	crmcontracts "email-service-app/business/crm/_shared/contracts"
	"email-service-app/infrastructure/database/postgres/mappers"
	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
)

// ActivityRepo is the GORM-backed adapter for the CRM/ticket timeline. One type
// satisfies two ports: the cross-cutting write port (ports.ActivityRecorder, used
// fire-and-forget by every feature that mutates a contact or ticket) and the
// CRM's read port (crmcontracts.ActivityReader, behind the timeline views).
type ActivityRepo struct {
	db *gorm.DB
}

var (
	_ ports.ActivityRecorder      = (*ActivityRepo)(nil)
	_ crmcontracts.ActivityReader = (*ActivityRepo)(nil)
)

// NewActivityRepo adopts a live gorm handle.
func NewActivityRepo(db *gorm.DB) *ActivityRepo { return &ActivityRepo{db: db} }

// Record appends one timeline event. Best-effort by contract: a write error is
// swallowed so it can never fail the caller's request (an empty OccurredAt is
// stamped now).
func (r *ActivityRepo) Record(ctx context.Context, a domain.Activity) {
	if a.OccurredAt.IsZero() {
		a.OccurredAt = time.Now()
	}
	p := mappers.ActivityToPersistence(a)
	_ = r.db.WithContext(ctx).Create(&p).Error
}

// ListByContact returns a contact's events newest-first, capped at limit.
func (r *ActivityRepo) ListByContact(ctx context.Context, contactID string, limit int) ([]domain.Activity, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var rows []pmodels.Activity
	if err := r.db.WithContext(ctx).
		Where("contact_id = ?", contactID).
		Order("occurred_at DESC").
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return mappers.ActivitiesToDomain(rows), nil
}

// ListByTicket returns a ticket's events newest-first, capped at limit.
func (r *ActivityRepo) ListByTicket(ctx context.Context, ticketID string, limit int) ([]domain.Activity, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var rows []pmodels.Activity
	if err := r.db.WithContext(ctx).
		Where("ticket_id = ?", ticketID).
		Order("occurred_at DESC").
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return mappers.ActivitiesToDomain(rows), nil
}
