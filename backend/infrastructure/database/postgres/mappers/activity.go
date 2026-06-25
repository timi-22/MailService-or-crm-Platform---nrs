package mappers

import (
	domain "email-service-app/business/_cores/models"
	pmodels "email-service-app/infrastructure/database/postgres/models"
)

// ActivityToDomain converts a persistence row into its domain twin.
func ActivityToDomain(p pmodels.Activity) domain.Activity {
	return domain.Activity{
		BaseModel: domain.BaseModel{
			ID:        p.ID,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		},
		ContactID:   p.ContactID,
		TicketID:    p.TicketID,
		Type:        p.Type,
		Title:       p.Title,
		Description: p.Description,
		Channel:     p.Channel,
		ActorID:     p.ActorID,
		ActorTag:    p.ActorTag,
		Meta:        map[string]interface{}(p.Meta),
		OccurredAt:  p.OccurredAt,
	}
}

// ActivityToPersistence converts a domain activity into its persistence twin.
func ActivityToPersistence(d domain.Activity) pmodels.Activity {
	return pmodels.Activity{
		BaseModel: pmodels.BaseModel{
			ID:        d.ID,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
		},
		ContactID:   d.ContactID,
		TicketID:    d.TicketID,
		Type:        d.Type,
		Title:       d.Title,
		Description: d.Description,
		Channel:     d.Channel,
		ActorID:     d.ActorID,
		ActorTag:    d.ActorTag,
		Meta:        pmodels.JSONB(d.Meta),
		OccurredAt:  d.OccurredAt,
	}
}

// ActivitiesToDomain converts a slice of persistence rows into domain twins.
func ActivitiesToDomain(ps []pmodels.Activity) []domain.Activity {
	out := make([]domain.Activity, len(ps))
	for i, p := range ps {
		out[i] = ActivityToDomain(p)
	}
	return out
}
