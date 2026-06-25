package repositories

import (
	"context"
	"errors"
	"time"

	domain "email-service-app/business/_cores/models"
	"email-service-app/business/identity/_shared/contracts"
	"email-service-app/infrastructure/database/postgres/mappers"
	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
)

// UserRepo is the GORM-backed adapter for the identity feature's persistence
// port. It maps gorm.ErrRecordNotFound onto contracts.ErrUserNotFound so the
// use-cases never see a GORM type.
type UserRepo struct {
	db *gorm.DB
}

// Compile-time proof the adapter satisfies the business-owned port.
var _ contracts.UserRepo = (*UserRepo)(nil)

// NewUserRepo adopts a live gorm handle. The composition root reaches the raw
// handle through the wrapper (d.DB.DB) when constructing the repo.
func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{db: db}
}

// FindByID loads one non-deleted user by primary key.
func (r *UserRepo) FindByID(ctx context.Context, id string) (domain.User, error) {
	var p pmodels.User
	err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_account = false", id).
		First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.User{}, contracts.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	return mappers.UserToDomain(p), nil
}

// FindByEmail loads one non-deleted user by email (case-insensitive).
func (r *UserRepo) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	var p pmodels.User
	err := r.db.WithContext(ctx).
		Where("LOWER(email) = LOWER(?) AND deleted_account = false", email).
		First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.User{}, contracts.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	return mappers.UserToDomain(p), nil
}

// FindByEmailIncludingDeleted loads a user regardless of deleted status.
func (r *UserRepo) FindByEmailIncludingDeleted(ctx context.Context, email string) (domain.User, error) {
	var p pmodels.User
	err := r.db.WithContext(ctx).
		Where("LOWER(email) = LOWER(?)", email).
		First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.User{}, contracts.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	return mappers.UserToDomain(p), nil
}

// FindFirst returns the earliest-created non-deleted user.
func (r *UserRepo) FindFirst(ctx context.Context) (domain.User, error) {
	var p pmodels.User
	err := r.db.WithContext(ctx).
		Where("deleted_account = false").
		Order("created_at ASC").
		First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.User{}, contracts.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	return mappers.UserToDomain(p), nil
}

// Create inserts a new user and writes the minted id + timestamps back.
func (r *UserRepo) Create(ctx context.Context, u *domain.User) error {
	p := mappers.UserToPersistence(*u)
	if err := r.db.WithContext(ctx).Create(&p).Error; err != nil {
		return err
	}
	*u = mappers.UserToDomain(p)
	return nil
}

// UpdateProfile updates only the editable, non-empty profile fields.
func (r *UserRepo) UpdateProfile(ctx context.Context, id, rank, unit, taxOffice, isHead string) error {
	updates := map[string]interface{}{}
	if rank != "" {
		updates["rank"] = rank
	}
	if unit != "" {
		updates["unit"] = unit
	}
	if taxOffice != "" {
		updates["tax_office"] = taxOffice
	}
	if isHead == "YES" || isHead == "NO" {
		updates["is_head"] = isHead
	}
	if len(updates) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).
		Model(&pmodels.User{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// SoftDelete flips deleted_account=true, stores the confirmation, stamps deleted_at.
func (r *UserRepo) SoftDelete(ctx context.Context, id, confirmationMessage string) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&pmodels.User{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"deleted_account":  true,
			"deletion_message": confirmationMessage,
			"deleted_at":       &now,
		}).Error
}

// Reactivate reverses a soft-delete.
func (r *UserRepo) Reactivate(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&pmodels.User{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"deleted_account":  false,
			"deletion_message": nil,
			"deleted_at":       nil,
		}).Error
}
