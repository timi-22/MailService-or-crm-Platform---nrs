package mappers

import (
	domain "email-service-app/business/_cores/models"
	pmodels "email-service-app/infrastructure/database/postgres/models"
)

// CampaignToDomain converts a persistence row into its domain twin.
func CampaignToDomain(p pmodels.Campaign) domain.Campaign {
	return domain.Campaign{
		BaseModel: domain.BaseModel{
			ID:        p.ID,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		},
		UserID:        p.UserID,
		OfficeID:      p.OfficeID,
		Channel:       p.Channel,
		Provider:      p.Provider,
		SenderID:      p.SenderID,
		SenderAddress: p.SenderAddress,
		ReplyTo:       p.ReplyTo,
		Subject:       p.Subject,
		Body:          p.Body,
		Mode:          p.Mode,
		JobID:         p.JobID,
		Total:         p.Total,
		SentCount:     p.SentCount,
		Status:        p.Status,
		HasAttachment: p.HasAttachment,
		QueuedAt:      p.QueuedAt,
		ScheduledAt:   p.ScheduledAt,
		CompletedAt:   p.CompletedAt,
	}
}

// CampaignToPersistence converts a domain campaign into its persistence twin.
func CampaignToPersistence(d domain.Campaign) pmodels.Campaign {
	return pmodels.Campaign{
		BaseModel: pmodels.BaseModel{
			ID:        d.ID,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
		},
		UserID:        d.UserID,
		OfficeID:      d.OfficeID,
		Channel:       d.Channel,
		Provider:      d.Provider,
		SenderID:      d.SenderID,
		SenderAddress: d.SenderAddress,
		ReplyTo:       d.ReplyTo,
		Subject:       d.Subject,
		Body:          d.Body,
		Mode:          d.Mode,
		JobID:         d.JobID,
		Total:         d.Total,
		SentCount:     d.SentCount,
		Status:        d.Status,
		HasAttachment: d.HasAttachment,
		QueuedAt:      d.QueuedAt,
		ScheduledAt:   d.ScheduledAt,
		CompletedAt:   d.CompletedAt,
	}
}
