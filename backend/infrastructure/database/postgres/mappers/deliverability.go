package mappers

import (
	domain "email-service-app/business/_cores/models"
	pmodels "email-service-app/infrastructure/database/postgres/models"
)

// DeliverabilityToDomain converts a persistence ledger row into its domain twin — the
// read shape the Email Deliverability page lists.
func DeliverabilityToDomain(p pmodels.EmailDeliverability) domain.DeliverabilityEntry {
	return domain.DeliverabilityEntry{
		EmailAddress:  p.EmailAddress,
		RecipientID:   p.RecipientID,
		RecipientType: p.RecipientType,
		FailureCount:  p.FailureCount,
		LastReason:    p.LastReason,
		LastFailedAt:  p.LastFailedAt,
		CreatedAt:     p.CreatedAt,
		UpdatedAt:     p.UpdatedAt,
	}
}

// DeliverabilitiesToDomain maps a page of ledger rows to their domain twins.
func DeliverabilitiesToDomain(rows []pmodels.EmailDeliverability) []domain.DeliverabilityEntry {
	out := make([]domain.DeliverabilityEntry, 0, len(rows))
	for _, r := range rows {
		out = append(out, DeliverabilityToDomain(r))
	}
	return out
}
