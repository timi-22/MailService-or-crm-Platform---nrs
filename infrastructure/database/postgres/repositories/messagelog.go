package repositories

import (
	"context"
	"errors"
	"time"

	domain "email-service-app/business/_cores/models"
	dashboardcontracts "email-service-app/business/dashboard/_shared/contracts"
	sendcontracts "email-service-app/business/send/_shared/contracts"
	"email-service-app/infrastructure/database/postgres/mappers"
	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
)

// MessageLogRepo is the GORM-backed adapter for the per-recipient SMS/RCS delivery
// rows — the sibling of EmailLogRepo. Email keeps its own email_logs table; this
// backs message_logs, sharing the Campaign parent.
type MessageLogRepo struct {
	db *gorm.DB
}

// Compile-time proof the adapter satisfies both business-owned ports it backs:
// the send feature's write/read port and the dashboard's SMS-summary read port.
var (
	_ sendcontracts.MessageLogRepo        = (*MessageLogRepo)(nil)
	_ sendcontracts.MessageLogRetryRepo   = (*MessageLogRepo)(nil)
	_ dashboardcontracts.MessageLogReader = (*MessageLogRepo)(nil)
)

// NewMessageLogRepo adopts a live gorm handle.
func NewMessageLogRepo(db *gorm.DB) *MessageLogRepo { return &MessageLogRepo{db: db} }

// messageLogInsertBatch sub-batches a bulk insert so one INSERT never exceeds
// PostgreSQL's 65535 bind-parameter ceiling: message_logs has ~22 columns, so
// 1,000 rows ≈ 22k parameters — comfortably under the limit with headroom.
const messageLogInsertBatch = 1000

// CreateBatch bulk-inserts a chunk of queued message-log rows and writes each
// minted id + timestamps back onto the corresponding slice element. The dispatch
// producer feeds one ≤20,000-recipient chunk at a time; this sub-batches the
// INSERT itself.
func (r *MessageLogRepo) CreateBatch(ctx context.Context, logs []*domain.MessageLog) error {
	if len(logs) == 0 {
		return nil
	}
	ps := make([]pmodels.MessageLog, len(logs))
	for i, l := range logs {
		ps[i] = mappers.MessageLogToPersistence(*l)
	}
	if err := r.db.WithContext(ctx).CreateInBatches(&ps, messageLogInsertBatch).Error; err != nil {
		return err
	}
	for i := range ps {
		*logs[i] = mappers.MessageLogToDomain(ps[i])
	}
	return nil
}

// RecordResult updates a row after a send attempt, stamping the matching timestamp
// for sent/delivered/read terminal states.
func (r *MessageLogRepo) RecordResult(ctx context.Context, id, status, providerMessageID string, segments int, failed bool, errReason string) error {
	updates := map[string]interface{}{
		"status":              status,
		"failed":              failed,
		"error_reason":        errReason,
		"provider_message_id": providerMessageID,
		"segments":            segments,
	}
	now := time.Now()
	switch status {
	case domain.MsgStatusSent:
		updates["sent_at"] = &now
	case domain.MsgStatusDelivered:
		updates["delivered_at"] = &now
	case domain.MsgStatusRead:
		updates["read_at"] = &now
	}
	return r.db.WithContext(ctx).
		Model(&pmodels.MessageLog{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// FindByID loads one message-log row by primary key for the retry use-case (which
// rebuilds the send job from it). A miss maps the GORM not-found onto the boundary
// sentinel sendcontracts.ErrLogNotFound so the use-case never sees a driver error.
func (r *MessageLogRepo) FindByID(ctx context.Context, id string) (domain.MessageLog, error) {
	var p pmodels.MessageLog
	if err := r.db.WithContext(ctx).First(&p, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.MessageLog{}, sendcontracts.ErrLogNotFound
		}
		return domain.MessageLog{}, err
	}
	return mappers.MessageLogToDomain(p), nil
}

// ResetForRetry returns a failed row to "queued" and clears its failure outcome
// (the failed flag + error_reason) so a re-queued job reprocesses it cleanly. A map
// update is used so the false/zero values are actually written (a struct update
// would skip them).
func (r *MessageLogRepo) ResetForRetry(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&pmodels.MessageLog{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":       domain.MsgStatusQueued,
			"failed":       false,
			"error_reason": "",
		}).Error
}

// ListByCampaign returns one page of a campaign's message logs (newest first) plus
// the total count.
func (r *MessageLogRepo) ListByCampaign(ctx context.Context, campaignID string, page, limit int) ([]domain.MessageLog, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	q := r.db.WithContext(ctx).Model(&pmodels.MessageLog{}).Where("campaign_id = ?", campaignID)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []pmodels.MessageLog
	if err := q.Order("created_at DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	var out []domain.MessageLog
	for _, p := range rows {
		out = append(out, mappers.MessageLogToDomain(p))
	}
	return out, total, nil
}

// CountSentAll returns how many SMS/RCS messages a user has actually sent — rows
// that progressed past the queue to a sent/delivered/read state (failures and
// still-queued rows excluded). Backs the dashboard's "SMS sent" summary card.
func (r *MessageLogRepo) CountSentAll(ctx context.Context, userID string) (int, error) {
	var n int64
	err := r.db.WithContext(ctx).
		Model(&pmodels.MessageLog{}).
		Where("user_id = ? AND status IN ?", userID,
			[]string{domain.MsgStatusSent, domain.MsgStatusDelivered, domain.MsgStatusRead}).
		Count(&n).Error
	return int(n), err
}
