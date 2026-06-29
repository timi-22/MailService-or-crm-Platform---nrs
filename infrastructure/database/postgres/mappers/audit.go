package mappers

import (
	domain "email-service-app/business/_cores/models"
	pmodels "email-service-app/infrastructure/database/postgres/models"
)

// AuditLogToDomain converts a persistence row into its domain twin.
func AuditLogToDomain(p pmodels.AuditLog) domain.AuditLog {
	return domain.AuditLog{
		BaseModel: domain.BaseModel{
			ID:        p.ID,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		},
		ActorID:  p.ActorID,
		ActorIR:  p.ActorIR,
		ActorTag: p.ActorTag,
		Action:   p.Action,
		Target:   p.Target,
		Meta:     p.Meta,
		IP:       p.IP,
		At:       p.At,
	}
}

// AuditLogsToDomain converts a slice of persistence rows into domain twins.
func AuditLogsToDomain(ps []pmodels.AuditLog) []domain.AuditLog {
	out := make([]domain.AuditLog, len(ps))
	for i, p := range ps {
		out[i] = AuditLogToDomain(p)
	}
	return out
}
