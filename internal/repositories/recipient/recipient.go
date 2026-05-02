// internal/repositories/recipient/recipient.go
package recipient_repo

import (
	"context"
	"errors"

	"email-service-app/models"

	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) *Repository { return &Repository{db: db} }

// FindByID returns a recipient by primary key.
func (r *Repository) FindByID(ctx context.Context, id string) (*models.Recipient, error) {
	var rec models.Recipient
	err := r.db.WithContext(ctx).First(&rec, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("recipient not found")
	}
	return &rec, err
}

// FindByEmail returns a recipient by email address.
func (r *Repository) FindByEmail(ctx context.Context, email string) (*models.Recipient, error) {
	var rec models.Recipient
	err := r.db.WithContext(ctx).Where("LOWER(email) = LOWER(?)", email).First(&rec).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("recipient not found")
	}
	return &rec, err
}

// Search searches recipients by email, params->>'1stparam' (name), or params->>'2ndparam' (TIN).
// Matches the mock's /send-email/search-recipients logic exactly.
func (r *Repository) Search(ctx context.Context, q string, limit int) ([]models.Recipient, error) {
	var recipients []models.Recipient
	db := r.db.WithContext(ctx)
	if q != "" {
		pattern := "%" + q + "%"
		db = db.Where(
			"email ILIKE ? OR params->>'1stparam' ILIKE ? OR params->>'2ndparam' ILIKE ?",
			pattern, pattern, pattern,
		)
	}
	err := db.Order("params->>'1stparam' ASC").Limit(limit).Find(&recipients).Error
	return recipients, err
}

// Create inserts a new recipient.
func (r *Repository) Create(ctx context.Context, rec *models.Recipient) error {
	return r.db.WithContext(ctx).Create(rec).Error
}

// Update saves a recipient.
func (r *Repository) Update(ctx context.Context, rec *models.Recipient) error {
	return r.db.WithContext(ctx).Save(rec).Error
}

// Delete removes a recipient by ID.
func (r *Repository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.Recipient{}, "id = ?", id).Error
}

// Upsert inserts a recipient or updates their params if the email already exists.
func (r *Repository) Upsert(ctx context.Context, rec *models.Recipient) error {
	var existing models.Recipient
	err := r.db.WithContext(ctx).Where("LOWER(email) = LOWER(?)", rec.Email).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return r.db.WithContext(ctx).Create(rec).Error
	}
	if err != nil {
		return err
	}
	existing.Params = rec.Params
	return r.db.WithContext(ctx).Save(&existing).Error
}
