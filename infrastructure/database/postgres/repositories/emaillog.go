package repositories

import (
	"context"
	"time"

	domain "email-service-app/business/_cores/models"
	dashboardcontracts "email-service-app/business/dashboard/_shared/contracts"
	pastemailscontracts "email-service-app/business/pastemails/_shared/contracts"
	"email-service-app/business/send/_shared/contracts"
	"email-service-app/infrastructure/database/postgres/mappers"
	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
)

// EmailLogRepo is the GORM-backed adapter for the send feature's email-log port.
// The same concrete type also backs the dashboard + pastemails read ports — the
// read methods below (List / CountAll) serve those views while the send port only
// needs Create. RecordResult is the worker-side write the delivery consumer calls
// to transition a queued row to its terminal outcome.
type EmailLogRepo struct {
	db *gorm.DB
}

// Compile-time proof the adapter satisfies every business-owned port it backs.
var (
	_ contracts.EmailLogRepo             = (*EmailLogRepo)(nil)
	_ dashboardcontracts.EmailLogReader  = (*EmailLogRepo)(nil)
	_ pastemailscontracts.EmailLogReader = (*EmailLogRepo)(nil)
)

// NewEmailLogRepo adopts a live gorm handle.
func NewEmailLogRepo(db *gorm.DB) *EmailLogRepo {
	return &EmailLogRepo{db: db}
}

// Create inserts a new email-log row and writes the minted id + timestamps back.
func (r *EmailLogRepo) Create(ctx context.Context, l *domain.EmailLog) error {
	p := mappers.EmailLogToPersistence(*l)
	if err := r.db.WithContext(ctx).Create(&p).Error; err != nil {
		return err
	}
	*l = mappers.EmailLogToDomain(p)
	return nil
}

// RecordResult persists the outcome of one worker send attempt. It writes the
// status, smtp_code, error_reason and sent_at, then derives the delivered / bounced
// / failed flags (and delivered_at) from the status string. This is the worker-side
// counterpart to Create — it is not part of the business-owned EmailLogRepo port
// (only the worker runtime needs it), so it lives on the concrete adapter alone.
func (r *EmailLogRepo) RecordResult(ctx context.Context, emailLogID, status string, smtpCode int, errorText string) error {
	now := time.Now()
	updates := map[string]interface{}{
		"status":       status,
		"smtp_code":    smtpCode,
		"error_reason": errorText,
		"sent_at":      &now,
	}

	switch status {
	case "sent":
		updates["delivered"] = true
		updates["delivered_at"] = &now
	case "bounced_hard", "bounced_soft":
		updates["bounced"] = true
	case "deferred", "rejected", "failed":
		updates["failed"] = true
	}

	return r.db.WithContext(ctx).
		Model(&pmodels.EmailLog{}).
		Where("id = ?", emailLogID).
		Updates(updates).Error
}

// List returns one page of email logs (newest sent_at first) plus the total row
// count — the past-emails view — scoped to the caller's reachable offices via
// applyOfficeScope (NATIONAL → all; OFFICE/REGIONAL → office_id IN (…); none →
// no rows). The (office_id, sent_at DESC) index serves both the count and the
// ordered page.
func (r *EmailLogRepo) List(ctx context.Context, scope domain.OfficeScope, page, limit int) ([]domain.EmailLog, int64, error) {
	var rows []pmodels.EmailLog
	var total int64
	q := applyOfficeScope(r.db.WithContext(ctx).Model(&pmodels.EmailLog{}), scope, "office_id")
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("sent_at DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return mappers.EmailLogsToDomain(rows), total, nil
}

// CountAll returns a user's all-time email delivery outcome counts — the summary
// behind the dashboard cards. Sent counts every dispatched row (sent_at set);
// Delivered/Bounced/Failed are the boolean-flag subtotals. One grouped aggregate
// query, no row materialisation, so it scales with a bulk-email log.
func (r *EmailLogRepo) CountAll(ctx context.Context, userID string) (domain.DeliveryCounts, error) {
	var c domain.DeliveryCounts
	err := r.db.WithContext(ctx).
		Model(&pmodels.EmailLog{}).
		Where("user_id = ? AND sent_at IS NOT NULL", userID).
		Select(`COUNT(*) AS sent, ` +
			`COUNT(*) FILTER (WHERE delivered) AS delivered, ` +
			`COUNT(*) FILTER (WHERE bounced) AS bounced, ` +
			`COUNT(*) FILTER (WHERE failed) AS failed`).
		Scan(&c).Error
	return c, err
}
