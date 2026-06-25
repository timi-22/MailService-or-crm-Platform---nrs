package repositories

import (
	"context"

	domain "email-service-app/business/_cores/models"
	"email-service-app/business/send/_shared/contracts"
	"email-service-app/infrastructure/database/postgres/mappers"
	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
)

// RecipientRepo is the GORM-backed adapter for the send feature's recipient
// search port.
type RecipientRepo struct {
	db *gorm.DB
}

// Compile-time proof the adapter satisfies the business-owned port.
var _ contracts.RecipientRepo = (*RecipientRepo)(nil)

// NewRecipientRepo adopts a live gorm handle.
func NewRecipientRepo(db *gorm.DB) *RecipientRepo {
	return &RecipientRepo{db: db}
}

// Search matches recipients by email, name (params->>'1stparam') or TIN
// (params->>'2ndparam'), ordered by name ascending and capped at limit.
func (r *RecipientRepo) Search(ctx context.Context, query string, limit int) ([]domain.Recipient, error) {
	var rows []pmodels.Recipient
	db := r.db.WithContext(ctx)
	if query != "" {
		pattern := "%" + query + "%"
		db = db.Where(
			"email ILIKE ? OR params->>'1stparam' ILIKE ? OR params->>'2ndparam' ILIKE ?",
			pattern, pattern, pattern,
		)
	}
	if err := db.Order("params->>'1stparam' ASC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	return mappers.RecipientsToDomain(rows), nil
}
