package mappers

import (
	domain "email-service-app/business/_cores/models"
	pmodels "email-service-app/infrastructure/database/postgres/models"
)

// UserToDomain converts a persistence row into its domain twin.
func UserToDomain(p pmodels.User) domain.User {
	return domain.User{
		BaseModel: domain.BaseModel{
			ID:        p.ID,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		},
		Name:            p.Name,
		Email:           p.Email,
		IRNumber:        p.IRNumber,
		Rank:            p.Rank,
		IsHead:          p.IsHead,
		Unit:            p.Unit,
		TaxOffice:       p.TaxOffice,
		OfficeID:        p.OfficeID,
		OfficeName:      p.OfficeName,
		OfficeCoverage:  p.OfficeCoverage,
		IsSuperAdmin:    p.IsSuperAdmin,
		DeletedAccount:  p.DeletedAccount,
		DeletionMessage: p.DeletionMessage,
		DeletedAt:       p.DeletedAt,
		CreatedBy:       p.CreatedBy,
	}
}

// UserToPersistence converts a domain user into its persistence twin.
func UserToPersistence(d domain.User) pmodels.User {
	return pmodels.User{
		BaseModel: pmodels.BaseModel{
			ID:        d.ID,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
		},
		Name:            d.Name,
		Email:           d.Email,
		IRNumber:        d.IRNumber,
		Rank:            d.Rank,
		IsHead:          d.IsHead,
		Unit:            d.Unit,
		TaxOffice:       d.TaxOffice,
		OfficeID:        d.OfficeID,
		OfficeName:      d.OfficeName,
		OfficeCoverage:  d.OfficeCoverage,
		IsSuperAdmin:    d.IsSuperAdmin,
		DeletedAccount:  d.DeletedAccount,
		DeletionMessage: d.DeletionMessage,
		DeletedAt:       d.DeletedAt,
		CreatedBy:       d.CreatedBy,
	}
}
