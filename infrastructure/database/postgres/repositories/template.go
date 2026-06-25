// Package repositories holds the concrete GORM adapters that satisfy the
// feature-owned persistence ports declared in business. Each adapter speaks the
// domain model on its public surface and maps to the persistence twin internally.
package repositories

import (
	"context"
	"errors"

	domain "email-service-app/business/_cores/models"
	"email-service-app/business/template/_shared/contracts"
	"email-service-app/infrastructure/database/postgres/mappers"
	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
)

// TemplateRepo is the GORM-backed adapter for the template feature's persistence
// port. It maps gorm.ErrRecordNotFound onto contracts.ErrTemplateNotFound so the
// use-cases never see a GORM type.
type TemplateRepo struct {
	db *gorm.DB
}

// Compile-time proof the adapter satisfies the business-owned port.
var _ contracts.TemplateRepo = (*TemplateRepo)(nil)

// NewTemplateRepo adopts a live gorm handle. The composition root reaches the
// raw handle through the wrapper (d.DB.DB) when constructing the repo.
func NewTemplateRepo(db *gorm.DB) *TemplateRepo {
	return &TemplateRepo{db: db}
}

// FindByID loads one template by primary key.
func (r *TemplateRepo) FindByID(ctx context.Context, id string) (domain.EmailTemplate, error) {
	var p pmodels.EmailTemplate
	err := r.db.WithContext(ctx).First(&p, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.EmailTemplate{}, contracts.ErrTemplateNotFound
	}
	if err != nil {
		return domain.EmailTemplate{}, err
	}
	return mappers.TemplateToDomain(p), nil
}

// ListByScope returns templates filtered by scope, ordered usage_count DESC,
// created_at DESC. It is the legacy email list: a channel filter restricts the
// result to email/legacy rows so the seeded sms/rcs templates (which share this
// table) are excluded and GET /api/v1/templates stays byte-identical. Legacy rows
// predate the channel column and read back as "", so "" is included alongside
// "email". Custom templates are shared org-wide — there is no per-user filter, so
// everyone sees (and can delete) every custom template.
func (r *TemplateRepo) ListByScope(ctx context.Context, scope string) ([]domain.EmailTemplate, error) {
	var ps []pmodels.EmailTemplate
	q := r.db.WithContext(ctx).Model(&pmodels.EmailTemplate{})
	switch scope {
	case "system":
		q = q.Where("scope = 'system'").Where("channel IN ?", []string{"email", ""})
	case "custom":
		q = q.Where("scope = 'custom'").Where("channel IN ?", []string{"email", ""})
	default: // "all"
		q = q.Where("scope = 'system' OR scope = 'custom'").Where("channel IN ?", []string{"email", ""})
	}
	if err := q.Order("usage_count DESC, created_at DESC").Find(&ps).Error; err != nil {
		return nil, err
	}
	return mappers.TemplatesToDomain(ps), nil
}

// ListByScopeChannel mirrors ListByScope but filters to a single explicit channel
// (email | sms | rcs) instead of the email/legacy restriction. It backs the
// channel-aware GET /api/v1/templates/by-channel. Same ordering as ListByScope,
// and the same org-wide sharing: custom templates are visible to everyone.
func (r *TemplateRepo) ListByScopeChannel(ctx context.Context, scope, channel string) ([]domain.EmailTemplate, error) {
	var ps []pmodels.EmailTemplate
	q := r.db.WithContext(ctx).Model(&pmodels.EmailTemplate{})
	switch scope {
	case "system":
		q = q.Where("scope = 'system'")
	case "custom":
		q = q.Where("scope = 'custom'")
	default: // "all"
		q = q.Where("scope = 'system' OR scope = 'custom'")
	}
	q = q.Where("channel = ?", channel)
	if err := q.Order("usage_count DESC, created_at DESC").Find(&ps).Error; err != nil {
		return nil, err
	}
	return mappers.TemplatesToDomain(ps), nil
}

// CountByScope returns how many templates carry the given scope. The create
// use-case uses it (scope "custom") to enforce the global user-template cap.
func (r *TemplateRepo) CountByScope(ctx context.Context, scope string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&pmodels.EmailTemplate{}).
		Where("scope = ?", scope).
		Count(&count).Error
	return count, err
}

// Create inserts a new template and writes the minted id + timestamps back.
func (r *TemplateRepo) Create(ctx context.Context, t *domain.EmailTemplate) error {
	p := mappers.TemplateToPersistence(*t)
	if err := r.db.WithContext(ctx).Create(&p).Error; err != nil {
		return err
	}
	*t = mappers.TemplateToDomain(p)
	return nil
}

// Update persists a full save and writes the refreshed timestamps back.
func (r *TemplateRepo) Update(ctx context.Context, t *domain.EmailTemplate) error {
	p := mappers.TemplateToPersistence(*t)
	if err := r.db.WithContext(ctx).Save(&p).Error; err != nil {
		return err
	}
	*t = mappers.TemplateToDomain(p)
	return nil
}

// Delete permanently removes the template with this id.
func (r *TemplateRepo) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&pmodels.EmailTemplate{}, "id = ?", id).Error
}
