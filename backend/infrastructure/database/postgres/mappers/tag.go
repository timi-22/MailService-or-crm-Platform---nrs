package mappers

import (
	domain "email-service-app/business/_cores/models"
	pmodels "email-service-app/infrastructure/database/postgres/models"
)

// TagToDomain converts a persistence row into its domain twin.
func TagToDomain(p pmodels.Tag) domain.Tag {
	return domain.Tag{
		BaseModel: domain.BaseModel{
			ID:        p.ID,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		},
		Name:        p.Name,
		Color:       p.Color,
		Description: p.Description,
		OwnerID:     p.OwnerID,
		UsageCount:  p.UsageCount,
	}
}

// TagToPersistence converts a domain tag into its persistence twin.
func TagToPersistence(d domain.Tag) pmodels.Tag {
	return pmodels.Tag{
		BaseModel: pmodels.BaseModel{
			ID:        d.ID,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
		},
		Name:        d.Name,
		Color:       d.Color,
		Description: d.Description,
		OwnerID:     d.OwnerID,
		UsageCount:  d.UsageCount,
	}
}

// TagsToDomain converts a slice of persistence rows into domain twins.
func TagsToDomain(ps []pmodels.Tag) []domain.Tag {
	out := make([]domain.Tag, len(ps))
	for i, p := range ps {
		out[i] = TagToDomain(p)
	}
	return out
}
