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

// TagRepo is the GORM-backed adapter for the tag catalogue.
type TagRepo struct {
	db *gorm.DB
}

var _ crmcontracts.TagRepo = (*TagRepo)(nil)

// NewTagRepo adopts a live gorm handle.
func NewTagRepo(db *gorm.DB) *TagRepo { return &TagRepo{db: db} }

// Create inserts a new tag and writes the minted id + timestamps back.
func (r *TagRepo) Create(ctx context.Context, t *domain.Tag) error {
	p := mappers.TagToPersistence(*t)
	if err := r.db.WithContext(ctx).Create(&p).Error; err != nil {
		return err
	}
	*t = mappers.TagToDomain(p)
	return nil
}

// Update persists every column of an existing tag.
func (r *TagRepo) Update(ctx context.Context, t *domain.Tag) error {
	p := mappers.TagToPersistence(*t)
	if err := r.db.WithContext(ctx).Save(&p).Error; err != nil {
		return err
	}
	*t = mappers.TagToDomain(p)
	return nil
}

// FindByID loads one tag, mapping a miss to ErrTagNotFound.
func (r *TagRepo) FindByID(ctx context.Context, id string) (domain.Tag, error) {
	var p pmodels.Tag
	err := r.db.WithContext(ctx).First(&p, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Tag{}, crmcontracts.ErrTagNotFound
	}
	if err != nil {
		return domain.Tag{}, err
	}
	return mappers.TagToDomain(p), nil
}

// List returns the tags visible to a user: their own plus the shared/org tags
// (owner_id = ""), ordered by name. A blank ownerID returns every tag.
func (r *TagRepo) List(ctx context.Context, ownerID string) ([]domain.Tag, error) {
	tx := r.db.WithContext(ctx).Model(&pmodels.Tag{})
	if ownerID != "" {
		tx = tx.Where("owner_id = ? OR owner_id = ''", ownerID)
	}
	var rows []pmodels.Tag
	if err := tx.Order("name ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	return mappers.TagsToDomain(rows), nil
}

// Delete removes a tag by id.
func (r *TagRepo) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&pmodels.Tag{}, "id = ?", id).Error
}
