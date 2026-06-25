package repositories

import (
	"context"
	"errors"

	domain "email-service-app/business/_cores/models"
	"email-service-app/business/send/_shared/contracts"
	"email-service-app/infrastructure/database/postgres/mappers"
	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
)

// AttachmentRepo is the GORM-backed adapter for the send feature's attachment
// port. It maps gorm.ErrRecordNotFound onto contracts.ErrAttachmentNotFound so
// the use-cases never see a GORM type.
type AttachmentRepo struct {
	db *gorm.DB
}

// Compile-time proof the adapter satisfies the business-owned port.
var _ contracts.AttachmentRepo = (*AttachmentRepo)(nil)

// NewAttachmentRepo adopts a live gorm handle.
func NewAttachmentRepo(db *gorm.DB) *AttachmentRepo {
	return &AttachmentRepo{db: db}
}

// Create inserts attachment metadata and writes the minted id + timestamps back.
func (r *AttachmentRepo) Create(ctx context.Context, a *domain.Attachment) error {
	p := mappers.AttachmentToPersistence(*a)
	if err := r.db.WithContext(ctx).Create(&p).Error; err != nil {
		return err
	}
	*a = mappers.AttachmentToDomain(p)
	return nil
}

// FindByCampaign returns every attachment row linked to a campaign.
func (r *AttachmentRepo) FindByCampaign(ctx context.Context, campaignID string) ([]domain.Attachment, error) {
	var rows []pmodels.Attachment
	if err := r.db.WithContext(ctx).Where("campaign_id = ?", campaignID).Find(&rows).Error; err != nil {
		return nil, err
	}
	return mappers.AttachmentsToDomain(rows), nil
}

// FindByID loads one attachment by primary key. A miss returns the zero
// Attachment and ErrAttachmentNotFound.
func (r *AttachmentRepo) FindByID(ctx context.Context, id string) (domain.Attachment, error) {
	var p pmodels.Attachment
	err := r.db.WithContext(ctx).First(&p, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Attachment{}, contracts.ErrAttachmentNotFound
	}
	if err != nil {
		return domain.Attachment{}, err
	}
	return mappers.AttachmentToDomain(p), nil
}

// LinkToCampaign sets campaign_id on a previously uploaded attachment.
func (r *AttachmentRepo) LinkToCampaign(ctx context.Context, attachmentID, campaignID string) error {
	return r.db.WithContext(ctx).
		Model(&pmodels.Attachment{}).
		Where("id = ?", attachmentID).
		UpdateColumn("campaign_id", campaignID).Error
}
