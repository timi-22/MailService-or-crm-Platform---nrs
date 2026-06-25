package mappers

import (
	domain "email-service-app/business/_cores/models"
	pmodels "email-service-app/infrastructure/database/postgres/models"
)

// SenderToDomain converts a persistence row into its domain twin.
func SenderToDomain(p pmodels.Sender) domain.Sender {
	return domain.Sender{
		BaseModel: domain.BaseModel{
			ID:        p.ID,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		},
		UserID:       p.UserID,
		OfficeID:     p.OfficeID,
		Channel:      p.Channel,
		Provider:     p.Provider,
		Address:      p.Address,
		DisplayName:  p.DisplayName,
		ReplyTo:      p.ReplyTo,
		CredentialID: p.CredentialID,
		IsDefault:    p.IsDefault,
		Status:       p.Status,
		SentCount:    p.SentCount,
	}
}

// SenderToPersistence converts a domain sender into its persistence twin.
func SenderToPersistence(d domain.Sender) pmodels.Sender {
	return pmodels.Sender{
		BaseModel: pmodels.BaseModel{
			ID:        d.ID,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
		},
		UserID:       d.UserID,
		OfficeID:     d.OfficeID,
		Channel:      d.Channel,
		Provider:     d.Provider,
		Address:      d.Address,
		DisplayName:  d.DisplayName,
		ReplyTo:      d.ReplyTo,
		CredentialID: d.CredentialID,
		IsDefault:    d.IsDefault,
		Status:       d.Status,
		SentCount:    d.SentCount,
	}
}

// SendersToDomain converts a slice of persistence rows into domain twins.
func SendersToDomain(ps []pmodels.Sender) []domain.Sender {
	out := make([]domain.Sender, len(ps))
	for i, p := range ps {
		out[i] = SenderToDomain(p)
	}
	return out
}
