package mappers

import (
	domain "email-service-app/business/_cores/models"
	pmodels "email-service-app/infrastructure/database/postgres/models"
)

// RecipientToDomain converts a persistence row into its domain twin. Params is
// stored as JSONB and surfaces as a plain map on the domain side.
func RecipientToDomain(p pmodels.Recipient) domain.Recipient {
	return domain.Recipient{
		BaseModel: domain.BaseModel{
			ID:        p.ID,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		},
		Email:  p.Email,
		Params: map[string]interface{}(p.Params),
	}
}

// RecipientsToDomain converts a slice of persistence rows into domain twins.
func RecipientsToDomain(ps []pmodels.Recipient) []domain.Recipient {
	out := make([]domain.Recipient, len(ps))
	for i, p := range ps {
		out[i] = RecipientToDomain(p)
	}
	return out
}
