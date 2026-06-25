package mappers

import (
	domain "email-service-app/business/_cores/models"
	pmodels "email-service-app/infrastructure/database/postgres/models"
)

// AttachmentToDomain converts a persistence row into its domain twin.
func AttachmentToDomain(p pmodels.Attachment) domain.Attachment {
	return domain.Attachment{
		BaseModel: domain.BaseModel{
			ID:        p.ID,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		},
		CampaignID:  p.CampaignID,
		UserID:      p.UserID,
		Bucket:      p.Bucket,
		ObjectKey:   p.ObjectKey,
		FileName:    p.FileName,
		FileSize:    p.FileSize,
		ContentType: p.ContentType,
	}
}

// AttachmentToPersistence converts a domain attachment into its persistence twin.
func AttachmentToPersistence(d domain.Attachment) pmodels.Attachment {
	return pmodels.Attachment{
		BaseModel: pmodels.BaseModel{
			ID:        d.ID,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
		},
		CampaignID:  d.CampaignID,
		UserID:      d.UserID,
		Bucket:      d.Bucket,
		ObjectKey:   d.ObjectKey,
		FileName:    d.FileName,
		FileSize:    d.FileSize,
		ContentType: d.ContentType,
	}
}

// AttachmentsToDomain converts a slice of persistence rows into domain twins.
func AttachmentsToDomain(ps []pmodels.Attachment) []domain.Attachment {
	out := make([]domain.Attachment, len(ps))
	for i, p := range ps {
		out[i] = AttachmentToDomain(p)
	}
	return out
}
