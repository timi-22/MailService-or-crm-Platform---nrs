package repositories

import (
	"context"
	"errors"

	domain "email-service-app/business/_cores/models"
	crmcontracts "email-service-app/business/crm/_shared/contracts"
	"email-service-app/infrastructure/database/postgres/mappers"
	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
)

// SegmentRepo is the GORM-backed adapter for saved audiences.
type SegmentRepo struct {
	db *gorm.DB
}

var _ crmcontracts.SegmentRepo = (*SegmentRepo)(nil)

// NewSegmentRepo adopts a live gorm handle.
func NewSegmentRepo(db *gorm.DB) *SegmentRepo { return &SegmentRepo{db: db} }

// Create inserts a new segment and writes the minted id + timestamps back.
func (r *SegmentRepo) Create(ctx context.Context, s *domain.Segment) error {
	p := mappers.SegmentToPersistence(*s)
	if err := r.db.WithContext(ctx).Create(&p).Error; err != nil {
		return err
	}
	*s = mappers.SegmentToDomain(p)
	return nil
}

// Update persists every column of an existing segment.
func (r *SegmentRepo) Update(ctx context.Context, s *domain.Segment) error {
	p := mappers.SegmentToPersistence(*s)
	if err := r.db.WithContext(ctx).Save(&p).Error; err != nil {
		return err
	}
	*s = mappers.SegmentToDomain(p)
	return nil
}

// FindByID loads one segment, mapping a miss to ErrSegmentNotFound.
func (r *SegmentRepo) FindByID(ctx context.Context, id string) (domain.Segment, error) {
	var p pmodels.Segment
	err := r.db.WithContext(ctx).First(&p, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Segment{}, crmcontracts.ErrSegmentNotFound
	}
	if err != nil {
		return domain.Segment{}, err
	}
	return mappers.SegmentToDomain(p), nil
}

// List returns a user's segments plus the shared/org ones, newest first.
func (r *SegmentRepo) List(ctx context.Context, ownerID string) ([]domain.Segment, error) {
	tx := r.db.WithContext(ctx).Model(&pmodels.Segment{})
	if ownerID != "" {
		tx = tx.Where("owner_id = ? OR owner_id = ''", ownerID)
	}
	var rows []pmodels.Segment
	if err := tx.Order("created_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	return mappers.SegmentsToDomain(rows), nil
}

// Delete removes a segment by id.
func (r *SegmentRepo) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&pmodels.Segment{}, "id = ?", id).Error
}
