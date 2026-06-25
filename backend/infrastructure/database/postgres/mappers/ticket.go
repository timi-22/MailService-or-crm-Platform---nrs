package mappers

import (
	domain "email-service-app/business/_cores/models"
	pmodels "email-service-app/infrastructure/database/postgres/models"
)

// TicketToDomain converts a persistence row into its domain twin.
func TicketToDomain(p pmodels.Ticket) domain.Ticket {
	return domain.Ticket{
		BaseModel: domain.BaseModel{
			ID:        p.ID,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		},
		ReferenceNo:     p.ReferenceNo,
		ContactID:       p.ContactID,
		ContactName:     p.ContactName,
		ContactEmail:    p.ContactEmail,
		ContactPhone:    p.ContactPhone,
		TIN:             p.TIN,
		TaxOffice:       p.TaxOffice,
		Subject:         p.Subject,
		Description:     p.Description,
		Category:        p.Category,
		Status:          p.Status,
		Priority:        p.Priority,
		Channel:         p.Channel,
		AssignedTo:      p.AssignedTo,
		AssignedToName:  p.AssignedToName,
		AssignedBy:      p.AssignedBy,
		AssignedAt:      p.AssignedAt,
		ResolvedAt:      p.ResolvedAt,
		ResolvedBy:      p.ResolvedBy,
		ResolutionNotes: p.ResolutionNotes,
		ClosedAt:        p.ClosedAt,
		SLAStart:        p.SLAStart,
		SLADue:          p.SLADue,
		Rating:          p.Rating,
		CreatedBy:       p.CreatedBy,
		CreatedByName:   p.CreatedByName,
	}
}

// TicketToPersistence converts a domain ticket into its persistence twin.
func TicketToPersistence(d domain.Ticket) pmodels.Ticket {
	return pmodels.Ticket{
		BaseModel: pmodels.BaseModel{
			ID:        d.ID,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
		},
		ReferenceNo:     d.ReferenceNo,
		ContactID:       d.ContactID,
		ContactName:     d.ContactName,
		ContactEmail:    d.ContactEmail,
		ContactPhone:    d.ContactPhone,
		TIN:             d.TIN,
		TaxOffice:       d.TaxOffice,
		Subject:         d.Subject,
		Description:     d.Description,
		Category:        d.Category,
		Status:          d.Status,
		Priority:        d.Priority,
		Channel:         d.Channel,
		AssignedTo:      d.AssignedTo,
		AssignedToName:  d.AssignedToName,
		AssignedBy:      d.AssignedBy,
		AssignedAt:      d.AssignedAt,
		ResolvedAt:      d.ResolvedAt,
		ResolvedBy:      d.ResolvedBy,
		ResolutionNotes: d.ResolutionNotes,
		ClosedAt:        d.ClosedAt,
		SLAStart:        d.SLAStart,
		SLADue:          d.SLADue,
		Rating:          d.Rating,
		CreatedBy:       d.CreatedBy,
		CreatedByName:   d.CreatedByName,
	}
}

// TicketCommentToDomain converts a persistence row into its domain twin.
func TicketCommentToDomain(p pmodels.TicketComment) domain.TicketComment {
	return domain.TicketComment{
		BaseModel: domain.BaseModel{
			ID:        p.ID,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		},
		TicketID:   p.TicketID,
		AuthorID:   p.AuthorID,
		AuthorName: p.AuthorName,
		AuthorType: p.AuthorType,
		Body:       p.Body,
		IsInternal: p.IsInternal,
	}
}

// TicketCommentToPersistence converts a domain comment into its persistence twin.
func TicketCommentToPersistence(d domain.TicketComment) pmodels.TicketComment {
	return pmodels.TicketComment{
		BaseModel: pmodels.BaseModel{
			ID:        d.ID,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
		},
		TicketID:   d.TicketID,
		AuthorID:   d.AuthorID,
		AuthorName: d.AuthorName,
		AuthorType: d.AuthorType,
		Body:       d.Body,
		IsInternal: d.IsInternal,
	}
}

// TicketCommentsToDomain converts a slice of persistence rows into domain twins.
func TicketCommentsToDomain(ps []pmodels.TicketComment) []domain.TicketComment {
	out := make([]domain.TicketComment, len(ps))
	for i, p := range ps {
		out[i] = TicketCommentToDomain(p)
	}
	return out
}
