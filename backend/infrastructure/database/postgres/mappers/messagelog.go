package mappers

import (
	domain "email-service-app/business/_cores/models"
	pmodels "email-service-app/infrastructure/database/postgres/models"
)

// MessageLogToDomain converts a persistence row into its domain twin.
func MessageLogToDomain(p pmodels.MessageLog) domain.MessageLog {
	return domain.MessageLog{
		BaseModel: domain.BaseModel{
			ID:        p.ID,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		},
		CampaignID:        p.CampaignID,
		UserID:            p.UserID,
		OfficeID:          p.OfficeID,
		Channel:           p.Channel,
		Provider:          p.Provider,
		ToAddress:         p.ToAddress,
		Sender:            p.Sender,
		ContentType:       p.ContentType,
		Preview:           p.Preview,
		Status:            p.Status,
		ProviderMessageID: p.ProviderMessageID,
		Segments:          p.Segments,
		SentAt:            p.SentAt,
		DeliveredAt:       p.DeliveredAt,
		ReadAt:            p.ReadAt,
		Failed:            p.Failed,
		ErrorReason:       p.ErrorReason,
	}
}

// MessageLogToPersistence converts a domain log into its persistence twin.
func MessageLogToPersistence(d domain.MessageLog) pmodels.MessageLog {
	return pmodels.MessageLog{
		BaseModel: pmodels.BaseModel{
			ID:        d.ID,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
		},
		CampaignID:        d.CampaignID,
		UserID:            d.UserID,
		OfficeID:          d.OfficeID,
		Channel:           d.Channel,
		Provider:          d.Provider,
		ToAddress:         d.ToAddress,
		Sender:            d.Sender,
		ContentType:       d.ContentType,
		Preview:           d.Preview,
		Status:            d.Status,
		ProviderMessageID: d.ProviderMessageID,
		Segments:          d.Segments,
		SentAt:            d.SentAt,
		DeliveredAt:       d.DeliveredAt,
		ReadAt:            d.ReadAt,
		Failed:            d.Failed,
		ErrorReason:       d.ErrorReason,
	}
}
