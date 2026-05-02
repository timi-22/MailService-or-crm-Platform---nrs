// internal/repositories/attachment/attachment.go

package attachment_repo

import (
	"context"

	"email-service-app/models"

	"gorm.io/gorm"
)

// Repository provides database access for attachment metadata.
type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, a *models.Attachment) error {
	return r.db.WithContext(ctx).Create(a).Error
}

func (r *Repository) FindByCampaign(ctx context.Context, campaignID string) ([]models.Attachment, error) {
	var out []models.Attachment
	err := r.db.WithContext(ctx).Where("campaign_id = ?", campaignID).Find(&out).Error
	return out, err
}

func (r *Repository) FindByEmailLog(ctx context.Context, emailLogID string) ([]models.Attachment, error) {
	var out []models.Attachment
	err := r.db.WithContext(ctx).Where("email_log_id = ?", emailLogID).Find(&out).Error
	return out, err
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.Attachment{}, "id = ?", id).Error
}
