// Package taxpayerfilters is the filter-options use-case behind
// GET /api/v1/send-email/taxpayer-filters. It returns the office and state lists the
// audience-builder's dropdowns are populated from, in one round trip, from the local
// nightly-refreshed name caches.
package taxpayerfilters

import (
	"context"

	"email-service-app/business/send/_shared/contracts"
)

type UseCase struct {
	Taxpayers contracts.TaxpayerAudienceRepo
}

func (uc UseCase) Execute(ctx context.Context) (Output, error) {
	offices, err := uc.Taxpayers.ListOffices(ctx)
	if err != nil {
		return Output{}, err
	}
	states, err := uc.Taxpayers.ListStates(ctx)
	if err != nil {
		return Output{}, err
	}
	return Output{Offices: offices, States: states}, nil
}
