package mappers

import (
	"encoding/json"

	domain "email-service-app/business/_cores/models"
	pmodels "email-service-app/infrastructure/database/postgres/models"
)

// SegmentToDomain converts a persistence row into its domain twin. The typed
// SegmentFilter is unmarshalled from the filter JSONB doc.
func SegmentToDomain(p pmodels.Segment) domain.Segment {
	var f domain.SegmentFilter
	if len(p.Filter) > 0 {
		_ = json.Unmarshal(p.Filter, &f)
	}
	return domain.Segment{
		BaseModel: domain.BaseModel{
			ID:        p.ID,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		},
		Name:        p.Name,
		Description: p.Description,
		OwnerID:     p.OwnerID,
		Type:        p.Type,
		Filter:      f,
		MemberIDs:   []string(p.MemberIDs),
		MemberCount: p.MemberCount,
	}
}

// SegmentToPersistence converts a domain segment into its persistence twin. The
// typed filter is marshalled into the filter JSONB doc.
func SegmentToPersistence(d domain.Segment) pmodels.Segment {
	var filter pmodels.JSONDoc
	if b, err := json.Marshal(d.Filter); err == nil {
		filter = pmodels.JSONDoc(b)
	}
	return pmodels.Segment{
		BaseModel: pmodels.BaseModel{
			ID:        d.ID,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
		},
		Name:        d.Name,
		Description: d.Description,
		OwnerID:     d.OwnerID,
		Type:        d.Type,
		Filter:      filter,
		MemberIDs:   pmodels.StringSlice(d.MemberIDs),
		MemberCount: d.MemberCount,
	}
}

// SegmentsToDomain converts a slice of persistence rows into domain twins.
func SegmentsToDomain(ps []pmodels.Segment) []domain.Segment {
	out := make([]domain.Segment, len(ps))
	for i, p := range ps {
		out[i] = SegmentToDomain(p)
	}
	return out
}
