package mappers

import (
	domain "email-service-app/business/_cores/models"
	pmodels "email-service-app/infrastructure/database/postgres/models"
)

// ConsultantToDomain converts a persistence row into its domain twin.
func ConsultantToDomain(p pmodels.Consultant) domain.Consultant {
	return domain.Consultant{
		BaseModel: domain.BaseModel{
			ID:        p.ID,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		},
		OwnerID:         p.OwnerID,
		FullName:        p.FullName,
		Email:           p.Email,
		Phone:           p.Phone,
		TIN:             p.TIN,
		Firm:            p.Firm,
		Title:           p.Title,
		TaxOffice:       p.TaxOffice,
		State:           p.State,
		Address:         p.Address,
		Status:          p.Status,
		Source:          p.Source,
		Summary:         p.Summary,
		LastContactedAt: p.LastContactedAt,
		CreatedBy:       p.CreatedBy,
	}
}

// ConsultantToPersistence converts a domain consultant into its persistence twin.
func ConsultantToPersistence(d domain.Consultant) pmodels.Consultant {
	return pmodels.Consultant{
		BaseModel: pmodels.BaseModel{
			ID:        d.ID,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
		},
		OwnerID:         d.OwnerID,
		FullName:        d.FullName,
		Email:           d.Email,
		Phone:           d.Phone,
		TIN:             d.TIN,
		Firm:            d.Firm,
		Title:           d.Title,
		TaxOffice:       d.TaxOffice,
		State:           d.State,
		Address:         d.Address,
		Status:          d.Status,
		Source:          d.Source,
		Summary:         d.Summary,
		LastContactedAt: d.LastContactedAt,
		CreatedBy:       d.CreatedBy,
	}
}

// ConsultantsToDomain converts a slice of persistence rows into domain twins.
func ConsultantsToDomain(ps []pmodels.Consultant) []domain.Consultant {
	out := make([]domain.Consultant, len(ps))
	for i, p := range ps {
		out[i] = ConsultantToDomain(p)
	}
	return out
}
