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
		Channel:           p.Channel,
		Provider:          p.Provider,
		Tag:               p.Tag,
		ToAddress:         p.ToAddress,
		SerialNumber:      p.SerialNumber,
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
		Channel:           d.Channel,
		Provider:          d.Provider,
		Tag:               d.Tag,
		ToAddress:         d.ToAddress,
		SerialNumber:      d.SerialNumber,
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
