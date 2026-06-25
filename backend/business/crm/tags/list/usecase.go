package list

import (
	"context"

	"email-service-app/business/crm/_shared/contracts"
)

// UseCase lists the colour-coded tag catalogue for the given owner scope
// (OwnerID "" returns the shared/org-wide tags alongside any owned ones, as the
// repo defines).
type UseCase struct {
	Repo contracts.TagRepo
}

// Execute returns every tag visible to the requested owner scope.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	ts, err := uc.Repo.List(ctx, in.OwnerID)
	if err != nil {
		return Output{}, err
	}
	return Output{Tags: ts}, nil
}
