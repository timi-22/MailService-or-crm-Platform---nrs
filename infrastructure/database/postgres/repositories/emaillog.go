package repositories

import (
	"context"
	"errors"
	"time"

	domain "email-service-app/business/_cores/models"
	dashboardcontracts "email-service-app/business/dashboard/_shared/contracts"
	"email-service-app/business/send/_shared/contracts"
	"email-service-app/infrastructure/database/postgres/mappers"
	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
)

// EmailLogRepo is the GORM-backed adapter for the send feature's email-log ports.
// The same concrete type backs CreateBatch (dispatch), the retry FindByID/
// ResetForRetry pair, the dashboard's CountAll summary, and the worker-only
// RecordResult write that transitions a queued row to its terminal outcome.
type EmailLogRepo struct {
	db *gorm.DB
}

// Compile-time proof the adapter satisfies every business-owned port it backs.
var (
	_ contracts.EmailLogRepo            = (*EmailLogRepo)(nil)
	_ contracts.EmailLogRetryRepo       = (*EmailLogRepo)(nil)
	_ dashboardcontracts.EmailLogReader = (*EmailLogRepo)(nil)
)

// NewEmailLogRepo adopts a live gorm handle.
func NewEmailLogRepo(db *gorm.DB) *EmailLogRepo {
	return &EmailLogRepo{db: db}
}

// emailLogInsertBatch sub-batches a bulk insert so one INSERT never exceeds
// PostgreSQL's 65535 bind-parameter ceiling: email_logs has ~28 columns, so 1,000
// rows ≈ 28k parameters — comfortably under the limit with headroom.
const emailLogInsertBatch = 1000

// CreateBatch bulk-inserts a chunk of queued email-log rows and writes each minted
// id + timestamps back onto the corresponding slice element. The dispatch producer
// feeds one ≤20,000-recipient chunk at a time; this sub-batches the INSERT itself.
func (r *EmailLogRepo) CreateBatch(ctx context.Context, logs []*domain.EmailLog) error {
	if len(logs) == 0 {
		return nil
	}
	ps := make([]pmodels.EmailLog, len(logs))
	for i, l := range logs {
		ps[i] = mappers.EmailLogToPersistence(*l)
	}
	if err := r.db.WithContext(ctx).CreateInBatches(&ps, emailLogInsertBatch).Error; err != nil {
		return err
	}
	for i := range ps {
		*logs[i] = mappers.EmailLogToDomain(ps[i])
	}
	return nil
}

// FindByID loads one email-log row by primary key for the retry use-case (which
// rebuilds the send job from it). A miss maps the GORM not-found onto the boundary
// sentinel contracts.ErrLogNotFound so the use-case never sees a driver error.
func (r *EmailLogRepo) FindByID(ctx context.Context, id string) (domain.EmailLog, error) {
	var p pmodels.EmailLog
	if err := r.db.WithContext(ctx).First(&p, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.EmailLog{}, contracts.ErrLogNotFound
		}
		return domain.EmailLog{}, err
	}
	return mappers.EmailLogToDomain(p), nil
}

// ResetForRetry returns a failed row to "queued" and clears its failure outcome
// (the boolean flags + error_reason + smtp_code) so a re-queued job reprocesses it
// cleanly. A map update is used so the false/zero values are actually written (a
// struct update would skip them).
func (r *EmailLogRepo) ResetForRetry(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&pmodels.EmailLog{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":       domain.EmailStatusQueued,
			"failed":       false,
			"bounced":      false,
			"delivered":    false,
			"error_reason": "",
			"smtp_code":    0,
		}).Error
}

// RecordResult persists the outcome of one worker send attempt. It writes the
// status, smtp_code, error_reason and sent_at, then derives the bounced / failed
// flags from the status string. It deliberately does NOT set delivered/delivered_at:
// a successful send only proves the gateway accepted the message, so delivery is now
// confirmed solely by the open-tracking pixel (RecordOpen) or a link click
// (RecordClick). This is the worker-side counterpart to Create — it is not part of
// the business-owned EmailLogRepo port (only the worker runtime needs it), so it
// lives on the concrete adapter alone.
func (r *EmailLogRepo) RecordResult(ctx context.Context, emailLogID, status string, smtpCode int, errorText string) error {
	now := time.Now()
	updates := map[string]interface{}{
		"status":       status,
		"smtp_code":    smtpCode,
		"error_reason": errorText,
		"sent_at":      &now,
	}

	switch status {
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

// CountAll returns a user's all-time email send/deliver/click counts — the headline
// behind the dashboard cards. Sent counts every dispatched row (sent_at set); Delivered
// counts rows whose open pixel (or a click) fired; Clicked is the click subtotal. Both
// Delivered and Clicked are boolean-flag subtotals. One grouped aggregate query, no row
// materialisation, so it scales with a bulk-email log.
func (r *EmailLogRepo) CountAll(ctx context.Context, userID string) (domain.DeliveryCounts, error) {
	var c domain.DeliveryCounts
	err := r.db.WithContext(ctx).
		Model(&pmodels.EmailLog{}).
		Where("user_id = ? AND sent_at IS NOT NULL", userID).
		Select(`COUNT(*) AS sent, ` +
			`COUNT(*) FILTER (WHERE delivered) AS delivered, ` +
			`COUNT(*) FILTER (WHERE clicked) AS clicked`).
		Scan(&c).Error
	return c, err
}
