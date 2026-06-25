package get

import (
	"context"

	"email-service-app/business/crm/_shared/contracts"
)

// UseCase loads a single saved audience (segment) by ID.
type UseCase struct {
	Repo contracts.SegmentRepo
}

// Execute returns the segment, surfacing ErrSegmentNotFound on a miss.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	seg, err := uc.Repo.FindByID(ctx, in.ID)
	if err != nil {
		return Output{}, err
	}
	return Output{Segment: seg}, nil
}
