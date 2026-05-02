// internal/repositories/template/template.go
package template_repo

import (
	"context"
	"errors"

	"email-service-app/models"

	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) *Repository { return &Repository{db: db} }

// FindByID returns a template by primary key.
func (r *Repository) FindByID(ctx context.Context, id string) (*models.EmailTemplate, error) {
	var t models.EmailTemplate
	err := r.db.WithContext(ctx).First(&t, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("template not found")
	}
	return &t, err
}

// ListByScope returns templates filtered by scope.
//   - scope = "all"      → system templates + user's personal templates
//   - scope = "system"   → only system templates
//   - scope = "personal" → only this user's personal templates
func (r *Repository) ListByScope(ctx context.Context, userID, scope string) ([]models.EmailTemplate, error) {
	var ts []models.EmailTemplate
	q := r.db.WithContext(ctx).Model(&models.EmailTemplate{})
	switch scope {
	case "system":
		q = q.Where("scope = 'system'")
	case "personal":
		q = q.Where("scope = 'personal' AND user_id = ?", userID)
	default: // "all"
		q = q.Where("scope = 'system' OR (scope = 'personal' AND user_id = ?)", userID)
	}
	err := q.Order("usage_count DESC, created_at DESC").Find(&ts).Error
	return ts, err
}

// Create inserts a new template.
func (r *Repository) Create(ctx context.Context, t *models.EmailTemplate) error {
	return r.db.WithContext(ctx).Create(t).Error
}

// Update saves a template (full update).
func (r *Repository) Update(ctx context.Context, t *models.EmailTemplate) error {
	return r.db.WithContext(ctx).Save(t).Error
}

// Delete permanently removes a template.
func (r *Repository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.EmailTemplate{}, "id = ?", id).Error
}

// IncrementUsage atomically bumps usage_count.
func (r *Repository) IncrementUsage(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&models.EmailTemplate{}).
		Where("id = ?", id).
		UpdateColumn("usage_count", gorm.Expr("usage_count + 1")).Error
}
