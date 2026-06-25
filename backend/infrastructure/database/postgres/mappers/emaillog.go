package mappers

import (
	domain "email-service-app/business/_cores/models"
	pmodels "email-service-app/infrastructure/database/postgres/models"
)

// EmailLogToDomain converts a persistence row into its domain twin.
func EmailLogToDomain(p pmodels.EmailLog) domain.EmailLog {
	return domain.EmailLog{
		BaseModel: domain.BaseModel{
			ID:        p.ID,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		},
		CampaignID:    p.CampaignID,
		UserID:        p.UserID,
		OfficeID:      p.OfficeID,
		Channel:       p.Channel,
		Provider:      p.Provider,
		FromAddress:   p.FromAddress,
		ReplyTo:       p.ReplyTo,
		ToAddress:     p.ToAddress,
		Subject:       p.Subject,
		Body:          p.Body,
		HasAttachment: p.HasAttachment,
		SentAt:        p.SentAt,
		DeliveredAt:   p.DeliveredAt,
		ViewedAt:      p.ViewedAt,
		ClickedAt:     p.ClickedAt,
		Status:        p.Status,
		Delivered:     p.Delivered,
		Bounced:       p.Bounced,
		Failed:        p.Failed,
		Viewed:        p.Viewed,
		Clicked:       p.Clicked,
		ErrorReason:   p.ErrorReason,
		SMTPCode:      p.SMTPCode,
	}
}

// EmailLogToPersistence converts a domain log into its persistence twin.
func EmailLogToPersistence(d domain.EmailLog) pmodels.EmailLog {
	return pmodels.EmailLog{
		BaseModel: pmodels.BaseModel{
			ID:        d.ID,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
		},
		CampaignID:    d.CampaignID,
		UserID:        d.UserID,
		OfficeID:      d.OfficeID,
		Channel:       d.Channel,
		Provider:      d.Provider,
		FromAddress:   d.FromAddress,
		ReplyTo:       d.ReplyTo,
		ToAddress:     d.ToAddress,
		Subject:       d.Subject,
		Body:          d.Body,
		HasAttachment: d.HasAttachment,
		SentAt:        d.SentAt,
		DeliveredAt:   d.DeliveredAt,
		ViewedAt:      d.ViewedAt,
		ClickedAt:     d.ClickedAt,
		Status:        d.Status,
		Delivered:     d.Delivered,
		Bounced:       d.Bounced,
		Failed:        d.Failed,
		Viewed:        d.Viewed,
		Clicked:       d.Clicked,
		ErrorReason:   d.ErrorReason,
		SMTPCode:      d.SMTPCode,
	}
}

// EmailLogsToDomain converts a slice of persistence rows into domain twins.
func EmailLogsToDomain(ps []pmodels.EmailLog) []domain.EmailLog {
	out := make([]domain.EmailLog, len(ps))
	for i, p := range ps {
		out[i] = EmailLogToDomain(p)
	}
	return out
}
