package create

import (
	"context"
	"strings"

	"email-service-app/business/_cores/models"
	"email-service-app/business/crm/_shared/contracts"
)

// UseCase creates a new saved audience (segment), either dynamic (live filter)
// or static (frozen member list).
type UseCase struct {
	Repo contracts.SegmentRepo
}

// Execute validates and persists the segment, defaulting the type to dynamic.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return Output{}, ErrMissingName
	}

	segType := strings.TrimSpace(in.Type)
	if segType == "" {
		segType = models.SegmentTypeDynamic
	}
	if segType != models.SegmentTypeDynamic && segType != models.SegmentTypeStatic {
		return Output{}, ErrInvalidType
	}

	segment := models.Segment{
		Name:        name,
		Description: in.Description,
		OwnerID:     in.OwnerID,
		Type:        segType,
		Filter: models.SegmentFilter{
			Tags:        in.Filter.Tags,
			State:       in.Filter.State,
			TaxOffice:   in.Filter.TaxOffice,
			ContactType: in.Filter.ContactType,
			Status:      in.Filter.Status,
			Channel:     in.Filter.Channel,
			Search:      in.Filter.Search,
		},
		MemberIDs: in.MemberIDs,
	}
	if segType == models.SegmentTypeStatic {
		segment.MemberCount = len(in.MemberIDs)
	}

	if err := uc.Repo.Create(ctx, &segment); err != nil {
		return Output{}, err
	}

	return Output{Segment: segment}, nil
}
