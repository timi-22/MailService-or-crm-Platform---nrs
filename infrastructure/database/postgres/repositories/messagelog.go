package repositories

import (
	"context"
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
	_ dashboardcontracts.MessageLogReader = (*MessageLogRepo)(nil)
)

// NewMessageLogRepo adopts a live gorm handle.
func NewMessageLogRepo(db *gorm.DB) *MessageLogRepo { return &MessageLogRepo{db: db} }

// Create inserts a new message-log row (status "queued") and writes the minted id
// + timestamps back.
func (r *MessageLogRepo) Create(ctx context.Context, l *domain.MessageLog) error {
	p := mappers.MessageLogToPersistence(*l)
	if err := r.db.WithContext(ctx).Create(&p).Error; err != nil {
		return err
	}
	*l = mappers.MessageLogToDomain(p)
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
