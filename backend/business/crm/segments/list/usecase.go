package list

import (
	"context"

	"email-service-app/business/crm/_shared/contracts"
)

// UseCase lists the saved audiences (segments) for the given owner scope.
type UseCase struct {
	Repo contracts.SegmentRepo
}

// Execute returns every segment visible to the requested owner scope.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	ss, err := uc.Repo.List(ctx, in.OwnerID)
	if err != nil {
		return Output{}, err
	}
	return Output{Segments: ss}, nil
}
