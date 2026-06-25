package mappers

import (
	domain "email-service-app/business/_cores/models"
	pmodels "email-service-app/infrastructure/database/postgres/models"
)

// NoteToDomain converts a persistence row into its domain twin.
func NoteToDomain(p pmodels.Note) domain.Note {
	return domain.Note{
		BaseModel: domain.BaseModel{
			ID:        p.ID,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		},
		ContactID: p.ContactID,
		AuthorID:  p.AuthorID,
		AuthorTag: p.AuthorTag,
		Body:      p.Body,
		Pinned:    p.Pinned,
	}
}

// NoteToPersistence converts a domain note into its persistence twin.
func NoteToPersistence(d domain.Note) pmodels.Note {
	return pmodels.Note{
		BaseModel: pmodels.BaseModel{
			ID:        d.ID,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
		},
		ContactID: d.ContactID,
		AuthorID:  d.AuthorID,
		AuthorTag: d.AuthorTag,
		Body:      d.Body,
		Pinned:    d.Pinned,
	}
}

// NotesToDomain converts a slice of persistence rows into domain twins.
func NotesToDomain(ps []pmodels.Note) []domain.Note {
	out := make([]domain.Note, len(ps))
	for i, p := range ps {
		out[i] = NoteToDomain(p)
	}
	return out
}
