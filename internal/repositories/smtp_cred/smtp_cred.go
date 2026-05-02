// internal/repositories/smtp_cred/smtp_cred.go
package smtp_cred_repo

import (
	"context"
	"errors"

	"email-service-app/models"

	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) *Repository { return &Repository{db: db} }

// FindByID returns one credential by primary key.
func (r *Repository) FindByID(ctx context.Context, id string) (*models.SmtpCredential, error) {
	var c models.SmtpCredential
	err := r.db.WithContext(ctx).First(&c, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("smtp credential not found")
	}
	return &c, err
}

// FindDefault returns the is_default=true credential for the given user,
// or the first active credential as a fallback.
func (r *Repository) FindDefault(ctx context.Context, userID string) (*models.SmtpCredential, error) {
	var c models.SmtpCredential
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND is_default = true", userID).
		First(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = r.db.WithContext(ctx).Where("user_id = ?", userID).First(&c).Error
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("no smtp credential found for user")
	}
	return &c, err
}

// FindBySenderID fetches a credential by its ID (used by dispatch).
func (r *Repository) FindBySenderID(ctx context.Context, senderID string) (*models.SmtpCredential, error) {
	return r.FindByID(ctx, senderID)
}

// List returns all credentials ordered by is_default DESC, sent_count DESC.
// Backend fields (password, etc.) are present but json:"-" prevents leakage.
func (r *Repository) List(ctx context.Context) ([]models.SmtpCredential, error) {
	var creds []models.SmtpCredential
	err := r.db.WithContext(ctx).Order("is_default DESC, sent_count DESC").Find(&creds).Error
	return creds, err
}

// ListByUser returns credentials scoped to a specific user.
func (r *Repository) ListByUser(ctx context.Context, userID string) ([]models.SmtpCredential, error) {
	var creds []models.SmtpCredential
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("is_default DESC, sent_count DESC").
		Find(&creds).Error
	return creds, err
}

// Create inserts a new credential.
func (r *Repository) Create(ctx context.Context, c *models.SmtpCredential) error {
	return r.db.WithContext(ctx).Create(c).Error
}

// Update saves the full credential.
func (r *Repository) Update(ctx context.Context, c *models.SmtpCredential) error {
	return r.db.WithContext(ctx).Save(c).Error
}

// Delete removes a credential by ID.
func (r *Repository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.SmtpCredential{}, "id = ?", id).Error
}

// IncrementSentCount atomically bumps sent_count on a credential.
func (r *Repository) IncrementSentCount(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&models.SmtpCredential{}).
		Where("id = ?", id).
		UpdateColumn("sent_count", gorm.Expr("sent_count + 1")).Error
}

// ClearDefaults sets is_default=false on every credential for the given user.
// Called before marking a new credential as default to keep the invariant
// that at most one credential per user has is_default=true.
func (r *Repository) ClearDefaults(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).
		Model(&models.SmtpCredential{}).
		Where("user_id = ?", userID).
		UpdateColumn("is_default", false).Error
}

// TopSendersByUser returns the top N credentials for a user by sent_count.
// Used by the dashboard email-addresses widget.
func (r *Repository) TopSendersByUser(ctx context.Context, userID string, limit int) ([]models.SmtpCredential, error) {
	var creds []models.SmtpCredential
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("sent_count DESC").
		Limit(limit).
		Find(&creds).Error
	return creds, err
}

// TopSendersGlobal returns the top N credentials across all users.
// Used only when user is super admin.
func (r *Repository) TopSendersGlobal(ctx context.Context, limit int) ([]models.SmtpCredential, error) {
	var creds []models.SmtpCredential
	err := r.db.WithContext(ctx).
		Order("sent_count DESC").
		Limit(limit).
		Find(&creds).Error
	return creds, err
}
