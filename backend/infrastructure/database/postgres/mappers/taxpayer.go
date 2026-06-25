package mappers

import (
	domain "email-service-app/business/_cores/models"
	pmodels "email-service-app/infrastructure/database/postgres/models"
)

// TaxpayerToDomain converts a cached taxpayer row into its domain twin (the
// recipient shape the audience-builder returns).
func TaxpayerToDomain(p pmodels.TaxpayerDetail) domain.Taxpayer {
	return domain.Taxpayer{
		TaxpayerID: p.TaxpayerID,
		TIN:        p.TIN,
		Name:       p.Name,
		Email:      p.Email,
		Phone:      p.Phone,
		OfficeID:   p.OfficeID,
		OfficeName: p.OfficeName,
		StateID:    p.StateID,
		StateName:  p.StateName,
		TCName:     p.TCName,
		Address:    p.Address,
		Status:     p.Status,
	}
}

// TaxpayerListToDomain converts a slice of cached taxpayer rows into domain twins.
func TaxpayerListToDomain(ps []pmodels.TaxpayerDetail) []domain.Taxpayer {
	out := make([]domain.Taxpayer, len(ps))
	for i, p := range ps {
		out[i] = TaxpayerToDomain(p)
	}
	return out
}

// TaxpayerOfficeListToDomain converts cached_offices rows into the office filter
// options.
func TaxpayerOfficeListToDomain(ps []pmodels.CachedOffice) []domain.TaxpayerOffice {
	out := make([]domain.TaxpayerOffice, len(ps))
	for i, p := range ps {
		out[i] = domain.TaxpayerOffice{OfficeID: p.OfficeID, Name: p.Name, StateID: p.StateID}
	}
	return out
}

// TaxpayerStateListToDomain converts cached_states rows into the state filter
// options.
func TaxpayerStateListToDomain(ps []pmodels.CachedState) []domain.TaxpayerState {
	out := make([]domain.TaxpayerState, len(ps))
	for i, p := range ps {
		out[i] = domain.TaxpayerState{StateID: p.StateID, Name: p.Name}
	}
	return out
}
