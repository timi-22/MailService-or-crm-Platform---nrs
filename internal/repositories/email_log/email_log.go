// internal/repositories/email_log/email_log.go
package email_log_repo

import (
	"context"
	"errors"
	"time"

	"email-service-app/models"

	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) *Repository { return &Repository{db: db} }

// FindByID returns a log row by primary key.
func (r *Repository) FindByID(ctx context.Context, id string) (*models.EmailLog, error) {
	var l models.EmailLog
	err := r.db.WithContext(ctx).First(&l, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("email log not found")
	}
	return &l, err
}

// Create inserts a new email log row.
func (r *Repository) Create(ctx context.Context, l *models.EmailLog) error {
	return r.db.WithContext(ctx).Create(l).Error
}

// UpdateStatus updates the status + flags for a log row after SMTP completes.
func (r *Repository) UpdateStatus(ctx context.Context, id, status string, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).
		Model(&models.EmailLog{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// List returns paginated email logs for a user, newest first.
func (r *Repository) List(ctx context.Context, userID string, page, limit int) ([]models.EmailLog, int64, error) {
	var logs []models.EmailLog
	var total int64
	q := r.db.WithContext(ctx).Model(&models.EmailLog{}).Where("user_id = ?", userID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Order("sent_at DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&logs).Error
	return logs, total, err
}

// ListSince returns all logs for a user since a given time (for metrics).
func (r *Repository) ListSince(ctx context.Context, userID string, since time.Time) ([]models.EmailLog, error) {
	var logs []models.EmailLog
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND sent_at >= ?", userID, since).
		Order("sent_at DESC").
		Find(&logs).Error
	return logs, err
}

// RecentEvents returns the N most recent log entries for a user (event-logs panel).
func (r *Repository) RecentEvents(ctx context.Context, userID string, limit int) ([]models.EmailLog, error) {
	var logs []models.EmailLog
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("sent_at DESC").
		Limit(limit).
		Find(&logs).Error
	return logs, err
}

// CountNonDelivered returns the number of times an email address has had
// a bounced=true OR (delivered=false AND failed=true) outcome across all
// campaigns in our system. Used by the validation service to flag addresses
// that have repeatedly failed delivery (threshold: >= 3).
func (r *Repository) CountNonDelivered(ctx context.Context, toAddress string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.EmailLog{}).
		Where("LOWER(to_address) = LOWER(?) AND (bounced = true OR failed = true)", toAddress).
		Count(&count).Error
	return count, err
}
