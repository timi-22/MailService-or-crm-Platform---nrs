// internal/repositories/user/user.go
package user_repo

import (
	"context"
	"errors"
	"time"

	"email-service-app/models"

	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) *Repository { return &Repository{db: db} }

// FindByID returns a non-deleted user by ID.
func (r *Repository) FindByID(ctx context.Context, id string) (*models.User, error) {
	var u models.User
	err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_account = false", id).
		First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("user not found")
	}
	return &u, err
}

// FindByEmail returns a non-deleted user by email.
func (r *Repository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var u models.User
	err := r.db.WithContext(ctx).
		Where("LOWER(email) = LOWER(?) AND deleted_account = false", email).
		First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("user not found")
	}
	return &u, err
}

// FindByEmailIncludingDeleted returns a user regardless of deleted status.
// Used by invite flow to detect and reactivate previously deleted accounts.
func (r *Repository) FindByEmailIncludingDeleted(ctx context.Context, email string) (*models.User, error) {
	var u models.User
	err := r.db.WithContext(ctx).
		Where("LOWER(email) = LOWER(?)", email).
		First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("user not found")
	}
	return &u, err
}

// Create inserts a new user.
func (r *Repository) Create(ctx context.Context, u *models.User) error {
	return r.db.WithContext(ctx).Create(u).Error
}

// Update saves all fields.
func (r *Repository) Update(ctx context.Context, u *models.User) error {
	return r.db.WithContext(ctx).Save(u).Error
}

// SoftDelete marks a user as deleted. The row stays for audit.
func (r *Repository) SoftDelete(ctx context.Context, userID, confirmationMessage string) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", userID).
		Updates(map[string]interface{}{
			"deleted_account":  true,
			"deletion_message": confirmationMessage,
			"deleted_at":       &now,
		}).Error
}

// Reactivate reverses a soft-delete. Used when a deleted user is re-invited.
func (r *Repository) Reactivate(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", userID).
		Updates(map[string]interface{}{
			"deleted_account":  false,
			"deletion_message": nil,
			"deleted_at":       nil,
		}).Error
}

// UpdateProfile updates editable profile fields.
func (r *Repository) UpdateProfile(ctx context.Context, userID string, rank, unit, taxOffice, isHead string) error {
	updates := map[string]interface{}{}
	if rank != ""      { updates["rank"] = rank }
	if unit != ""      { updates["unit"] = unit }
	if taxOffice != "" { updates["tax_office"] = taxOffice }
	if isHead == "YES" || isHead == "NO" { updates["is_head"] = isHead }
	if len(updates) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", userID).
		Updates(updates).Error
}

// ExistsByEmail checks if a non-deleted user exists with this email.
func (r *Repository) ExistsByEmail(ctx context.Context, email string) bool {
	var count int64
	r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("LOWER(email) = LOWER(?) AND deleted_account = false", email).
		Count(&count)
	return count > 0
}
