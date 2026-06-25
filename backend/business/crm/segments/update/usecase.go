package update

import (
	"context"
	"strings"

	"email-service-app/business/_cores/models"
	"email-service-app/business/crm/_shared/contracts"
)

// UseCase updates an existing saved audience (segment): its name, description,
// type, filter, and static membership.
type UseCase struct {
	Repo contracts.SegmentRepo
}

// Execute loads the segment (ErrSegmentNotFound on a miss), applies the supplied
// fields, and persists it.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	seg, err := uc.Repo.FindByID(ctx, in.ID)
	if err != nil {
		return Output{}, err
	}

	if name := strings.TrimSpace(in.Name); name != "" {
		seg.Name = name
	}
	seg.Description = in.Description

	if segType := strings.TrimSpace(in.Type); segType != "" {
		if segType != models.SegmentTypeDynamic && segType != models.SegmentTypeStatic {
			return Output{}, ErrInvalidType
		}
		seg.Type = segType
	}

	seg.Filter = models.SegmentFilter{
		Tags:        in.Filter.Tags,
		State:       in.Filter.State,
		TaxOffice:   in.Filter.TaxOffice,
		ContactType: in.Filter.ContactType,
		Status:      in.Filter.Status,
		Channel:     in.Filter.Channel,
		Search:      in.Filter.Search,
	}
	seg.MemberIDs = in.MemberIDs
	if seg.Type == models.SegmentTypeStatic {
		seg.MemberCount = len(in.MemberIDs)
	}

	if err := uc.Repo.Update(ctx, &seg); err != nil {
		return Output{}, err
	}

	return Output{Segment: seg}, nil
}
