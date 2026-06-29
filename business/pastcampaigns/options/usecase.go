// Package options is the Past Campaigns filter-dropdowns use-case behind
// GET /api/v1/past-campaigns/options. It returns the distinct tag / actor / sender
// values the caller may filter the list by.
package options

import (
	"context"

	"email-service-app/business/pastcampaigns/_shared/contracts"
)

// UseCase builds the filter option-lists from distinct DB values.
type UseCase struct {
	Reader contracts.Reader
}

// Execute fetches the option-lists.
func (uc UseCase) Execute(ctx context.Context, _ Input) (Output, error) {
	opts, err := uc.Reader.Options(ctx)
	if err != nil {
		return Output{}, err
	}
	return Output{Options: opts}, nil
}
