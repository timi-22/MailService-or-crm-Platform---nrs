// Package searchrecipients is the recipient autocomplete use-case behind
// GET /api/v1/send-email/search-recipients. It matches stored recipients by
// email, name (params->>'1stparam') or TIN (params->>'2ndparam'), capped at the
// caller's limit, and returns the domain models for direct serialisation.
package searchrecipients

import (
	"context"

	"email-service-app/business/send/_shared/contracts"
)

type UseCase struct {
	Recipients contracts.RecipientRepo
}

func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	recipients, err := uc.Recipients.Search(ctx, in.Query, in.Limit)
	if err != nil {
		return Output{}, err
	}
	return Output{Recipients: recipients}, nil
}
