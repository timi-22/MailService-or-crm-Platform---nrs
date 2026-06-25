package remove

import (
	"context"

	"email-service-app/business/crm/_shared/contracts"
)

// UseCase deletes a saved audience (segment) by ID.
type UseCase struct {
	Repo contracts.SegmentRepo
}

// Execute removes the segment. The repo is the source of truth for whether a
// missing row is an error or a no-op.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	if err := uc.Repo.Delete(ctx, in.ID); err != nil {
		return Output{}, err
	}
	return Output{ID: in.ID}, nil
}
