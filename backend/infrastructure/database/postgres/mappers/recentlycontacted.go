package mappers

import (
	domain "email-service-app/business/_cores/models"
	pmodels "email-service-app/infrastructure/database/postgres/models"
)

// RecentlyContactedToDomain converts a persistence row into its domain twin.
func RecentlyContactedToDomain(p pmodels.RecentlyContacted) domain.RecentlyContacted {
	return domain.RecentlyContacted{
		BaseModel: domain.BaseModel{
			ID:        p.ID,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		},
		UserID:          p.UserID,
		OfficeID:        p.OfficeID,
		RecipientEmail:  p.RecipientEmail,
		RecipientTaxID:  p.RecipientTaxID,
		LastContactedAt: p.LastContactedAt,
		SentCount:       p.SentCount,
	}
}

// RecentlyContactedListToDomain converts a slice of persistence rows into domain
// twins.
func RecentlyContactedListToDomain(ps []pmodels.RecentlyContacted) []domain.RecentlyContacted {
	out := make([]domain.RecentlyContacted, len(ps))
	for i, p := range ps {
		out[i] = RecentlyContactedToDomain(p)
	}
	return out
}
