package mappers

import (
	domain "email-service-app/business/_cores/models"
	pmodels "email-service-app/infrastructure/database/postgres/models"
)

// ContactToDomain converts a persistence row into its domain twin.
func ContactToDomain(p pmodels.Contact) domain.Contact {
	return domain.Contact{
		BaseModel: domain.BaseModel{
			ID:        p.ID,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		},
		OwnerID:          p.OwnerID,
		FullName:         p.FullName,
		Email:            p.Email,
		Phone:            p.Phone,
		TIN:              p.TIN,
		Company:          p.Company,
		Title:            p.Title,
		TaxOffice:        p.TaxOffice,
		State:            p.State,
		Address:          p.Address,
		ContactType:      p.ContactType,
		Status:           p.Status,
		PreferredChannel: p.PreferredChannel,
		Tags:             []string(p.Tags),
		Source:           p.Source,
		Summary:          p.Summary,
		LastContactedAt:  p.LastContactedAt,
		CreatedBy:        p.CreatedBy,
	}
}

// ContactToPersistence converts a domain contact into its persistence twin.
func ContactToPersistence(d domain.Contact) pmodels.Contact {
	return pmodels.Contact{
		BaseModel: pmodels.BaseModel{
			ID:        d.ID,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
		},
		OwnerID:          d.OwnerID,
		FullName:         d.FullName,
		Email:            d.Email,
		Phone:            d.Phone,
		TIN:              d.TIN,
		Company:          d.Company,
		Title:            d.Title,
		TaxOffice:        d.TaxOffice,
		State:            d.State,
		Address:          d.Address,
		ContactType:      d.ContactType,
		Status:           d.Status,
		PreferredChannel: d.PreferredChannel,
		Tags:             pmodels.StringSlice(d.Tags),
		Source:           d.Source,
		Summary:          d.Summary,
		LastContactedAt:  d.LastContactedAt,
		CreatedBy:        d.CreatedBy,
	}
}

// ContactsToDomain converts a slice of persistence rows into domain twins.
func ContactsToDomain(ps []pmodels.Contact) []domain.Contact {
	out := make([]domain.Contact, len(ps))
	for i, p := range ps {
		out[i] = ContactToDomain(p)
	}
	return out
}
