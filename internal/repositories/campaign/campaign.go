// internal/repositories/campaign/campaign.go
package campaign_repo

import (
	"context"
	"errors"
	"time"

	"email-service-app/models"

	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) FindByID(ctx context.Context, id string) (*models.Campaign, error) {
	var c models.Campaign
	err := r.db.WithContext(ctx).First(&c, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("campaign not found")
	}
	return &c, err
}

// List returns campaigns for a user, paginated.
func (r *Repository) List(ctx context.Context, userID string, page, limit int, status, _, _ string) ([]models.Campaign, int64, error) {
	var cs []models.Campaign
	var total int64
	q := r.db.WithContext(ctx).Model(&models.Campaign{}).Where("user_id = ?", userID)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Order("queued_at DESC").Offset((page-1)*limit).Limit(limit).Find(&cs).Error
	return cs, total, err
}

// Create inserts a new campaign.
func (r *Repository) Create(ctx context.Context, c *models.Campaign) error {
	return r.db.WithContext(ctx).Create(c).Error
}

// Update saves the full campaign.
func (r *Repository) Update(ctx context.Context, c *models.Campaign) error {
	return r.db.WithContext(ctx).Save(c).Error
}

// Delete removes a campaign by ID.
func (r *Repository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.Campaign{}, "id = ?", id).Error
}

// IncrementSentCount atomically bumps sent_count and marks status "sending".
func (r *Repository) IncrementSentCount(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&models.Campaign{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"sent_count": gorm.Expr("sent_count + 1"),
			"status":     "sending",
		}).Error
}

// MarkDone sets status="done" and completed_at on a campaign.
func (r *Repository) MarkDone(ctx context.Context, id string) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&models.Campaign{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":       "done",
			"completed_at": &now,
		}).Error
}

// FindScheduled is kept for compatibility — not used in v3.
func (r *Repository) FindScheduled(ctx context.Context) ([]models.Campaign, error) {
	return nil, nil
}

// ListForUser is the simplified v3 list (no role/office scoping).
func (r *Repository) ListForUser(ctx context.Context, userID string, page, limit int) ([]models.Campaign, int64, error) {
	return r.List(ctx, userID, page, limit, "", "", "")
}
