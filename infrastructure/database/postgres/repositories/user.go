package repositories

import (
	"context"
	"errors"
	"strings"
	"time"

	domain "email-service-app/business/_cores/models"
	"email-service-app/business/identity/_shared/contracts"
	userscontracts "email-service-app/business/users/_shared/contracts"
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

// Compile-time proof the adapter satisfies every business-owned port it backs:
// the identity feature's UserRepo and the users-management feature's Manager. No
// feature imports another; one adapter serves both.
var (
	_ contracts.UserRepo     = (*UserRepo)(nil)
	_ userscontracts.Manager = (*UserRepo)(nil)
)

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

// FindFirstByRole returns the earliest-created non-deleted user with the given
// admin flag. The dev-login bypass uses it so the login page can sign in as a
// seeded super admin or a seeded ordinary officer on demand.
func (r *UserRepo) FindFirstByRole(ctx context.Context, isSuperAdmin bool) (domain.User, error) {
	var p pmodels.User
	err := r.db.WithContext(ctx).
		Where("deleted_account = false AND is_superadmin = ?", isSuperAdmin).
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

// ─── users-management feature's Manager port ────────────────────────────────────

// List returns one page of the roster (newest-first) plus the unpaged total. The
// optional search term matches name / email / ir_no (case-insensitive). Deleted
// accounts are included so an admin can see (and re-add) them. The handler clamps
// page/limit, so this applies the offset window as given.
func (r *UserRepo) List(ctx context.Context, q userscontracts.Query) ([]domain.User, int64, error) {
	db := r.db.WithContext(ctx).Model(&pmodels.User{})
	if s := strings.TrimSpace(q.Search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		db = db.Where("LOWER(name) LIKE ? OR LOWER(email) LIKE ? OR LOWER(ir_no) LIKE ?", like, like, like)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (q.Page - 1) * q.Limit
	if offset < 0 {
		offset = 0
	}
	var rows []pmodels.User
	if err := db.Order("created_at DESC").Offset(offset).Limit(q.Limit).Find(&rows).Error; err != nil {
		return nil, 0, err
	}

	out := make([]domain.User, len(rows))
	for i, p := range rows {
		out[i] = mappers.UserToDomain(p)
	}
	return out, total, nil
}

// Get loads one user by id regardless of deleted status (an admin may inspect a
// removed account). A miss maps onto the management boundary ErrUserNotFound.
func (r *UserRepo) Get(ctx context.Context, id string) (domain.User, error) {
	var p pmodels.User
	err := r.db.WithContext(ctx).First(&p, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.User{}, userscontracts.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	return mappers.UserToDomain(p), nil
}

// Add inserts a new user and writes the minted id/timestamps back. A clash on the
// unique email maps onto ErrDuplicateUser.
func (r *UserRepo) Add(ctx context.Context, u domain.User) (domain.User, error) {
	p := mappers.UserToPersistence(u)
	if err := r.db.WithContext(ctx).Create(&p).Error; err != nil {
		msg := strings.ToLower(err.Error())
		if strings.Contains(msg, "unique") || strings.Contains(msg, "duplicate") {
			return domain.User{}, userscontracts.ErrDuplicateUser
		}
		return domain.User{}, err
	}
	return mappers.UserToDomain(p), nil
}

// SetSuperAdmin flips the admin flag and returns the refreshed row. Zero rows
// affected means the id does not exist, mapped onto ErrUserNotFound.
func (r *UserRepo) SetSuperAdmin(ctx context.Context, id string, isSuperAdmin bool) (domain.User, error) {
	res := r.db.WithContext(ctx).
		Model(&pmodels.User{}).
		Where("id = ?", id).
		UpdateColumn("is_superadmin", isSuperAdmin)
	if res.Error != nil {
		return domain.User{}, res.Error
	}
	if res.RowsAffected == 0 {
		return domain.User{}, userscontracts.ErrUserNotFound
	}
	return r.Get(ctx, id)
}

// Remove soft-deletes an active user, stamping the confirmation + deleted_at. The
// deleted_account=false guard means re-removing an already-removed account affects
// zero rows and returns ErrUserNotFound.
func (r *UserRepo) Remove(ctx context.Context, id, confirmationMessage string) error {
	now := time.Now()
	res := r.db.WithContext(ctx).
		Model(&pmodels.User{}).
		Where("id = ? AND deleted_account = false", id).
		Updates(map[string]interface{}{
			"deleted_account":  true,
			"deletion_message": confirmationMessage,
			"deleted_at":       &now,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return userscontracts.ErrUserNotFound
	}
	return nil
}
