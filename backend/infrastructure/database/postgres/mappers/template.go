// Package mappers translates between the pure domain models
// (business/_cores/models) and the gorm-tagged persistence twins
// (infrastructure/database/postgres/models). Keeping the conversion here is what
// lets the domain stay free of gorm and the persistence layer stay free of
// business rules.
package mappers

import (
	"encoding/json"

	domain "email-service-app/business/_cores/models"
	pmodels "email-service-app/infrastructure/database/postgres/models"
)

// TemplateToDomain converts a persistence row into its domain twin. The typed
// RCS content is unmarshalled from the rcs_body JSONB doc (nil for email/sms
// templates, which leave the column empty).
func TemplateToDomain(p pmodels.EmailTemplate) domain.EmailTemplate {
	var rcs *domain.RCSMessage
	if len(p.RCSBody) > 0 {
		var m domain.RCSMessage
		if err := json.Unmarshal(p.RCSBody, &m); err == nil {
			rcs = &m
		}
	}
	return domain.EmailTemplate{
		BaseModel: domain.BaseModel{
			ID:        p.ID,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		},
		Name:       p.Name,
		Subject:    p.Subject,
		Scope:      p.Scope,
		Channel:    p.Channel,
		CreatedBy:  p.CreatedBy,
		Body:       p.Body,
		RCSBody:    rcs,
		Tags:       []string(p.Tags),
		UsageCount: p.UsageCount,
		UserID:     p.UserID,
		LastUsedAt: p.LastUsedAt,
	}
}

// TemplateToPersistence converts a domain template into its persistence twin.
// A non-nil typed RCSBody is marshalled into the rcs_body JSONB doc.
func TemplateToPersistence(d domain.EmailTemplate) pmodels.EmailTemplate {
	var rcs pmodels.JSONDoc
	if d.RCSBody != nil {
		if b, err := json.Marshal(d.RCSBody); err == nil {
			rcs = pmodels.JSONDoc(b)
		}
	}
	return pmodels.EmailTemplate{
		BaseModel: pmodels.BaseModel{
			ID:        d.ID,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
		},
		Name:       d.Name,
		Subject:    d.Subject,
		Scope:      d.Scope,
		Channel:    d.Channel,
		CreatedBy:  d.CreatedBy,
		Body:       d.Body,
		RCSBody:    rcs,
		Tags:       pmodels.StringSlice(d.Tags),
		UsageCount: d.UsageCount,
		UserID:     d.UserID,
		LastUsedAt: d.LastUsedAt,
	}
}

// TemplatesToDomain converts a slice of persistence rows into domain twins.
func TemplatesToDomain(ps []pmodels.EmailTemplate) []domain.EmailTemplate {
	out := make([]domain.EmailTemplate, len(ps))
	for i, p := range ps {
		out[i] = TemplateToDomain(p)
	}
	return out
}
