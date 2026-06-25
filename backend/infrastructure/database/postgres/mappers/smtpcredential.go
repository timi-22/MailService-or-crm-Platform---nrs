package mappers

import (
	domain "email-service-app/business/_cores/models"
	pmodels "email-service-app/infrastructure/database/postgres/models"
)

// SmtpCredentialToDomain converts a persistence row into its domain twin.
func SmtpCredentialToDomain(p pmodels.SmtpCredential) domain.SmtpCredential {
	return domain.SmtpCredential{
		BaseModel: domain.BaseModel{
			ID:        p.ID,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		},
		UserID:     p.UserID,
		OfficeID:   p.OfficeID,
		SenderName: p.SenderName,
		Address:    p.Address,
		ReplyTo:    p.ReplyTo,
		SentCount:  p.SentCount,
		IsDefault:  p.IsDefault,
		MailServer: p.MailServer,
		Port:       p.Port,
		TLSMode:    p.TLSMode,
		Username:   p.Username,
		Password:   p.Password,
	}
}

// SmtpCredentialToPersistence converts a domain credential into its persistence twin.
func SmtpCredentialToPersistence(d domain.SmtpCredential) pmodels.SmtpCredential {
	return pmodels.SmtpCredential{
		BaseModel: pmodels.BaseModel{
			ID:        d.ID,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
		},
		UserID:     d.UserID,
		OfficeID:   d.OfficeID,
		SenderName: d.SenderName,
		Address:    d.Address,
		ReplyTo:    d.ReplyTo,
		SentCount:  d.SentCount,
		IsDefault:  d.IsDefault,
		MailServer: d.MailServer,
		Port:       d.Port,
		TLSMode:    d.TLSMode,
		Username:   d.Username,
		Password:   d.Password,
	}
}
